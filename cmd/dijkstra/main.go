// Command dijkstra prints shortest distances and paths for a small directed
// graph given on the command line.
//
// Usage:
//
//	dijkstra -start A -edges "A:B:4,B:C:1,A:C:10" [-to C]
//
// Each edge is written as "from:to:weight"; edges are separated by commas.
package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	dijkstra "github.com/SamyAlderson/dijkstra-go"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "dijkstra: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("dijkstra", flag.ContinueOnError)
	flags.SetOutput(out)
	start := flags.String("start", "", "node to start from (required)")
	edges := flags.String("edges", "", `comma separated edges, each "from:to:weight"`)
	target := flags.String("to", "", "optional node to print a path to")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *start == "" {
		return fmt.Errorf("missing -start")
	}

	graph := dijkstra.NewGraph()
	for _, raw := range strings.Split(*edges, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		from, to, weight, err := parseEdge(raw)
		if err != nil {
			return err
		}
		if err := graph.AddEdge(from, to, weight); err != nil {
			return err
		}
	}
	if err := graph.AddNode(*start); err != nil {
		return err
	}

	result, err := graph.Dijkstra(*start)
	if err != nil {
		return err
	}
	for _, node := range graph.Nodes() {
		distance := result.Distances[node]
		if math.IsInf(distance, 1) {
			fmt.Fprintf(out, "%s -> %s: unreachable\n", *start, node)
			continue
		}
		fmt.Fprintf(out, "%s -> %s: %g\n", *start, node, distance)
	}

	if *target == "" {
		return nil
	}
	path, err := result.Path(*target)
	if err != nil {
		return err
	}
	distance := result.Distances[*target]
	fmt.Fprintf(out, "path %s -> %s: %s (%g)\n", *start, *target, strings.Join(path, " -> "), distance)
	return nil
}

func parseEdge(raw string) (from, to string, weight float64, err error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return "", "", 0, fmt.Errorf("invalid edge %q: want from:to:weight", raw)
	}
	from = strings.TrimSpace(parts[0])
	to = strings.TrimSpace(parts[1])
	weight, err = strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if err != nil {
		return "", "", 0, fmt.Errorf("invalid weight in %q: %w", raw, err)
	}
	return from, to, weight, nil
}
