package server

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestPendingUploadsRejectDuplicateID(t *testing.T) {
	pending := newPendingUploads()
	upload, err := pending.start("same", "first.txt", 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pending.start("same", "second.txt", 20, nil); !errors.Is(err, errUploadConflict) {
		t.Fatalf("duplicate start error = %v", err)
	}
	pending.fail(upload, errors.New("done"))
}

func TestPendingUploadSnapshotsAreRaceSafe(t *testing.T) {
	pending := newPendingUploads()
	upload, err := pending.start("race", "race.txt", 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for index := 0; index < 20; index++ {
		workers.Add(2)
		go func(offset int) {
			defer workers.Done()
			value := time.Now().Add(time.Duration(offset) * time.Second)
			pending.patchExpiry("race", &value)
		}(index)
		go func() {
			defer workers.Done()
			pending.get("race")
			pending.expiresAt(upload)
		}()
	}
	workers.Wait()
	pending.fail(upload, errors.New("done"))
}
