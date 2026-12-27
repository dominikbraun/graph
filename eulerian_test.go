package graph

import (
	"errors"
	"testing"
)

func TestEulerianWalks(t *testing.T) {
	tests := []struct {
		name          string
		directed      bool
		edges         [][2]int
		path, circuit bool
	}{
		{"no edges", false, nil, true, true},
		{"single edge", false, [][2]int{{2, 0}}, true, false},
		{"self loop", false, [][2]int{{0, 0}}, true, true},
		{"cycle with a tail", false, [][2]int{{0, 1}, {1, 2}, {2, 0}, {0, 3}}, true, false},
		{"two cycles", false, [][2]int{{0, 1}, {0, 2}, {1, 2}, {0, 3}, {3, 4}, {4, 0}}, true, true},
		{"four odd vertices", false, [][2]int{{0, 1}, {0, 2}, {0, 3}}, false, false},
		{"separate cycles", false, [][2]int{{0, 1}, {1, 2}, {2, 0}, {3, 3}}, false, false},
		{"directed open", true, [][2]int{{0, 1}, {1, 2}, {2, 1}, {1, 1}}, true, false},
		{"opposite arcs", true, [][2]int{{0, 1}, {1, 0}, {0, 0}}, true, true},
		{"two sources", true, [][2]int{{1, 0}, {2, 0}}, false, false},
		{"multiple endpoints", true, [][2]int{{0, 1}, {0, 2}, {3, 0}, {4, 0}}, false, false},
		{"unreachable cycle", true, [][2]int{{0, 1}, {2, 3}, {3, 2}}, false, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := New(IntHash)
			if test.directed {
				g = New(IntHash, Directed())
			}
			// Include an isolated vertex in every case.
			for i := 0; i <= 5; i++ {
				if err := g.AddVertex(i); err != nil {
					t.Fatal(err)
				}
			}
			for _, e := range test.edges {
				if err := g.AddEdge(e[0], e[1]); err != nil {
					t.Fatal(err)
				}
			}

			path, err := EulerianPath(g)
			if (err == nil) != test.path {
				t.Fatalf("unexpected path %v, error %v", path, err)
			}
			if test.path {
				checkEulerianWalk(t, path, test.edges, test.directed, test.circuit)
			}

			circuit, err := EulerianCircuit(g)
			if (err == nil) != test.circuit {
				t.Fatalf("unexpected circuit %v, error %v", circuit, err)
			}
			if test.circuit {
				checkEulerianWalk(t, circuit, test.edges, test.directed, true)
			}

			for _, e := range test.edges {
				if _, err := g.Edge(e[0], e[1]); err != nil {
					t.Errorf("input edge %v: %v", e, err)
				}
			}
		})
	}
}

func checkEulerianWalk(t *testing.T, walk []int, edges [][2]int, directed, closed bool) {
	t.Helper()
	if len(edges) == 0 && len(walk) == 0 {
		return
	}
	if len(walk) != len(edges)+1 || (walk[0] == walk[len(walk)-1]) != closed {
		t.Fatalf("unexpected walk %v for edges %v", walk, edges)
	}

	// Start and order are arbitrary. Each step must consume a distinct edge.
	remaining := make(map[[2]int]bool)
	for _, e := range edges {
		remaining[e] = true
	}
	for i := 1; i < len(walk); i++ {
		e := [2]int{walk[i-1], walk[i]}
		if !directed && !remaining[e] {
			e[0], e[1] = e[1], e[0]
		}
		if !remaining[e] {
			t.Fatalf("invalid step %v in walk %v", e, walk)
		}
		delete(remaining, e)
	}
}

type failedEdgesStore struct {
	Store[int, int]
	err error
}

func (s failedEdgesStore) ListEdges() ([]Edge[int], error) {
	return nil, s.err
}

func TestEulerianEdgeError(t *testing.T) {
	readErr := errors.New("read failed")
	g := NewWithStore[int, int](IntHash, failedEdgesStore{err: readErr})
	if _, err := EulerianPath(g); !errors.Is(err, readErr) {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := EulerianCircuit(g); !errors.Is(err, readErr) {
		t.Errorf("unexpected error: %v", err)
	}
}
