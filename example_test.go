package dijkstra_test

import (
	"fmt"

	dijkstra "github.com/SamyAlderson/dijkstra-go"
)

func Example() {
	graph := dijkstra.NewGraph()
	edges := []dijkstra.Edge{
		{From: "A", To: "B", Weight: 1},
		{From: "A", To: "C", Weight: 4},
		{From: "B", To: "C", Weight: 2},
		{From: "B", To: "D", Weight: 5},
		{From: "C", To: "D", Weight: 1},
		{From: "D", To: "E", Weight: 3},
	}
	for _, edge := range edges {
		if err := graph.AddEdge(edge.From, edge.To, edge.Weight); err != nil {
			panic(err)
		}
	}

	result, err := graph.Dijkstra("A")
	if err != nil {
		panic(err)
	}
	path, err := result.Path("E")
	if err != nil {
		panic(err)
	}

	fmt.Printf("distance=%g path=%v\n", result.Distances["E"], path)
	// Output: distance=7 path=[A B C D E]
}

func ExampleGraph_Edges() {
	graph := dijkstra.NewGraph()
	if err := graph.AddEdge("A", "B", 1.5); err != nil {
		panic(err)
	}
	fmt.Print(graph)
	// Output: A -> B (1.50)
}
