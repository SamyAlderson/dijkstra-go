package dijkstra

import (
	"container/heap"
	"fmt"
	"math"
)

// Result holds the outcome of one Dijkstra run from a single start node.
type Result struct {
	// Start is the node the run started from.
	Start string
	// Distances maps every node to its shortest distance from Start. Nodes
	// that cannot be reached keep a distance of math.Inf(1).
	Distances map[string]float64
	// Predecessors maps every reachable node except Start to the node that
	// precedes it on a shortest path.
	Predecessors map[string]string
}

// Distance returns the shortest distance from the start node to target.
func (r *Result) Distance(target string) (float64, error) {
	distance, ok := r.Distances[target]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrUnknownNode, target)
	}
	return distance, nil
}

// Reachable reports whether target can be reached from the start node.
func (r *Result) Reachable(target string) bool {
	distance, ok := r.Distances[target]
	return ok && !math.IsInf(distance, 1)
}

// Path returns the nodes on a shortest path from the start node to target,
// start and target included. It returns ErrUnknownNode for a node outside the
// graph and ErrNoPath when target cannot be reached.
func (r *Result) Path(target string) ([]string, error) {
	if _, ok := r.Distances[target]; !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownNode, target)
	}
	if !r.Reachable(target) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrNoPath, r.Start, target)
	}

	path := []string{target}
	for current := target; current != r.Start; {
		previous, ok := r.Predecessors[current]
		if !ok {
			return nil, fmt.Errorf("%w: %s -> %s", ErrNoPath, r.Start, target)
		}
		path = append(path, previous)
		current = previous
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path, nil
}

type nodeDistance struct {
	node     string
	distance float64
}

// priorityQueue implements heap.Interface. Ties are broken on the node name so
// that a graph always yields the same paths.
type priorityQueue []nodeDistance

func (q priorityQueue) Len() int { return len(q) }

func (q priorityQueue) Less(i, j int) bool {
	if q[i].distance != q[j].distance {
		return q[i].distance < q[j].distance
	}
	return q[i].node < q[j].node
}

func (q priorityQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }

func (q *priorityQueue) Push(x any) { *q = append(*q, x.(nodeDistance)) }

func (q *priorityQueue) Pop() any {
	old := *q
	last := len(old) - 1
	item := old[last]
	*q = old[:last]
	return item
}

// Dijkstra computes the shortest distances from start to every other node.
//
// It returns ErrNilGraph for a nil graph and ErrUnknownNode when start is not
// part of the graph. Unreachable nodes keep a distance of math.Inf(1) and have
// no predecessor.
func (g *Graph) Dijkstra(start string) (*Result, error) {
	if g == nil {
		return nil, ErrNilGraph
	}
	if _, ok := g.adj[start]; !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownNode, start)
	}

	result := &Result{
		Start:        start,
		Distances:    make(map[string]float64, len(g.adj)),
		Predecessors: make(map[string]string, len(g.adj)),
	}
	for node := range g.adj {
		result.Distances[node] = math.Inf(1)
	}
	result.Distances[start] = 0

	queue := &priorityQueue{{node: start, distance: 0}}
	heap.Init(queue)
	settled := make(map[string]bool, len(g.adj))

	for queue.Len() > 0 {
		current := heap.Pop(queue).(nodeDistance)
		if settled[current.node] {
			continue
		}
		if current.distance > result.Distances[current.node] {
			// Stale entry: a shorter distance was found after it was queued.
			continue
		}
		settled[current.node] = true

		for next, weight := range g.adj[current.node] {
			candidate := current.distance + weight
			if candidate < result.Distances[next] {
				result.Distances[next] = candidate
				result.Predecessors[next] = current.node
				heap.Push(queue, nodeDistance{node: next, distance: candidate})
			}
		}
	}

	return result, nil
}

// Dijkstra computes the shortest distances from start on g. It is a
// convenience wrapper around (*Graph).Dijkstra.
func Dijkstra(g *Graph, start string) (*Result, error) {
	return g.Dijkstra(start)
}

// ShortestPath returns the shortest path from -> to and its total weight.
func ShortestPath(g *Graph, from, to string) ([]string, float64, error) {
	result, err := g.Dijkstra(from)
	if err != nil {
		return nil, 0, err
	}
	path, err := result.Path(to)
	if err != nil {
		return nil, 0, err
	}
	distance, err := result.Distance(to)
	if err != nil {
		return nil, 0, err
	}
	return path, distance, nil
}
