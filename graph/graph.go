// Package graph implements an in-memory knowledge graph for identity and
// access management, supporting content-aware classification and multi-tenant
// partitioning as described in graph.md.
package graph

// Node type constants – correspond to the vertex types in graph.md Section 1.
const (
	NodeTypeIdentity         = "Identity"
	NodeTypeGroup            = "Group"
	NodeTypeResource         = "Resource"
	NodeTypeTenant           = "Tenant"
	NodeTypeSensitivityLabel = "SensitivityLabel"
	NodeTypeEntity           = "Entity"
)

// Edge type constants – correspond to the relationship types in graph.md Section 1.
const (
	EdgeTypeMemberOf           = "MemberOf"
	EdgeTypeChildOf            = "ChildOf"
	EdgeTypeBelongsToTenant    = "BelongsToTenant"
	EdgeTypeHasClassification  = "HasClassification"
	EdgeTypeContainsEntity     = "ContainsEntity"
	EdgeTypeAllowedAccess      = "AllowedAccess"
	EdgeTypeGrantsExplicitAccess = "GrantsExplicitAccess"
)

// Node represents a vertex in the knowledge graph.
type Node struct {
	ID         string
	Type       string
	Properties map[string]string
}

// Edge represents a directed relationship between two nodes.
type Edge struct {
	From       string
	To         string
	Type       string
	Properties map[string]string
}

// Graph is an in-memory knowledge graph storing nodes and edges.
type Graph struct {
	Nodes map[string]*Node
	Edges []*Edge
}

// NewGraph creates and returns an empty Graph.
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
		Edges: make([]*Edge, 0),
	}
}

// AddNode inserts a node with the given id, type, and properties into the graph.
// If a node with the same id already exists its properties are merged (new values
// overwrite existing ones) and the existing node is returned.
func (g *Graph) AddNode(id, nodeType string, props map[string]string) *Node {
	if existing, ok := g.Nodes[id]; ok {
		for k, v := range props {
			existing.Properties[k] = v
		}
		return existing
	}
	n := &Node{
		ID:         id,
		Type:       nodeType,
		Properties: make(map[string]string),
	}
	for k, v := range props {
		n.Properties[k] = v
	}
	g.Nodes[id] = n
	return n
}

// GetNode retrieves a node by id, returning nil if not found.
func (g *Graph) GetNode(id string) *Node {
	return g.Nodes[id]
}

// AddEdge adds a directed edge from->to with the given type and properties.
// Duplicate edges (same from, to, and type) are allowed and will be added again.
func (g *Graph) AddEdge(from, to, edgeType string, props map[string]string) *Edge {
	p := make(map[string]string)
	for k, v := range props {
		p[k] = v
	}
	e := &Edge{From: from, To: to, Type: edgeType, Properties: p}
	g.Edges = append(g.Edges, e)
	return e
}

// FindEdges returns edges matching the given criteria. An empty string for
// from, to, or edgeType acts as a wildcard that matches any value.
func (g *Graph) FindEdges(from, to, edgeType string) []*Edge {
	var result []*Edge
	for _, e := range g.Edges {
		if from != "" && e.From != from {
			continue
		}
		if to != "" && e.To != to {
			continue
		}
		if edgeType != "" && e.Type != edgeType {
			continue
		}
		result = append(result, e)
	}
	return result
}
