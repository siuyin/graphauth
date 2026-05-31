package graph

import "fmt"

// SyncVirtualPartitions creates virtual Resource nodes and the associated
// graph edges for each ContentPartition produced by PartitionMultiTenantContent.
//
// For every partition it:
//  1. Ensures a Tenant node exists for the partition key.
//  2. Creates a virtual Resource node with a deterministic composite ID.
//  3. Adds a ChildOf edge from the virtual resource to the physical resource.
//  4. Adds a BelongsToTenant edge from the virtual resource to the tenant.
//
// Virtual resource IDs use the format:
//
//	"{physicalResourceId}::{partitionKey}::{index}"
//
// This matches graph.md Section 3D which states virtual partitions are linked
// via ChildOf to the parent physical file and via BelongsToTenant to their
// respective Tenant node.
func SyncVirtualPartitions(g *Graph, physicalResourceId string, partitions []ContentPartition) {
	for i, p := range partitions {
		// 1. Ensure tenant node exists.
		tenantId := p.PartitionKey
		g.AddNode(tenantId, NodeTypeTenant, map[string]string{
			"name": tenantId,
		})

		// 2. Create the virtual resource node.
		virtualId := fmt.Sprintf("%s::%s::%d", physicalResourceId, p.PartitionKey, i)
		g.AddNode(virtualId, NodeTypeResource, map[string]string{
			"partitionKey":    p.PartitionKey,
			"byteOffsetStart": fmt.Sprintf("%d", p.ByteOffsetStart),
			"byteOffsetEnd":   fmt.Sprintf("%d", p.ByteOffsetEnd),
			"virtual":         "true",
			"physicalParent":  physicalResourceId,
		})

		// 3. ChildOf edge: virtual resource -> physical resource.
		g.AddEdge(virtualId, physicalResourceId, EdgeTypeChildOf, nil)

		// 4. BelongsToTenant edge: virtual resource -> tenant.
		g.AddEdge(virtualId, tenantId, EdgeTypeBelongsToTenant, nil)
	}
}
