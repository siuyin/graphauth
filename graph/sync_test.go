package graph

import (
	"fmt"
	"strings"
	"testing"
)

func TestSyncVirtualPartitions_NodesCreated(t *testing.T) {
	g := NewGraph()

	// Add the physical resource.
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, map[string]string{"path": "/var/log/audit.log"})

	partitions := []ContentPartition{
		{PartitionKey: "tenant-abc", RawContent: "line1\nline2", ByteOffsetStart: 0, ByteOffsetEnd: 10},
		{PartitionKey: "tenant-xyz", RawContent: "line3", ByteOffsetStart: 11, ByteOffsetEnd: 15},
	}

	SyncVirtualPartitions(g, physicalId, partitions)

	// Tenant nodes must exist.
	if g.GetNode("tenant-abc") == nil {
		t.Error("tenant-abc node was not created")
	}
	if g.GetNode("tenant-xyz") == nil {
		t.Error("tenant-xyz node was not created")
	}

	// Virtual resource nodes must exist with the expected composite IDs.
	for i, p := range partitions {
		virtualId := fmt.Sprintf("%s::%s::%d", physicalId, p.PartitionKey, i)
		n := g.GetNode(virtualId)
		if n == nil {
			t.Errorf("virtual resource node %s was not created", virtualId)
			continue
		}
		if n.Type != NodeTypeResource {
			t.Errorf("node %s: expected type %s, got %s", virtualId, NodeTypeResource, n.Type)
		}
		if n.Properties["virtual"] != "true" {
			t.Errorf("node %s: expected virtual=true", virtualId)
		}
		if n.Properties["partitionKey"] != p.PartitionKey {
			t.Errorf("node %s: expected partitionKey=%s, got %s", virtualId, p.PartitionKey, n.Properties["partitionKey"])
		}
	}
}

func TestSyncVirtualPartitions_ChildOfEdges(t *testing.T) {
	g := NewGraph()
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, nil)

	partitions := []ContentPartition{
		{PartitionKey: "tenant-abc", RawContent: "data", ByteOffsetStart: 0, ByteOffsetEnd: 4},
	}
	SyncVirtualPartitions(g, physicalId, partitions)

	virtualId := fmt.Sprintf("%s::%s::0", physicalId, "tenant-abc")
	childOfEdges := g.FindEdges(virtualId, physicalId, EdgeTypeChildOf)
	if len(childOfEdges) != 1 {
		t.Errorf("expected 1 ChildOf edge from %s to %s, got %d", virtualId, physicalId, len(childOfEdges))
	}
}

func TestSyncVirtualPartitions_BelongsToTenantEdges(t *testing.T) {
	g := NewGraph()
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, nil)

	partitions := []ContentPartition{
		{PartitionKey: "tenant-abc", RawContent: "data", ByteOffsetStart: 0, ByteOffsetEnd: 4},
		{PartitionKey: "tenant-xyz", RawContent: "more", ByteOffsetStart: 5, ByteOffsetEnd: 9},
	}
	SyncVirtualPartitions(g, physicalId, partitions)

	for i, p := range partitions {
		virtualId := fmt.Sprintf("%s::%s::%d", physicalId, p.PartitionKey, i)
		edges := g.FindEdges(virtualId, p.PartitionKey, EdgeTypeBelongsToTenant)
		if len(edges) != 1 {
			t.Errorf("partition %d: expected 1 BelongsToTenant edge, got %d", i, len(edges))
		}
	}
}

func TestSyncVirtualPartitions_TenantNodeType(t *testing.T) {
	g := NewGraph()
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, nil)

	partitions := []ContentPartition{
		{PartitionKey: "tenant-abc", RawContent: "x", ByteOffsetStart: 0, ByteOffsetEnd: 1},
	}
	SyncVirtualPartitions(g, physicalId, partitions)

	n := g.GetNode("tenant-abc")
	if n == nil {
		t.Fatal("tenant-abc node not found")
	}
	if n.Type != NodeTypeTenant {
		t.Errorf("expected node type %s, got %s", NodeTypeTenant, n.Type)
	}
}

func TestSyncVirtualPartitions_IdempotentTenantNodes(t *testing.T) {
	g := NewGraph()
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, nil)

	// Two partitions for the same tenant — the tenant node should only exist once.
	partitions := []ContentPartition{
		{PartitionKey: "tenant-abc", RawContent: "a", ByteOffsetStart: 0, ByteOffsetEnd: 1},
		{PartitionKey: "tenant-abc", RawContent: "b", ByteOffsetStart: 2, ByteOffsetEnd: 3},
	}
	SyncVirtualPartitions(g, physicalId, partitions)

	tenantCount := 0
	for _, n := range g.Nodes {
		if n.Type == NodeTypeTenant && strings.Contains(n.ID, "tenant-abc") {
			tenantCount++
		}
	}
	if tenantCount != 1 {
		t.Errorf("expected 1 tenant-abc node, got %d", tenantCount)
	}
}

func TestSyncVirtualPartitions_EmptyPartitions(t *testing.T) {
	g := NewGraph()
	physicalId := "resource::audit.log"
	g.AddNode(physicalId, NodeTypeResource, nil)

	SyncVirtualPartitions(g, physicalId, nil)

	// Only the physical resource node should exist; no extra nodes or edges.
	if len(g.Nodes) != 1 {
		t.Errorf("expected 1 node (physical resource), got %d", len(g.Nodes))
	}
	if len(g.Edges) != 0 {
		t.Errorf("expected 0 edges, got %d", len(g.Edges))
	}
}
