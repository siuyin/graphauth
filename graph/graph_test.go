package graph

import (
	"testing"
)

func TestNewGraph(t *testing.T) {
	g := NewGraph()
	if g == nil {
		t.Fatal("NewGraph returned nil")
	}
	if len(g.Nodes) != 0 {
		t.Errorf("expected 0 nodes, got %d", len(g.Nodes))
	}
	if len(g.Edges) != 0 {
		t.Errorf("expected 0 edges, got %d", len(g.Edges))
	}
}

func TestAddAndGetNode(t *testing.T) {
	g := NewGraph()

	n := g.AddNode("user-1", NodeTypeIdentity, map[string]string{"name": "Alice"})
	if n == nil {
		t.Fatal("AddNode returned nil")
	}
	if n.ID != "user-1" {
		t.Errorf("expected ID user-1, got %s", n.ID)
	}
	if n.Type != NodeTypeIdentity {
		t.Errorf("expected type %s, got %s", NodeTypeIdentity, n.Type)
	}
	if n.Properties["name"] != "Alice" {
		t.Errorf("expected name Alice, got %s", n.Properties["name"])
	}

	got := g.GetNode("user-1")
	if got != n {
		t.Error("GetNode did not return the same node pointer")
	}
}

func TestGetNodeMissing(t *testing.T) {
	g := NewGraph()
	if g.GetNode("nonexistent") != nil {
		t.Error("expected nil for missing node")
	}
}

func TestAddNodeMergesProperties(t *testing.T) {
	g := NewGraph()
	g.AddNode("res-1", NodeTypeResource, map[string]string{"a": "1"})
	g.AddNode("res-1", NodeTypeResource, map[string]string{"b": "2"})

	n := g.GetNode("res-1")
	if n.Properties["a"] != "1" {
		t.Errorf("expected a=1, got %s", n.Properties["a"])
	}
	if n.Properties["b"] != "2" {
		t.Errorf("expected b=2, got %s", n.Properties["b"])
	}
}

func TestAddEdge(t *testing.T) {
	g := NewGraph()
	g.AddNode("user-1", NodeTypeIdentity, nil)
	g.AddNode("group-hr", NodeTypeGroup, nil)

	e := g.AddEdge("user-1", "group-hr", EdgeTypeMemberOf, map[string]string{"since": "2024"})
	if e == nil {
		t.Fatal("AddEdge returned nil")
	}
	if e.From != "user-1" || e.To != "group-hr" || e.Type != EdgeTypeMemberOf {
		t.Errorf("edge fields incorrect: %+v", e)
	}
	if e.Properties["since"] != "2024" {
		t.Errorf("expected since=2024, got %s", e.Properties["since"])
	}
}

func TestFindEdgesWildcards(t *testing.T) {
	g := NewGraph()
	g.AddEdge("A", "B", EdgeTypeChildOf, nil)
	g.AddEdge("A", "C", EdgeTypeChildOf, nil)
	g.AddEdge("B", "C", EdgeTypeMemberOf, nil)

	// All edges from A
	edges := g.FindEdges("A", "", "")
	if len(edges) != 2 {
		t.Errorf("expected 2 edges from A, got %d", len(edges))
	}

	// All edges to C
	edges = g.FindEdges("", "C", "")
	if len(edges) != 2 {
		t.Errorf("expected 2 edges to C, got %d", len(edges))
	}

	// All ChildOf edges
	edges = g.FindEdges("", "", EdgeTypeChildOf)
	if len(edges) != 2 {
		t.Errorf("expected 2 ChildOf edges, got %d", len(edges))
	}

	// Specific edge
	edges = g.FindEdges("A", "B", EdgeTypeChildOf)
	if len(edges) != 1 {
		t.Errorf("expected 1 specific edge, got %d", len(edges))
	}

	// Non-existent
	edges = g.FindEdges("X", "Y", EdgeTypeChildOf)
	if len(edges) != 0 {
		t.Errorf("expected 0 edges, got %d", len(edges))
	}
}
