package graph

import (
	"errors"
	"fmt"
)

// SimpleCycles computes all simple cycles in the graph. A simple cycle is a
// cycle with no repeated vertices, so it visits each of its vertices exactly
// once before returning to the start. Each cycle is stored as a slice of the
// hashes of the vertices that form it, and the returned slice contains all of
// these cycles.
//
// For the graph below, which contains the two cycles 1-2-4 and 2-3-5,
// SimpleCycles returns [][]K{{1, 2, 4}, {2, 3, 5}}:
//
//	g := graph.New(graph.IntHash, graph.Directed())
//
//	// Add vertices and edges ...
//
//	cycles, _ := graph.SimpleCycles(g)
//
// Neither the order of the returned cycles nor the vertex a particular cycle
// starts with is deterministic.
//
// SimpleCycles implements Johnson's algorithm for finding all elementary
// circuits of a directed graph and can only run on directed graphs. It has a
// time complexity of O((|V|+|E|)(c+1)), where c is the number of cycles.
//
// See "Finding All the Elementary Circuits of a Directed Graph" by Donald B.
// Johnson (https://doi.org/10.1137/0204007) for the original description.
func SimpleCycles[K comparable, T any](g Graph[K, T]) ([][]K, error) {
	if !g.Traits().IsDirected {
		return nil, errors.New("cycles can only be detected in directed graphs")
	}

	adjacencyMap, err := g.AdjacencyMap()
	if err != nil {
		return nil, fmt.Errorf("could not get adjacency map: %w", err)
	}

	// Johnson's algorithm relies on a fixed order of the vertices. Every start
	// vertex only considers itself and the vertices that come after it, which
	// makes sure that each cycle is reported exactly once, starting from the
	// vertex that comes first in this order. The order itself may be arbitrary
	// as long as it stays consistent throughout the run.
	position := make(map[K]int, len(adjacencyMap))
	order := make([]K, 0, len(adjacencyMap))

	for hash := range adjacencyMap {
		position[hash] = len(order)
		order = append(order, hash)
	}

	cycles := make([][]K, 0)

	for i, start := range order {
		// Restrict the graph to the start vertex and all vertices that come
		// after it, dropping every edge that would lead to an earlier vertex.
		subgraph := make(map[K]map[K]struct{}, len(order)-i)

		for _, from := range order[i:] {
			neighbors := make(map[K]struct{})

			for to := range adjacencyMap[from] {
				if position[to] >= i {
					neighbors[to] = struct{}{}
				}
			}

			subgraph[from] = neighbors
		}

		blocked := make(map[K]bool)
		blockedOn := make(map[K]map[K]struct{})
		stack := make([]K, 0)

		var unblock func(vertex K)
		unblock = func(vertex K) {
			blocked[vertex] = false

			for other := range blockedOn[vertex] {
				delete(blockedOn[vertex], other)
				if blocked[other] {
					unblock(other)
				}
			}
		}

		var circuit func(vertex K) bool
		circuit = func(vertex K) bool {
			found := false

			stack = append(stack, vertex)
			blocked[vertex] = true

			for adjacency := range subgraph[vertex] {
				if adjacency == start {
					cycle := make([]K, len(stack))
					copy(cycle, stack)
					cycles = append(cycles, cycle)
					found = true
				} else if !blocked[adjacency] {
					if circuit(adjacency) {
						found = true
					}
				}
			}

			if found {
				unblock(vertex)
			} else {
				// The vertex didn't lead back to the start, so remember it as
				// blocked on each of its neighbors. It will only be unblocked
				// once one of them becomes part of a cycle.
				for adjacency := range subgraph[vertex] {
					if _, ok := blockedOn[adjacency]; !ok {
						blockedOn[adjacency] = make(map[K]struct{})
					}
					blockedOn[adjacency][vertex] = struct{}{}
				}
			}

			stack = stack[:len(stack)-1]

			return found
		}

		circuit(start)
	}

	return cycles, nil
}
