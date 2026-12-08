# dijkstra-go

Shortest paths in a weighted directed graph, written in Go with the standard library only.

[![CI](https://github.com/SamyAlderson/dijkstra-go/actions/workflows/ci.yml/badge.svg)](https://github.com/SamyAlderson/dijkstra-go/actions/workflows/ci.yml)

## What it does

- Directed graph with non-negative `float64` weights.
- Dijkstra's algorithm on top of `container/heap`, with a deterministic tie-break on node names so repeated runs return the same path.
- Sentinel errors so callers can branch with `errors.Is` instead of string matching.
- A small command line tool for one-off queries.

Negative and non-finite weights are rejected at insertion time: Dijkstra's correctness depends on that precondition.

## Install

```
go get github.com/SamyAlderson/dijkstra-go
```

Requires Go 1.22 or newer.

## Library usage

```go
package main

import (
	"fmt"

	dijkstra "github.com/SamyAlderson/dijkstra-go"
)

func main() {
	g := dijkstra.NewGraph()
	for _, edge := range []dijkstra.Edge{
		{From: "A", To: "B", Weight: 1},
		{From: "A", To: "C", Weight: 4},
		{From: "B", To: "C", Weight: 2},
		{From: "B", To: "D", Weight: 5},
		{From: "C", To: "D", Weight: 1},
		{From: "D", To: "E", Weight: 3},
	} {
		if err := g.AddEdge(edge.From, edge.To, edge.Weight); err != nil {
			panic(err)
		}
	}

	path, distance, err := dijkstra.ShortestPath(g, "A", "E")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v -> %g\n", path, distance)
}
```

```
[A B C D E] -> 7
```

The zero value of `Graph` is usable, so `var g dijkstra.Graph` followed by `g.AddEdge(...)` works without calling `NewGraph`.

### Distances from a single source

`(*Graph).Dijkstra` returns a `Result` holding the distances and predecessors from one start node:

```go
result, err := g.Dijkstra("A")
if err != nil {
	return err
}
for _, node := range g.Nodes() {
	distance, err := result.Distance(node)
	if err != nil {
		return err
	}
	fmt.Printf("%s: %g\n", node, distance)
}
```

`Result.Distance` returns `math.Inf(1)` for nodes that exist but cannot be reached, and `ErrUnknownNode` for nodes outside the graph. `Result.Reachable` answers the same question without an error, and `Result.Path` rebuilds the route from the start node, returning `ErrNoPath` when there is none.

## API

| Symbol | Purpose |
| --- | --- |
| `NewGraph() *Graph` | Empty graph. |
| `(*Graph).AddNode(id string) error` | Declare an isolated node. Idempotent. |
| `(*Graph).AddEdge(from, to string, weight float64) error` | Insert an edge, creating endpoints if needed. |
| `(*Graph).HasNode(id string) bool` | Membership test. |
| `(*Graph).Weight(from, to string) (float64, bool)` | Edge weight. |
| `(*Graph).Nodes() []string` | Sorted node list. |
| `(*Graph).Edges() []Edge` | Sorted edge list. |
| `(*Graph).Dijkstra(start string) (*Result, error)` | Single-source shortest paths. |
| `Dijkstra(g *Graph, start string) (*Result, error)` | Package-level convenience wrapper. |
| `ShortestPath(g *Graph, from, to string) ([]string, float64, error)` | One path, its total weight, or an error. |
| `(*Result).Distance(node string)` / `Reachable(node string)` / `Path(node string)` | Query a `Result`. |

## Errors

| Error | Raised when |
| --- | --- |
| `ErrEmptyNode` | A node id is empty. |
| `ErrInvalidWeight` | The weight is `NaN` or infinite. |
| `ErrNegativeWeight` | The weight is negative. |
| `ErrSelfLoop` | An edge points a node at itself. |
| `ErrDuplicateEdge` | The same edge is inserted twice. |
| `ErrUnknownNode` | The requested node does not exist. |
| `ErrNoPath` | The target exists but is unreachable. |
| `ErrNilGraph` | A nil `*Graph` is passed to an algorithm. |

A rejected edge inserts nothing: validation runs before either endpoint is created, so a failed `AddEdge` leaves the graph untouched.

## Command line

```
go run ./cmd/dijkstra -start A -to E -edges "A:B:1,A:C:4,B:C:2,B:D:5,C:D:1,D:E:3"
```

```
A -> A: 0
A -> B: 1
A -> C: 3
A -> D: 4
A -> E: 7
path A -> E: A -> B -> C -> D -> E (7)
```

`-edges` takes `from:to:weight` triples separated by commas. `-to` is optional; without it every distance is printed and no path is reconstructed. Unreachable nodes are reported as `unreachable` rather than omitted.

## Development

```
make test        # go test ./...
make cover       # coverage summary
make fmt-check   # fails if any file is not gofmt-formatted
make vet
make build       # bin/dijkstra
```

`make fmt-check` never rewrites files, so local results match CI.

## Layout

```
.
├── graph.go            # Graph, Edge, validation
├── dijkstra.go         # Result, Dijkstra, ShortestPath
├── example_test.go     # runnable examples
├── graph_test.go
├── dijkstra_test.go
├── cmd/dijkstra/       # command line tool
└── .github/workflows/  # CI
```

## License

MIT. See [LICENSE](LICENSE).
