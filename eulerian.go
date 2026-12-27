package graph

import (
	"errors"
	"fmt"
)

// EulerianPath returns the vertex hashes of a walk that uses each edge of g
// exactly once. The walk may be closed. It respects the direction of directed
// edges and ignores isolated vertices. A graph with no edges yields an empty
// walk. If no such walk exists, EulerianPath returns an error.
//
// The choice of walk is arbitrary. The graph is not modified. After reading
// the edges, the algorithm takes linear time and space in the number of edges.
func EulerianPath[K comparable, T any](g Graph[K, T]) ([]K, error) {
	edges, err := g.Edges()
	if err != nil {
		return nil, fmt.Errorf("failed to get edges: %w", err)
	}
	if len(edges) == 0 {
		return []K{}, nil
	}

	// Keep indices into the edge snapshot. Both ends of an undirected
	// edge refer to the same index, even for a loop.
	directed := g.Traits().IsDirected
	out := make(map[K][]int)
	degree := make(map[K]int)
	for i, e := range edges {
		out[e.Source] = append(out[e.Source], i)
		degree[e.Source]++
		if directed {
			degree[e.Target]--
		} else {
			out[e.Target] = append(out[e.Target], i)
			degree[e.Target]++
		}
	}

	start, err := eulerianStart(degree, directed, edges[0].Source)
	if err != nil {
		return nil, err
	}

	// Hierholzer's algorithm. Backtracking visits the final walk in reverse
	// order, so fill the result from the end without a separate reversal.
	used := make([]bool, len(edges))
	stack := []K{start}
	walk := make([]K, len(edges)+1)
	next := len(walk)
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		indices := out[v]
		if len(indices) == 0 {
			next--
			walk[next] = v
			stack = stack[:len(stack)-1]
			continue
		}
		i := indices[len(indices)-1]
		out[v] = indices[:len(indices)-1]
		if used[i] {
			continue
		}
		used[i] = true
		e := edges[i]
		if e.Source == v {
			stack = append(stack, e.Target)
		} else {
			stack = append(stack, e.Source)
		}
	}

	// Valid degrees alone cannot rule out disconnected cycles.
	if next != 0 {
		return nil, errors.New("edges are not in a single connected component")
	}
	return walk, nil
}

// For directed graphs degree holds out-degree minus in-degree. An open
// walk must start at the vertex with balance +1. In an undirected graph
// either odd-degree vertex can start the walk.
func eulerianStart[K comparable](degree map[K]int, directed bool, start K) (K, error) {
	endpoints := 0
	for v, d := range degree {
		if !directed {
			d %= 2
		}
		if d == 0 {
			continue
		}
		endpoints++
		if endpoints > 2 || d < -1 || d > 1 {
			return start, errors.New("vertex degrees do not admit an Eulerian path")
		}
		if d == 1 {
			start = v
		}
	}
	return start, nil
}

// EulerianCircuit returns an Eulerian path whose first and last vertex hashes
// are equal, or an error if there is no such circuit. Like EulerianPath, it
// returns an empty walk if g has no edges.
func EulerianCircuit[K comparable, T any](g Graph[K, T]) ([]K, error) {
	walk, err := EulerianPath(g)
	if err != nil {
		return nil, err
	}
	if len(walk) > 0 && walk[0] != walk[len(walk)-1] {
		return nil, errors.New("Eulerian path is not closed")
	}
	return walk, nil
}
