package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JadenJSJ/webclip/internal/model"
)

func TestListPaginationPinnedAndOlderThan(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)

	pinned := clip("pin", now.AddDate(0, 0, -20), nil, float64(now.UnixMicro()))
	pinned.PinnedAt = ptrTime(now)
	clips := []model.Clip{
		clip("old", now.AddDate(0, 0, -40), nil, 1),
		clip("new", now, nil, 3),
		clip("mid", now.Add(-time.Hour), nil, 2),
		pinned,
	}
	for _, c := range clips {
		if err := st.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}

	result, err := st.List(ctx, ListOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Items[0].ID != "pin" || result.Items[1].ID != "new" {
		t.Fatalf("unexpected first page: %#v", result.Items)
	}
	if !result.HasMore || result.NextCursor == "" {
		t.Fatal("expected next cursor")
	}
	if result.Total != 4 {
		t.Fatalf("total = %d, want 4", result.Total)
	}
	next, err := st.List(ctx, ListOptions{Limit: 2, Cursor: result.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Items) != 2 || next.Items[0].ID != "mid" || next.Items[1].ID != "old" {
		t.Fatalf("unexpected second page: %#v", next.Items)
	}

	cutoff := now.AddDate(0, 0, -30)
	filtered, err := st.List(ctx, ListOptions{Limit: 10, OlderThan: &cutoff})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range filtered.Items {
		if item.ID == "old" {
			t.Fatal("olderThan filter returned old item")
		}
	}
	if filtered.Total != 3 {
		t.Fatalf("filtered total = %d, want 3", filtered.Total)
	}
}

func TestListUsesConstantSizeCursorAndOmitsContent(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for index := 0; index < 120; index++ {
		item := clip(strings.Repeat("x", 20)+time.Duration(index).String(), now.Add(time.Duration(index)*time.Microsecond), nil, float64(index))
		item.Content = strings.Repeat("payload", 10_000)
		if err := st.Create(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	cursor := ""
	for pageNumber := 0; pageNumber < 100; pageNumber++ {
		page, err := st.List(ctx, ListOptions{Limit: 1, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.Items[0].Content != "" {
			t.Fatalf("list returned full content: %#v", page.Items)
		}
		if len(page.NextCursor) > 256 {
			t.Fatalf("cursor grew unexpectedly: %d bytes", len(page.NextCursor))
		}
		cursor = page.NextCursor
	}
}

func TestUpdatePersistsHash(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	item := clip("hash", time.Now().UTC(), nil, 1)
	if err := st.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	item.Hash = "updated"
	if err := st.Update(ctx, item); err != nil {
		t.Fatal(err)
	}
	updated, err := st.Get(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Hash != "updated" {
		t.Fatalf("hash = %q", updated.Hash)
	}
}

func TestDeleteExpired(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	expiredAt := now.Add(-time.Minute)
	activeAt := now.Add(time.Hour)
	if err := st.Create(ctx, clip("expired", now, &expiredAt, 1)); err != nil {
		t.Fatal(err)
	}
	if err := st.Create(ctx, clip("active", now, &activeAt, 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Get(ctx, "expired"); err != ErrNotFound {
		t.Fatalf("expired clip was readable before cleanup, err=%v", err)
	}
	expired, err := st.DeleteExpired(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(expired) != 1 || expired[0].Clip.ID != "expired" {
		t.Fatalf("unexpected expired clips: %#v", expired)
	}
	if _, err := st.Get(ctx, "expired"); err != ErrNotFound {
		t.Fatalf("expired clip still active, err=%v", err)
	}
}

func TestRestoreDeletedClip(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	if err := st.Create(ctx, clip("restore-me", now, nil, 1)); err != nil {
		t.Fatal(err)
	}
	deleted, err := st.Delete(ctx, "restore-me")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.ID != "restore-me" {
		t.Fatalf("unexpected deleted clip: %#v", deleted)
	}
	if _, err := st.Get(ctx, "restore-me"); err != ErrNotFound {
		t.Fatalf("deleted clip still active, err=%v", err)
	}
	restored, err := st.Restore(ctx, "restore-me")
	if err != nil {
		t.Fatal(err)
	}
	if restored.ID != "restore-me" {
		t.Fatalf("unexpected restored clip: %#v", restored)
	}
	if _, err := st.Get(ctx, "restore-me"); err != nil {
		t.Fatalf("restored clip not active: %v", err)
	}
}

func TestRestoreRejectsExpiredDeletedClip(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	expires := now.Add(time.Hour)
	if err := st.Create(ctx, clip("expired-delete", now, &expires, 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Delete(ctx, "expired-delete"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.Exec(`UPDATE clips SET expires_at = ? WHERE id = ?`, encodeTime(now.Add(-time.Minute)), "expired-delete"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Restore(ctx, "expired-delete"); err != ErrNotFound {
		t.Fatalf("restore expired clip err=%v", err)
	}
}

func TestPurgeDeletedBeforeReturnsArtifactResources(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	artifact := clip("artifact-delete", now, nil, 1)
	artifact.Kind = model.KindArtifact
	revision := model.ArtifactRevision{
		StorageKey: "snapshot-key", SourceName: "index.html", SourceFormat: "single", EntryPath: "index.html",
		EntryKind: "html", Hash: "hash", SourceSize: 10, ExtractedSize: 10, FileCount: 1, CreatedAt: now,
	}
	if err := st.CreateArtifact(ctx, artifact, "", revision); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Delete(ctx, artifact.ID); err != nil {
		t.Fatal(err)
	}
	items, err := st.PurgeDeletedBefore(ctx, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Clip.ID != artifact.ID || len(items[0].ArtifactStorageKeys) != 1 || items[0].ArtifactStorageKeys[0] != "snapshot-key" {
		t.Fatalf("unexpected cleanup items: %#v", items)
	}
	var count int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM clips WHERE id = ?`, artifact.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("purged clip row still exists")
	}
}

func clip(id string, created time.Time, expires *time.Time, rank float64) model.Clip {
	return model.Clip{
		ID:             id,
		Kind:           model.KindText,
		Hash:           id,
		Title:          id,
		Content:        id,
		ContentPreview: id,
		MimeType:       "text/plain",
		CreatedAt:      created,
		UpdatedAt:      created,
		ExpiresAt:      expires,
		Rank:           rank,
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
