package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsDistancesAndPath(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"-start", "A", "-to", "E", "-edges", "A:B:1,A:C:4,B:C:2,B:D:5,C:D:1,D:E:3"}, &out)
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	want := strings.Join([]string{
		"A -> A: 0",
		"A -> B: 1",
		"A -> C: 3",
		"A -> D: 4",
		"A -> E: 7",
		"path A -> E: A -> B -> C -> D -> E (7)",
		"",
	}, "\n")
	if got := out.String(); got != want {
		t.Fatalf("output mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunMarksUnreachableNodes(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-start", "A", "-edges", "A:B:2,C:D:1"}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "A -> C: unreachable") {
		t.Fatalf("expected an unreachable line, got:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "A -> D: unreachable") {
		t.Fatalf("expected an unreachable line, got:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "A -> B: 2") {
		t.Fatalf("expected a reachable line, got:\n%s", out.String())
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "missing start", args: []string{"-edges", "A:B:1"}, want: "missing -start"},
		{name: "bad shape", args: []string{"-start", "A", "-edges", "A:B"}, want: "want from:to:weight"},
		{name: "bad weight", args: []string{"-start", "A", "-edges", "A:B:heavy"}, want: "invalid weight"},
		{name: "negative weight", args: []string{"-start", "A", "-edges", "A:B:-1"}, want: "negative edge weight"},
		{name: "unknown target", args: []string{"-start", "A", "-to", "Z", "-edges", "A:B:1"}, want: "unknown node"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(test.args, &out)
			if err == nil {
				t.Fatalf("expected an error")
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error %q does not contain %q", err, test.want)
			}
		})
	}
}

func TestParseEdge(t *testing.T) {
	from, to, weight, err := parseEdge(" A : B : 2.5 ")
	if err != nil {
		t.Fatalf("parseEdge: %v", err)
	}
	if from != "A" || to != "B" || weight != 2.5 {
		t.Fatalf("parseEdge = %q, %q, %v; want A, B, 2.5", from, to, weight)
	}
}
