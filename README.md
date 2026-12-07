# Dijkstra's Algorithm in Go
Find the shortest path in a weighted graph with ease

## What it does

Dijkstra's algorithm is a well-known solution for finding the shortest path in a weighted graph. This Go implementation provides a simple and efficient way to compute the shortest distances and paths between nodes in a graph.

## Install

To install dijkstra-go, run:
```bash
go get github.com/samyaldrson/dijkstra-go
```
## Usage

To use dijkstra-go, import the package and run the algorithm on your graph:
```go
import (
	"github.com/samyaldrson/dijkstra-go"
)

func main() {
	graph := dijkstra.Graph{
		// define your graph here
	}
	distances, paths := dijkstra.Dijkstra(graph)
	fmt.Println(distances)
	fmt.Println(paths)
}
```
## Build from Source

To build from source, run:
```bash
go build -o dijkstra-go main.go
```
## Running Tests

To run the test suite, run:
```bash
go test -v
```
## Project Structure

* `dijkstra.go`: Dijkstra's algorithm implementation
* `graph.go`: Graph data structure
* `test_dijkstra.go`: Test suite for dijkstra's algorithm
* `test_graph.go`: Test suite for graph data structure
* `main.go`: Example usage

## License

MIT — see [LICENSE](LICENSE).
