package dijkstra_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	dijkstra "github.com/SamyAlderson/dijkstra-go"
)

func TestZeroValueGraphIsUsable(t *testing.T) {
	var graph dijkstra.Graph
	if err := graph.AddEdge("A", "B", 2.5); err != nil {
		t.Fatalf("AddEdge on zero value graph: %v", err)
	}
	if !graph.HasNode("A") || !graph.HasNode("B") {
		t.Fatalf("AddEdge must create both endpoints, got nodes %v", graph.Nodes())
	}
	weight, ok := graph.Weight("A", "B")
	if !ok || weight != 2.5 {
		t.Fatalf("Weight(A, B) = %v, %v; want 2.5, true", weight, ok)
	}
}

func TestAddNode(t *testing.T) {
	graph := dijkstra.NewGraph()
	if err := graph.AddNode("A"); err != nil {
		t.Fatalf("AddNode(A): %v", err)
	}
	if err := graph.AddNode("A"); err != nil {
		t.Fatalf("adding an existing node must be a no-op: %v", err)
	}
	if got, want := graph.Nodes(), []string{"A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Nodes() = %v, want %v", got, want)
	}
	if err := graph.AddNode(""); !errors.Is(err, dijkstra.ErrEmptyNode) {
		t.Fatalf("AddNode(\"\") = %v, want ErrEmptyNode", err)
	}
}

func TestAddEdgeValidation(t *testing.T) {
	tests := []struct {
		name   string
		from   string
		to     string
		weight float64
		want   error
	}{
		{name: "negative weight", from: "A", to: "B", weight: -1, want: dijkstra.ErrNegativeWeight},
		{name: "NaN weight", from: "A", to: "B", weight: math.NaN(), want: dijkstra.ErrInvalidWeight},
		{name: "infinite weight", from: "A", to: "B", weight: math.Inf(1), want: dijkstra.ErrInvalidWeight},
		{name: "self loop", from: "A", to: "A", weight: 1, want: dijkstra.ErrSelfLoop},
		{name: "empty source", from: "", to: "B", weight: 1, want: dijkstra.ErrEmptyNode},
		{name: "empty destination", from: "A", to: "", weight: 1, want: dijkstra.ErrEmptyNode},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			graph := dijkstra.NewGraph()
			err := graph.AddEdge(test.from, test.to, test.weight)
			if !errors.Is(err, test.want) {
				t.Fatalf("AddEdge(%q, %q, %v) = %v, want %v", test.from, test.to, test.weight, err, test.want)
			}
			if nodes := graph.Nodes(); len(nodes) != 0 {
				t.Fatalf("a rejected edge must not create nodes, got %v", nodes)
			}
		})
	}
}

func TestAddEdgeDuplicate(t *testing.T) {
	graph := dijkstra.NewGraph()
	if err := graph.AddEdge("A", "B", 1); err != nil {
		t.Fatalf("AddEdge(A, B, 1): %v", err)
	}
	if err := graph.AddEdge("A", "B", 9); !errors.Is(err, dijkstra.ErrDuplicateEdge) {
		t.Fatalf("second AddEdge(A, B) = %v, want ErrDuplicateEdge", err)
	}
	if weight, _ := graph.Weight("A", "B"); weight != 1 {
		t.Fatalf("the original weight must be kept, got %v", weight)
	}
}

func TestZeroWeightEdgeIsAllowed(t *testing.T) {
	graph := dijkstra.NewGraph()
	if err := graph.AddEdge("A", "B", 0); err != nil {
		t.Fatalf("a zero weight is valid: %v", err)
	}
	if weight, ok := graph.Weight("A", "B"); !ok || weight != 0 {
		t.Fatalf("Weight(A, B) = %v, %v; want 0, true", weight, ok)
	}
}

func TestNodesAndEdgesAreSorted(t *testing.T) {
	graph := dijkstra.NewGraph()
	mustEdge(t, graph, "B", "C", 3)
	mustEdge(t, graph, "A", "C", 2)
	mustEdge(t, graph, "A", "B", 1)

	if got, want := graph.Nodes(), []string{"A", "B", "C"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Nodes() = %v, want %v", got, want)
	}
	want := []dijkstra.Edge{
		{From: "A", To: "B", Weight: 1},
		{From: "A", To: "C", Weight: 2},
		{From: "B", To: "C", Weight: 3},
	}
	if got := graph.Edges(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Edges() = %v, want %v", got, want)
	}
}

func TestNilGraphAccessors(t *testing.T) {
	var graph *dijkstra.Graph
	if graph.Nodes() != nil {
		t.Fatalf("Nodes() on a nil graph must be nil")
	}
	if graph.Edges() != nil {
		t.Fatalf("Edges() on a nil graph must be nil")
	}
	if graph.HasNode("A") {
		t.Fatalf("HasNode on a nil graph must be false")
	}
	if _, ok := graph.Weight("A", "B"); ok {
		t.Fatalf("Weight on a nil graph must report false")
	}
}

func mustEdge(t *testing.T, graph *dijkstra.Graph, from, to string, weight float64) {
	t.Helper()
	if err := graph.AddEdge(from, to, weight); err != nil {
		t.Fatalf("AddEdge(%q, %q, %v): %v", from, to, weight, err)
	}
}
