package graph

import (
	"sort"
	"strings"
)

// IdentifyTenants processes a slice of DetectedEntity values and returns the
// unique, sorted set of Tenant/User IDs found within them.
//
// Only entities whose Type is "TenantID" or "UserID" are considered, as these
// represent the logical tenant boundaries described in graph.md Section 3B.
func IdentifyTenants(entities []DetectedEntity) []string {
	seen := make(map[string]struct{})
	for _, e := range entities {
		if e.Type == "TenantID" || e.Type == "UserID" {
			seen[e.Value] = struct{}{}
		}
	}

	tenants := make([]string, 0, len(seen))
	for t := range seen {
		tenants = append(tenants, t)
	}
	sort.Strings(tenants)
	return tenants
}

// PartitionMultiTenantContent segments the textContent of a file into virtual
// ContentPartition chunks, one per contiguous block of lines belonging to the
// same tenant.
//
// Matching is performed by simple substring containment: a line is assigned to
// the first tenant ID that appears as a substring within that line. Lines that
// match no tenant are skipped (they are not included in any partition).
//
// ByteOffsetStart and ByteOffsetEnd are byte positions within textContent,
// allowing callers to seek directly into the original file.
func PartitionMultiTenantContent(file FileInfo, textContent string, tenantIds []string) []ContentPartition {
	if len(tenantIds) == 0 || textContent == "" {
		return nil
	}

	var partitions []ContentPartition

	// Track the current open partition being built.
	currentKey := ""
	currentLines := []string{}
	currentStart := int64(-1)
	bytePos := int64(0)

	lines := splitLines(textContent)

	for _, line := range lines {
		lineLen := int64(len(line)) + 1 // +1 for the '\n' separator

		matched := matchTenant(line, tenantIds)

		if matched == "" {
			// Line belongs to no tenant – flush current partition if open.
			if currentKey != "" {
				partitions = append(partitions, buildPartition(currentKey, currentLines, currentStart, bytePos-1))
				currentKey = ""
				currentLines = nil
				currentStart = -1
			}
		} else if matched != currentKey {
			// Tenant changed – flush previous partition and start a new one.
			if currentKey != "" {
				partitions = append(partitions, buildPartition(currentKey, currentLines, currentStart, bytePos-1))
			}
			currentKey = matched
			currentLines = []string{line}
			currentStart = bytePos
		} else {
			// Same tenant – accumulate line.
			currentLines = append(currentLines, line)
		}

		bytePos += lineLen
	}

	// Flush final open partition.
	if currentKey != "" {
		end := bytePos
		if end > 0 {
			end-- // trim the trailing newline position
		}
		partitions = append(partitions, buildPartition(currentKey, currentLines, currentStart, end))
	}

	return partitions
}

// matchTenant returns the first tenant ID found as a substring of line,
// or an empty string if none match.
func matchTenant(line string, tenantIds []string) string {
	for _, tid := range tenantIds {
		if strings.Contains(line, tid) {
			return tid
		}
	}
	return ""
}

// splitLines splits content on newlines, preserving empty lines but trimming
// a final trailing newline to avoid a spurious empty entry.
func splitLines(content string) []string {
	content = strings.TrimRight(content, "\n")
	if content == "" {
		return nil
	}
	return strings.Split(content, "\n")
}

// buildPartition assembles a ContentPartition from its accumulated components.
func buildPartition(key string, lines []string, start, end int64) ContentPartition {
	return ContentPartition{
		PartitionKey:    key,
		RawContent:      strings.Join(lines, "\n"),
		ByteOffsetStart: start,
		ByteOffsetEnd:   end,
	}
}
