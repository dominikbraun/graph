package graph

import "testing"

func TestDirectedSimpleCycles(t *testing.T) {
	tests := map[string]struct {
		vertices       []int
		edges          []Edge[int]
		expectedCycles [][]int
	}{
		"graph with two cycles as on img/simple.svg": {
			vertices: []int{1, 2, 3, 4, 5},
			edges: []Edge[int]{
				{Source: 1, Target: 2},
				{Source: 2, Target: 4},
				{Source: 4, Target: 1},
				{Source: 2, Target: 3},
				{Source: 3, Target: 5},
				{Source: 5, Target: 2},
			},
			expectedCycles: [][]int{{1, 2, 4}, {2, 3, 5}},
		},
		"graph with overlapping cycles": {
			vertices: []int{1, 2, 3, 4},
			edges: []Edge[int]{
				{Source: 1, Target: 2},
				{Source: 2, Target: 3},
				{Source: 3, Target: 4},
				{Source: 4, Target: 1},
				{Source: 3, Target: 1},
			},
			expectedCycles: [][]int{{1, 2, 3}, {1, 2, 3, 4}},
		},
		"graph with a self-loop and mutual edges": {
			vertices: []int{1, 2, 3},
			edges: []Edge[int]{
				{Source: 1, Target: 1},
				{Source: 1, Target: 2},
				{Source: 2, Target: 1},
				{Source: 2, Target: 3},
				{Source: 3, Target: 2},
			},
			expectedCycles: [][]int{{1}, {1, 2}, {2, 3}},
		},
		"acyclic graph has no cycles": {
			vertices: []int{1, 2, 3, 4},
			edges: []Edge[int]{
				{Source: 1, Target: 2},
				{Source: 1, Target: 3},
				{Source: 2, Target: 4},
				{Source: 3, Target: 4},
			},
			expectedCycles: [][]int{},
		},
	}

	for name, test := range tests {
		graph := New(IntHash, Directed())

		for _, vertex := range test.vertices {
			_ = graph.AddVertex(vertex)
		}

		for _, edge := range test.edges {
			if err := graph.AddEdge(edge.Source, edge.Target); err != nil {
				t.Fatalf("%s: failed to add edge: %s", name, err.Error())
			}
		}

		cycles, err := SimpleCycles(graph)
		if err != nil {
			t.Fatalf("%s: unexpected error: %s", name, err.Error())
		}

		if len(cycles) != len(test.expectedCycles) {
			t.Errorf("%s: number of cycles doesn't match: expected %v, got %v", name, test.expectedCycles, cycles)
		}

		matchedCycles := 0

		for _, cycle := range cycles {
			for _, expectedCycle := range test.expectedCycles {
				if slicesAreEqual(cycle, expectedCycle) {
					matchedCycles++
				}
			}
		}

		if matchedCycles != len(test.expectedCycles) {
			t.Errorf("%s: expected cycles don't match: expected %v, got %v", name, test.expectedCycles, cycles)
		}
	}
}

func TestUndirectedSimpleCycles(t *testing.T) {
	graph := New(IntHash)

	cycles, err := SimpleCycles(graph)

	if err == nil {
		t.Errorf("expected an error for an undirected graph, but got none")
	}

	if cycles != nil {
		t.Errorf("expected no cycles, but got %v", cycles)
	}
}
