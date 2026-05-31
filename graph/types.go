package graph

import "time"

// FileInfo describes a scanned file in the repository.
type FileInfo struct {
	Path       string
	Format     string // e.g., "pdf", "png", "xlsx", "log"
	Size       int64
	ModifiedAt time.Time
}

// DetectedEntity represents a sensitive marker found within a document.
type DetectedEntity struct {
	Type       string  // e.g., "SSN", "CreditCard", "ProjectCodename", "TenantID", "UserID"
	Value      string  // e.g., "XXX-XX-XXXX", "Project Orion", "tenant-abc", "user-123"
	Confidence float64 // Extraction confidence score (0.0 to 1.0)
}

// DocumentMetadata holds extracted metadata from a document.
type DocumentMetadata struct {
	Owner       string
	Author      string
	Title       string
	Labels      []string
	CustomField map[string]string
}

// AccessControlEntry represents a filesystem-level ACL entry.
type AccessControlEntry struct {
	Identity string
	Action   string // e.g., "Read", "Write", "Owner"
}

// ContentPartition represents a virtual chunk of a multi-tenant file,
// containing content belonging to a single tenant or user.
type ContentPartition struct {
	PartitionKey    string // e.g., "tenant-abc" or "user-123"
	RawContent      string // The filtered log lines or document section
	ByteOffsetStart int64
	ByteOffsetEnd   int64
}
