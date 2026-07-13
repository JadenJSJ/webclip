package store

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/JadenJSJ/webclip/internal/model"
)

func TestArtifactRevisionsAllocateConsecutiveZeroBasedNumbers(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	artifact := model.Clip{
		ID: "artifact", Kind: model.KindArtifact, Hash: "zero", Title: "Artifact", MimeType: "text/html",
		FileName: "index.html", FileSize: 10, CreatedAt: now, UpdatedAt: now, Rank: float64(now.UnixMicro()),
	}
	initial := model.ArtifactRevision{
		StorageKey: "storage-zero", SourceName: "index.html", SourceFormat: "single", EntryPath: "index.html",
		EntryKind: "html", Hash: "zero", SourceSize: 10, ExtractedSize: 10, FileCount: 1, CreatedAt: now,
	}
	if err := st.CreateArtifact(ctx, artifact, "", initial); err != nil {
		t.Fatal(err)
	}

	const workers = 8
	numbers := make(chan int, workers)
	errors := make(chan error, workers)
	var group sync.WaitGroup
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			revision := initial
			revision.StorageKey = "storage-" + time.Duration(index).String()
			revision.Hash = revision.StorageKey
			created, err := st.AppendArtifactRevision(ctx, artifact.ID, revision)
			if err != nil {
				errors <- err
				return
			}
			numbers <- created.Revision
		}(index)
	}
	group.Wait()
	close(numbers)
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	got := make([]int, 0, workers)
	for number := range numbers {
		got = append(got, number)
	}
	sort.Ints(got)
	for index, number := range got {
		if want := index + 1; number != want {
			t.Fatalf("revision numbers = %v, want 1 through %d", got, workers)
		}
	}
	summary, err := st.GetArtifactSummary(ctx, artifact.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.LatestRevision != workers || summary.RevisionCount != workers+1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}
