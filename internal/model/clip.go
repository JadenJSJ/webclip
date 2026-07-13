package model

import "time"

type ClipKind string

const (
	KindText     ClipKind = "text"
	KindImage    ClipKind = "image"
	KindFile     ClipKind = "file"
	KindHTML     ClipKind = "html"
	KindMarkdown ClipKind = "markdown"
	KindArtifact ClipKind = "artifact"
)

type Clip struct {
	ID             string
	Kind           ClipKind
	Hash           string
	Title          string
	Content        string
	ContentPreview string
	MimeType       string
	FileName       string
	DiskName       string
	FileSize       int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ExpiresAt      *time.Time
	PinnedAt       *time.Time
	Rank           float64
	Artifact       *ArtifactSummary
}

type ClipLinks struct {
	Content   string `json:"content"`
	Download  string `json:"download"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Viewer    string `json:"viewer,omitempty"`
	Revisions string `json:"revisions,omitempty"`
}

type ArtifactSummary struct {
	Description    string `json:"description,omitempty"`
	LatestRevision int    `json:"latestRevision"`
	RevisionCount  int    `json:"revisionCount"`
	EntryPath      string `json:"entryPath"`
	EntryKind      string `json:"entryKind"`
	SourceFormat   string `json:"sourceFormat"`
}

type ArtifactRevision struct {
	ArtifactID    string    `json:"artifactId"`
	Revision      int       `json:"revision"`
	StorageKey    string    `json:"-"`
	SourceName    string    `json:"sourceName"`
	SourceFormat  string    `json:"sourceFormat"`
	EntryPath     string    `json:"entryPath"`
	EntryKind     string    `json:"entryKind"`
	Hash          string    `json:"hash"`
	SourceSize    int64     `json:"sourceSize"`
	ExtractedSize int64     `json:"extractedSize"`
	FileCount     int       `json:"fileCount"`
	CreatedAt     time.Time `json:"createdAt"`
}

type ArtifactRevisionLinks struct {
	Viewer   string `json:"viewer"`
	Content  string `json:"content"`
	Download string `json:"download"`
}

type ArtifactRevisionDTO struct {
	ArtifactRevision
	Links ArtifactRevisionLinks `json:"links"`
}

type ClipDTO struct {
	ID             string           `json:"id"`
	Kind           ClipKind         `json:"kind"`
	Title          string           `json:"title,omitempty"`
	ContentPreview string           `json:"contentPreview,omitempty"`
	MimeType       string           `json:"mimeType,omitempty"`
	FileName       string           `json:"fileName,omitempty"`
	FileSize       int64            `json:"fileSize,omitempty"`
	CreatedAt      time.Time        `json:"createdAt"`
	UpdatedAt      *time.Time       `json:"updatedAt,omitempty"`
	ExpiresAt      *time.Time       `json:"expiresAt,omitempty"`
	PinnedAt       *time.Time       `json:"pinnedAt,omitempty"`
	Rank           float64          `json:"rank"`
	Artifact       *ArtifactSummary `json:"artifact,omitempty"`
	Links          *ClipLinks       `json:"links,omitempty"`
}

type ListResult struct {
	Items      []Clip
	NextCursor string
	HasMore    bool
	Total      int
}

func ArtifactEntryMimeType(entryKind string) string {
	switch entryKind {
	case "html":
		return "text/html"
	case "markdown":
		return "text/markdown"
	default:
		return "application/octet-stream"
	}
}
