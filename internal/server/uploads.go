package server

import (
	"errors"
	"io"
	"sync"
	"time"

	"github.com/JadenJSJ/webclip/internal/model"
)

var (
	errUploadCanceled = errors.New("upload canceled")
	errUploadConflict = errors.New("upload ID already in use")
)

type pendingUpload struct {
	id        string
	fileName  string
	fileSize  int64
	startedAt time.Time
	done      chan struct{}
	expiresAt *time.Time
	clip      *model.Clip
	err       error
	canceled  bool
	finished  bool
}

type pendingUploadSnapshot struct {
	item      *pendingUpload
	id        string
	fileName  string
	fileSize  int64
	startedAt time.Time
	done      <-chan struct{}
	expiresAt *time.Time
	clip      *model.Clip
	err       error
}

type pendingUploads struct {
	mu    sync.Mutex
	items map[string]*pendingUpload
}

func newPendingUploads() *pendingUploads {
	return &pendingUploads{items: make(map[string]*pendingUpload)}
}

func (p *pendingUploads) start(id, fileName string, fileSize int64, expiresAt *time.Time) (*pendingUpload, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.items[id]; exists {
		return nil, errUploadConflict
	}
	item := &pendingUpload{id: id, fileName: fileName, fileSize: fileSize, expiresAt: cloneTime(expiresAt), startedAt: time.Now().UTC(), done: make(chan struct{})}
	p.items[id] = item
	return item, nil
}

func (p *pendingUploads) get(id string) (pendingUploadSnapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	item, ok := p.items[id]
	if !ok {
		return pendingUploadSnapshot{}, false
	}
	return snapshot(item), true
}

func (p *pendingUploads) state(item *pendingUpload) pendingUploadSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	return snapshot(item)
}

func (p *pendingUploads) patchExpiry(id string, expiresAt *time.Time) (pendingUploadSnapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	item, ok := p.items[id]
	if !ok {
		return pendingUploadSnapshot{}, false
	}
	item.expiresAt = cloneTime(expiresAt)
	return snapshot(item), true
}

func (p *pendingUploads) complete(item *pendingUpload, clip model.Clip) bool {
	p.mu.Lock()
	current, ok := p.items[item.id]
	if !ok || current != item || item.finished {
		p.mu.Unlock()
		return false
	}
	item.clip = &clip
	item.finished = true
	close(item.done)
	p.mu.Unlock()
	time.AfterFunc(5*time.Minute, func() { p.remove(item) })
	return true
}

func (p *pendingUploads) fail(item *pendingUpload, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	current, ok := p.items[item.id]
	if !ok || current != item || item.finished {
		return
	}
	item.err = err
	item.finished = true
	close(item.done)
	delete(p.items, item.id)
}

func (p *pendingUploads) cancel(id string) (pendingUploadSnapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	item, ok := p.items[id]
	if !ok || item.finished {
		return pendingUploadSnapshot{}, false
	}
	item.canceled = true
	item.err = errUploadCanceled
	item.finished = true
	result := snapshot(item)
	close(item.done)
	delete(p.items, id)
	return result, true
}

func (p *pendingUploads) canceled(item *pendingUpload) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return item.canceled
}

func (p *pendingUploads) expiresAt(item *pendingUpload) *time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	return cloneTime(item.expiresAt)
}

func (p *pendingUploads) remove(item *pendingUpload) {
	p.mu.Lock()
	if p.items[item.id] == item {
		delete(p.items, item.id)
	}
	p.mu.Unlock()
}

func snapshot(item *pendingUpload) pendingUploadSnapshot {
	var clip *model.Clip
	if item.clip != nil {
		value := *item.clip
		clip = &value
	}
	return pendingUploadSnapshot{
		item: item, id: item.id, fileName: item.fileName, fileSize: item.fileSize, startedAt: item.startedAt,
		done: item.done, expiresAt: cloneTime(item.expiresAt), clip: clip, err: item.err,
	}
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

type uploadProgressReader struct {
	reader     io.Reader
	onRead     func(int64)
	shouldStop func() bool
	uploaded   int64
}

func (r *uploadProgressReader) Read(buffer []byte) (int, error) {
	if r.shouldStop != nil && r.shouldStop() {
		return 0, errUploadCanceled
	}
	n, err := r.reader.Read(buffer)
	if r.shouldStop != nil && r.shouldStop() {
		return n, errUploadCanceled
	}
	if n > 0 {
		r.uploaded += int64(n)
		r.onRead(r.uploaded)
	}
	return n, err
}
