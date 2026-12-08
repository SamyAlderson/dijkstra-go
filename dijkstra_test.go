package dijkstra_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	dijkstra "github.com/SamyAlderson/dijkstra-go"
)

// sampleGraph is the graph used throughout the distance tests:
//
//	A -> B (1), A -> C (4), B -> C (2), B -> D (5), C -> D (1), D -> E (3)
//	F is present but unreachable.
func sampleGraph(t *testing.T) *dijkstra.Graph {
	t.Helper()
	graph := dijkstra.NewGraph()
	mustEdge(t, graph, "A", "B", 1)
	mustEdge(t, graph, "A", "C", 4)
	mustEdge(t, graph, "B", "C", 2)
	mustEdge(t, graph, "B", "D", 5)
	mustEdge(t, graph, "C", "D", 1)
	mustEdge(t, graph, "D", "E", 3)
	if err := graph.AddNode("F"); err != nil {
		t.Fatalf("AddNode(F): %v", err)
	}
	return graph
}

func TestDijkstraShortestDistances(t *testing.T) {
	result, err := sampleGraph(t).Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	if result.Start != "A" {
		t.Fatalf("Start = %q, want A", result.Start)
	}

	want := map[string]float64{"A": 0, "B": 1, "C": 3, "D": 4, "E": 7}
	for node, distance := range want {
		got, err := result.Distance(node)
		if err != nil {
			t.Fatalf("Distance(%q): %v", node, err)
		}
		if got != distance {
			t.Errorf("Distance(%q) = %v, want %v", node, got, distance)
		}
	}
	if !math.IsInf(result.Distances["F"], 1) {
		t.Errorf("Distance(F) = %v, want +Inf", result.Distances["F"])
	}
	if result.Reachable("F") {
		t.Errorf("Reachable(F) must be false")
	}
	if _, ok := result.Predecessors["A"]; ok {
		t.Errorf("the start node must not have a predecessor")
	}
}

func TestDijkstraPath(t *testing.T) {
	result, err := sampleGraph(t).Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	path, err := result.Path("E")
	if err != nil {
		t.Fatalf("Path(E): %v", err)
	}
	if want := []string{"A", "B", "C", "D", "E"}; !reflect.DeepEqual(path, want) {
		t.Fatalf("Path(E) = %v, want %v", path, want)
	}
}

func TestDijkstraSingleNode(t *testing.T) {
	graph := dijkstra.NewGraph()
	if err := graph.AddNode("A"); err != nil {
		t.Fatalf("AddNode(A): %v", err)
	}
	result, err := graph.Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	path, err := result.Path("A")
	if err != nil {
		t.Fatalf("Path(A): %v", err)
	}
	if !reflect.DeepEqual(path, []string{"A"}) {
		t.Fatalf("Path(A) = %v, want [A]", path)
	}
	if distance, _ := result.Distance("A"); distance != 0 {
		t.Fatalf("Distance(A) = %v, want 0", distance)
	}
}

func TestDijkstraFractionalWeights(t *testing.T) {
	graph := dijkstra.NewGraph()
	mustEdge(t, graph, "A", "B", 0.5)
	mustEdge(t, graph, "B", "C", 0.25)
	mustEdge(t, graph, "A", "C", 1)

	result, err := graph.Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	if distance, _ := result.Distance("C"); distance != 0.75 {
		t.Fatalf("Distance(C) = %v, want 0.75", distance)
	}
	path, err := result.Path("C")
	if err != nil {
		t.Fatalf("Path(C): %v", err)
	}
	if want := []string{"A", "B", "C"}; !reflect.DeepEqual(path, want) {
		t.Fatalf("Path(C) = %v, want %v", path, want)
	}
}

func TestDijkstraZeroWeightEdge(t *testing.T) {
	graph := dijkstra.NewGraph()
	mustEdge(t, graph, "A", "B", 0)
	mustEdge(t, graph, "B", "C", 1)

	result, err := graph.Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	if distance, _ := result.Distance("C"); distance != 1 {
		t.Fatalf("Distance(C) = %v, want 1", distance)
	}
}

func TestDijkstraIsDeterministic(t *testing.T) {
	// B and C are both two hops from A, so the predecessor of D depends on
	// the tie-break. The queue breaks ties on the node name, which makes
	// B win over C.
	graph := dijkstra.NewGraph()
	mustEdge(t, graph, "A", "B", 2)
	mustEdge(t, graph, "A", "C", 2)
	mustEdge(t, graph, "B", "D", 0)
	mustEdge(t, graph, "C", "D", 0)

	for run := 0; run < 20; run++ {
		result, err := graph.Dijkstra("A")
		if err != nil {
			t.Fatalf("Dijkstra(A): %v", err)
		}
		path, err := result.Path("D")
		if err != nil {
			t.Fatalf("Path(D): %v", err)
		}
		if want := []string{"A", "B", "D"}; !reflect.DeepEqual(path, want) {
			t.Fatalf("run %d: Path(D) = %v, want %v", run, path, want)
		}
	}
}

func TestDijkstraUnknownStart(t *testing.T) {
	graph := sampleGraph(t)
	if _, err := graph.Dijkstra("Z"); !errors.Is(err, dijkstra.ErrUnknownNode) {
		t.Fatalf("Dijkstra(Z) = %v, want ErrUnknownNode", err)
	}
}

func TestDijkstraNilGraph(t *testing.T) {
	var graph *dijkstra.Graph
	if _, err := graph.Dijkstra("A"); !errors.Is(err, dijkstra.ErrNilGraph) {
		t.Fatalf("Dijkstra on a nil graph = %v, want ErrNilGraph", err)
	}
	if _, err := dijkstra.Dijkstra(nil, "A"); !errors.Is(err, dijkstra.ErrNilGraph) {
		t.Fatalf("package level Dijkstra on a nil graph = %v, want ErrNilGraph", err)
	}
}

func TestPathErrors(t *testing.T) {
	result, err := sampleGraph(t).Dijkstra("A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	if _, err := result.Path("F"); !errors.Is(err, dijkstra.ErrNoPath) {
		t.Fatalf("Path(F) = %v, want ErrNoPath", err)
	}
	if _, err := result.Path("Z"); !errors.Is(err, dijkstra.ErrUnknownNode) {
		t.Fatalf("Path(Z) = %v, want ErrUnknownNode", err)
	}
	if _, err := result.Distance("Z"); !errors.Is(err, dijkstra.ErrUnknownNode) {
		t.Fatalf("Distance(Z) = %v, want ErrUnknownNode", err)
	}
}

func TestPackageLevelDijkstra(t *testing.T) {
	result, err := dijkstra.Dijkstra(sampleGraph(t), "A")
	if err != nil {
		t.Fatalf("Dijkstra(A): %v", err)
	}
	if distance, _ := result.Distance("E"); distance != 7 {
		t.Fatalf("Distance(E) = %v, want 7", distance)
	}
}

func TestShortestPath(t *testing.T) {
	path, distance, err := dijkstra.ShortestPath(sampleGraph(t), "A", "E")
	if err != nil {
		t.Fatalf("ShortestPath(A, E): %v", err)
	}
	if want := []string{"A", "B", "C", "D", "E"}; !reflect.DeepEqual(path, want) {
		t.Fatalf("ShortestPath(A, E) path = %v, want %v", path, want)
	}
	if distance != 7 {
		t.Fatalf("ShortestPath(A, E) distance = %v, want 7", distance)
	}

	if _, _, err := dijkstra.ShortestPath(sampleGraph(t), "A", "F"); !errors.Is(err, dijkstra.ErrNoPath) {
		t.Fatalf("ShortestPath(A, F) = %v, want ErrNoPath", err)
	}
}
