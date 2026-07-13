package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/JadenJSJ/webclip/internal/model"
)

func (s *Store) CreateArtifact(ctx context.Context, clip model.Clip, description string, revision model.ArtifactRevision) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO clips (
		id, kind, hash, title, content, content_preview, mime_type, file_name, disk_name, file_size,
		created_at, updated_at, expires_at, pinned_at, rank
	) VALUES (?, ?, ?, ?, '', ?, ?, ?, '', ?, ?, ?, ?, ?, ?)`,
		clip.ID, clip.Kind, clip.Hash, clip.Title, clip.ContentPreview, clip.MimeType, clip.FileName,
		clip.FileSize, encodeTime(clip.CreatedAt), encodeTime(clip.UpdatedAt), encodeNullTime(clip.ExpiresAt),
		encodeNullTime(clip.PinnedAt), clip.Rank); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO artifacts (clip_id, description, latest_revision) VALUES (?, ?, 0)`, clip.ID, description); err != nil {
		return err
	}
	revision.ArtifactID = clip.ID
	revision.Revision = 0
	if err := insertArtifactRevision(ctx, tx, revision); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AppendArtifactRevision(ctx context.Context, id string, revision model.ArtifactRevision) (model.ArtifactRevision, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.ArtifactRevision{}, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	var number int
	err = tx.QueryRowContext(ctx, `UPDATE artifacts SET latest_revision = latest_revision + 1
		WHERE clip_id = ? AND EXISTS (SELECT 1 FROM clips WHERE id = ? AND deleted_at IS NULL
			AND (expires_at IS NULL OR expires_at > ?))
		RETURNING latest_revision`, id, id, encodeTime(now)).Scan(&number)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ArtifactRevision{}, ErrNotFound
	}
	if err != nil {
		return model.ArtifactRevision{}, err
	}
	revision.ArtifactID = id
	revision.Revision = number
	if revision.CreatedAt.IsZero() {
		revision.CreatedAt = now
	}
	if err := insertArtifactRevision(ctx, tx, revision); err != nil {
		return model.ArtifactRevision{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE clips SET hash = ?, file_name = ?, file_size = ?, mime_type = ?,
		updated_at = ? WHERE id = ? AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)`, revision.Hash, revision.SourceName, revision.SourceSize,
		model.ArtifactEntryMimeType(revision.EntryKind), encodeTime(revision.CreatedAt), id, encodeTime(now)); err != nil {
		return model.ArtifactRevision{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.ArtifactRevision{}, err
	}
	return revision, nil
}

func insertArtifactRevision(ctx context.Context, tx *sql.Tx, revision model.ArtifactRevision) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO artifact_revisions (
		artifact_id, revision, storage_key, source_name, source_format, entry_path, entry_kind,
		hash, source_size, extracted_size, file_count, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, revision.ArtifactID, revision.Revision,
		revision.StorageKey, revision.SourceName, revision.SourceFormat, revision.EntryPath, revision.EntryKind,
		revision.Hash, revision.SourceSize, revision.ExtractedSize, revision.FileCount, encodeTime(revision.CreatedAt))
	return err
}

func (s *Store) GetArtifactSummary(ctx context.Context, id string) (*model.ArtifactSummary, error) {
	var summary model.ArtifactSummary
	err := s.db.QueryRowContext(ctx, `SELECT a.description, a.latest_revision,
		(SELECT COUNT(*) FROM artifact_revisions counts WHERE counts.artifact_id = a.clip_id),
		r.entry_path, r.entry_kind, r.source_format
		FROM artifacts a
		JOIN clips c ON c.id = a.clip_id AND c.deleted_at IS NULL AND (c.expires_at IS NULL OR c.expires_at > ?)
		JOIN artifact_revisions r ON r.artifact_id = a.clip_id AND r.revision = a.latest_revision
		WHERE a.clip_id = ?`, encodeTime(time.Now().UTC()), id).Scan(&summary.Description, &summary.LatestRevision, &summary.RevisionCount,
		&summary.EntryPath, &summary.EntryKind, &summary.SourceFormat)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &summary, err
}

func (s *Store) GetArtifactRevision(ctx context.Context, id string, revision int) (model.ArtifactRevision, error) {
	row := s.db.QueryRowContext(ctx, `SELECT r.artifact_id, r.revision, r.storage_key, r.source_name,
		r.source_format, r.entry_path, r.entry_kind, r.hash, r.source_size, r.extracted_size,
		r.file_count, r.created_at
		FROM artifact_revisions r
		JOIN clips c ON c.id = r.artifact_id AND c.deleted_at IS NULL AND (c.expires_at IS NULL OR c.expires_at > ?)
		WHERE r.artifact_id = ? AND r.revision = ?`, encodeTime(time.Now().UTC()), id, revision)
	return scanArtifactRevision(row)
}

func (s *Store) LatestArtifactRevision(ctx context.Context, id string) (model.ArtifactRevision, error) {
	row := s.db.QueryRowContext(ctx, `SELECT r.artifact_id, r.revision, r.storage_key, r.source_name,
		r.source_format, r.entry_path, r.entry_kind, r.hash, r.source_size, r.extracted_size,
		r.file_count, r.created_at
		FROM artifacts a
		JOIN clips c ON c.id = a.clip_id AND c.deleted_at IS NULL AND (c.expires_at IS NULL OR c.expires_at > ?)
		JOIN artifact_revisions r ON r.artifact_id = a.clip_id AND r.revision = a.latest_revision
		WHERE a.clip_id = ?`, encodeTime(time.Now().UTC()), id)
	return scanArtifactRevision(row)
}

func (s *Store) ListArtifactRevisions(ctx context.Context, id string) ([]model.ArtifactRevision, error) {
	if _, err := s.GetArtifactSummary(ctx, id); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT artifact_id, revision, storage_key, source_name,
		source_format, entry_path, entry_kind, hash, source_size, extracted_size, file_count, created_at
		FROM artifact_revisions WHERE artifact_id = ? ORDER BY revision DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.ArtifactRevision, 0)
	for rows.Next() {
		item, err := scanArtifactRevision(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) UpdateArtifactMetadata(ctx context.Context, id, title, description string, expiresAt *time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	res, err := tx.ExecContext(ctx, `UPDATE clips SET title = ?, expires_at = ?, updated_at = ?
		WHERE id = ? AND kind = ? AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > ?)`,
		title, encodeNullTime(expiresAt), encodeTime(now), id, model.KindArtifact, encodeTime(now))
	if err != nil {
		return err
	}
	if count, _ := res.RowsAffected(); count == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `UPDATE artifacts SET description = ? WHERE clip_id = ?`, description, id); err != nil {
		return err
	}
	return tx.Commit()
}

func scanArtifactRevision(scanner interface{ Scan(...any) error }) (model.ArtifactRevision, error) {
	var revision model.ArtifactRevision
	var createdAt string
	err := scanner.Scan(&revision.ArtifactID, &revision.Revision, &revision.StorageKey, &revision.SourceName,
		&revision.SourceFormat, &revision.EntryPath, &revision.EntryKind, &revision.Hash, &revision.SourceSize,
		&revision.ExtractedSize, &revision.FileCount, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ArtifactRevision{}, ErrNotFound
	}
	if err != nil {
		return model.ArtifactRevision{}, err
	}
	revision.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	return revision, err
}
