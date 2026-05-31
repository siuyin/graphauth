package graph

import (
	"strings"
	"testing"
	"time"
)

func TestIdentifyTenants_BasicFiltering(t *testing.T) {
	entities := []DetectedEntity{
		{Type: "TenantID", Value: "tenant-abc", Confidence: 0.99},
		{Type: "TenantID", Value: "tenant-xyz", Confidence: 0.95},
		{Type: "SSN", Value: "123-45-6789", Confidence: 0.98},
		{Type: "UserID", Value: "user-123", Confidence: 0.90},
		{Type: "ProjectCodename", Value: "Orion", Confidence: 0.80},
	}

	got := IdentifyTenants(entities)

	// Expect: tenant-abc, tenant-xyz, user-123 (sorted)
	want := []string{"tenant-abc", "tenant-xyz", "user-123"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: expected %s, got %s", i, want[i], got[i])
		}
	}
}

func TestIdentifyTenants_Deduplication(t *testing.T) {
	entities := []DetectedEntity{
		{Type: "TenantID", Value: "tenant-abc", Confidence: 0.99},
		{Type: "TenantID", Value: "tenant-abc", Confidence: 0.85},
		{Type: "UserID", Value: "user-123", Confidence: 0.90},
		{Type: "UserID", Value: "user-123", Confidence: 0.75},
	}

	got := IdentifyTenants(entities)
	if len(got) != 2 {
		t.Errorf("expected 2 unique IDs, got %d: %v", len(got), got)
	}
	want := []string{"tenant-abc", "user-123"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: expected %s, got %s", i, want[i], got[i])
		}
	}
}

func TestIdentifyTenants_EmptyInput(t *testing.T) {
	got := IdentifyTenants(nil)
	if len(got) != 0 {
		t.Errorf("expected empty result for nil input, got %v", got)
	}

	got = IdentifyTenants([]DetectedEntity{})
	if len(got) != 0 {
		t.Errorf("expected empty result for empty input, got %v", got)
	}
}

func TestIdentifyTenants_NoMatchingTypes(t *testing.T) {
	entities := []DetectedEntity{
		{Type: "SSN", Value: "111-22-3333", Confidence: 0.99},
		{Type: "CreditCard", Value: "4111111111111111", Confidence: 0.95},
	}

	got := IdentifyTenants(entities)
	if len(got) != 0 {
		t.Errorf("expected no tenants, got %v", got)
	}
}

// sampleLog builds a multi-tenant log string and returns it along with a
// FileInfo describing it. Each line is tagged with a tenant ID prefix.
func sampleLog() (FileInfo, string) {
	lines := []string{
		"2024-01-01 10:00:00 [tenant-abc] user login successful",
		"2024-01-01 10:00:01 [tenant-abc] reading document reports.pdf",
		"2024-01-01 10:00:02 [tenant-xyz] user login successful",
		"2024-01-01 10:00:03 [tenant-xyz] writing document budget.xls",
		"2024-01-01 10:00:04 [tenant-abc] user logout",
	}
	content := strings.Join(lines, "\n")
	fi := FileInfo{
		Path:       "/var/log/app/audit.log",
		Format:     "log",
		Size:       int64(len(content)),
		ModifiedAt: time.Now(),
	}
	return fi, content
}

func TestPartitionMultiTenantContent_BasicSplit(t *testing.T) {
	fi, content := sampleLog()
	tenants := []string{"tenant-abc", "tenant-xyz"}

	parts := PartitionMultiTenantContent(fi, content, tenants)

	// Expected partitions:
	//  [0] tenant-abc lines 0-1
	//  [1] tenant-xyz lines 2-3
	//  [2] tenant-abc line 4
	if len(parts) != 3 {
		t.Fatalf("expected 3 partitions, got %d: %v", len(parts), parts)
	}

	if parts[0].PartitionKey != "tenant-abc" {
		t.Errorf("partition 0: expected tenant-abc, got %s", parts[0].PartitionKey)
	}
	if parts[1].PartitionKey != "tenant-xyz" {
		t.Errorf("partition 1: expected tenant-xyz, got %s", parts[1].PartitionKey)
	}
	if parts[2].PartitionKey != "tenant-abc" {
		t.Errorf("partition 2: expected tenant-abc, got %s", parts[2].PartitionKey)
	}
}

func TestPartitionMultiTenantContent_RawContent(t *testing.T) {
	fi, content := sampleLog()
	tenants := []string{"tenant-abc", "tenant-xyz"}

	parts := PartitionMultiTenantContent(fi, content, tenants)

	// Partition 0 should contain the first two tenant-abc lines.
	if !strings.Contains(parts[0].RawContent, "tenant-abc") {
		t.Errorf("partition 0 RawContent does not contain tenant-abc:\n%s", parts[0].RawContent)
	}
	if strings.Contains(parts[0].RawContent, "tenant-xyz") {
		t.Errorf("partition 0 RawContent should not contain tenant-xyz:\n%s", parts[0].RawContent)
	}
}

func TestPartitionMultiTenantContent_ByteOffsets(t *testing.T) {
	fi, content := sampleLog()
	tenants := []string{"tenant-abc", "tenant-xyz"}

	parts := PartitionMultiTenantContent(fi, content, tenants)

	// All byte offsets must be within the content boundaries.
	for i, p := range parts {
		if p.ByteOffsetStart < 0 {
			t.Errorf("partition %d: negative ByteOffsetStart %d", i, p.ByteOffsetStart)
		}
		if p.ByteOffsetEnd > int64(len(content)) {
			t.Errorf("partition %d: ByteOffsetEnd %d exceeds content length %d", i, p.ByteOffsetEnd, len(content))
		}
		if p.ByteOffsetStart > p.ByteOffsetEnd {
			t.Errorf("partition %d: ByteOffsetStart %d > ByteOffsetEnd %d", i, p.ByteOffsetStart, p.ByteOffsetEnd)
		}
	}

	// Partition 0 must start at byte 0.
	if parts[0].ByteOffsetStart != 0 {
		t.Errorf("first partition should start at byte 0, got %d", parts[0].ByteOffsetStart)
	}
}

func TestPartitionMultiTenantContent_LinesWithNoTenant(t *testing.T) {
	fi := FileInfo{Path: "/tmp/mixed.log", Format: "log"}
	content := strings.Join([]string{
		"[tenant-abc] record 1",
		"generic system event with no tenant tag",
		"[tenant-abc] record 2",
	}, "\n")
	tenants := []string{"tenant-abc"}

	parts := PartitionMultiTenantContent(fi, content, tenants)

	// The middle line has no tenant, so it splits tenant-abc into two partitions.
	if len(parts) != 2 {
		t.Fatalf("expected 2 partitions (split by non-tenant line), got %d", len(parts))
	}
	if parts[0].PartitionKey != "tenant-abc" || parts[1].PartitionKey != "tenant-abc" {
		t.Errorf("both partitions should be tenant-abc, got %s and %s",
			parts[0].PartitionKey, parts[1].PartitionKey)
	}
}

func TestPartitionMultiTenantContent_EmptyTenants(t *testing.T) {
	fi := FileInfo{Path: "/tmp/x.log", Format: "log"}
	parts := PartitionMultiTenantContent(fi, "some content", nil)
	if len(parts) != 0 {
		t.Errorf("expected no partitions for nil tenantIds, got %d", len(parts))
	}
}

func TestPartitionMultiTenantContent_EmptyContent(t *testing.T) {
	fi := FileInfo{Path: "/tmp/x.log", Format: "log"}
	parts := PartitionMultiTenantContent(fi, "", []string{"tenant-abc"})
	if len(parts) != 0 {
		t.Errorf("expected no partitions for empty content, got %d", len(parts))
	}
}

func TestPartitionMultiTenantContent_SingleTenant(t *testing.T) {
	fi := FileInfo{Path: "/tmp/single.log", Format: "log"}
	content := strings.Join([]string{
		"[tenant-abc] event A",
		"[tenant-abc] event B",
		"[tenant-abc] event C",
	}, "\n")

	parts := PartitionMultiTenantContent(fi, content, []string{"tenant-abc"})

	if len(parts) != 1 {
		t.Fatalf("expected 1 partition for single tenant, got %d", len(parts))
	}
	if parts[0].PartitionKey != "tenant-abc" {
		t.Errorf("expected tenant-abc, got %s", parts[0].PartitionKey)
	}
	if parts[0].ByteOffsetStart != 0 {
		t.Errorf("expected start=0, got %d", parts[0].ByteOffsetStart)
	}
}
