// Package dijkstra provides a small, dependency-free implementation of
// Dijkstra's shortest path algorithm for directed graphs with non-negative
// floating point weights.
//
// A graph is built incrementally and then queried from a start node:
//
//	g := dijkstra.NewGraph()
//	if err := g.AddEdge("A", "B", 1); err != nil {
//		log.Fatal(err)
//	}
//	result, err := g.Dijkstra("A")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(result.Distances["B"]) // 1
//	path, err := result.Path("B")      // [A B]
package dijkstra

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Sentinel errors. They are wrapped with context, so test them with errors.Is.
var (
	// ErrUnknownNode reports a node that is not part of the graph.
	ErrUnknownNode = errors.New("dijkstra: unknown node")
	// ErrEmptyNode reports an empty node identifier.
	ErrEmptyNode = errors.New("dijkstra: empty node")
	// ErrNegativeWeight reports an edge weight below zero. Dijkstra's
	// algorithm is not defined for negative weights.
	ErrNegativeWeight = errors.New("dijkstra: negative edge weight")
	// ErrInvalidWeight reports a NaN or infinite edge weight.
	ErrInvalidWeight = errors.New("dijkstra: invalid edge weight")
	// ErrSelfLoop reports an edge whose endpoints are identical.
	ErrSelfLoop = errors.New("dijkstra: self loop")
	// ErrDuplicateEdge reports an edge that is already present.
	ErrDuplicateEdge = errors.New("dijkstra: duplicate edge")
	// ErrNoPath reports that no path exists between two nodes.
	ErrNoPath = errors.New("dijkstra: no path")
	// ErrNilGraph reports a nil *Graph.
	ErrNilGraph = errors.New("dijkstra: nil graph")
)

// Edge is a directed, weighted connection between two nodes.
type Edge struct {
	From   string
	To     string
	Weight float64
}

// Graph is a directed graph stored as an adjacency map of maps.
//
// The zero value is usable: the first successful AddNode or AddEdge call
// initialises the internal storage. A Graph is not safe for concurrent
// mutation.
type Graph struct {
	adj map[string]map[string]float64
}

// NewGraph returns an empty graph.
func NewGraph() *Graph {
	return &Graph{adj: make(map[string]map[string]float64)}
}

// AddNode adds id to the graph. Adding an existing node is a no-op. It returns
// ErrEmptyNode when id is empty.
func (g *Graph) AddNode(id string) error {
	if id == "" {
		return ErrEmptyNode
	}
	g.init()
	if _, ok := g.adj[id]; !ok {
		g.adj[id] = make(map[string]float64)
	}
	return nil
}

// AddEdge adds the directed edge from -> to with the given weight. Both
// endpoints are created when missing.
//
// It rejects empty node identifiers, negative, NaN or infinite weights, self
// loops and duplicate edges. A rejected edge leaves the graph untouched.
func (g *Graph) AddEdge(from, to string, weight float64) error {
	if from == "" || to == "" {
		return ErrEmptyNode
	}
	if math.IsNaN(weight) || math.IsInf(weight, 0) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidWeight, from, to)
	}
	if weight < 0 {
		return fmt.Errorf("%w: %s -> %s (%.2f)", ErrNegativeWeight, from, to, weight)
	}
	if from == to {
		return fmt.Errorf("%w: %s", ErrSelfLoop, from)
	}
	if _, exists := g.edge(from, to); exists {
		return fmt.Errorf("%w: %s -> %s", ErrDuplicateEdge, from, to)
	}

	g.init()
	for _, id := range []string{from, to} {
		if _, ok := g.adj[id]; !ok {
			g.adj[id] = make(map[string]float64)
		}
	}
	g.adj[from][to] = weight
	return nil
}

// HasNode reports whether id is part of the graph.
func (g *Graph) HasNode(id string) bool {
	if g == nil {
		return false
	}
	_, ok := g.adj[id]
	return ok
}

// Weight returns the weight of the edge from -> to and whether it exists.
func (g *Graph) Weight(from, to string) (float64, bool) {
	return g.edge(from, to)
}

// Nodes returns the node identifiers in ascending order.
func (g *Graph) Nodes() []string {
	if g == nil {
		return nil
	}
	nodes := make([]string, 0, len(g.adj))
	for id := range g.adj {
		nodes = append(nodes, id)
	}
	sort.Strings(nodes)
	return nodes
}

// Edges returns every edge, sorted by source node then destination node.
func (g *Graph) Edges() []Edge {
	if g == nil {
		return nil
	}
	edges := make([]Edge, 0, len(g.adj))
	for from, neighbours := range g.adj {
		for to, weight := range neighbours {
			edges = append(edges, Edge{From: from, To: to, Weight: weight})
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})
	return edges
}

// String renders the graph as sorted "from -> to (weight)" lines.
func (g *Graph) String() string {
	var b strings.Builder
	for _, edge := range g.Edges() {
		fmt.Fprintf(&b, "%s -> %s (%.2f)\n", edge.From, edge.To, edge.Weight)
	}
	return b.String()
}

func (g *Graph) init() {
	if g.adj == nil {
		g.adj = make(map[string]map[string]float64)
	}
}

func (g *Graph) edge(from, to string) (float64, bool) {
	if g == nil {
		return 0, false
	}
	neighbours, ok := g.adj[from]
	if !ok {
		return 0, false
	}
	weight, ok := neighbours[to]
	return weight, ok
}
