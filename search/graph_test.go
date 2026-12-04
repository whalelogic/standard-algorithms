package search

import (
	"reflect"
	"testing"
)

func TestGraphSearchAndShortestPaths(t *testing.T) {
	graph := WeightedGraph{
		0: {{To: 1, Weight: 4}, {To: 2, Weight: 1}},
		1: {{To: 3, Weight: 1}},
		2: {{To: 1, Weight: 2}, {To: 3, Weight: 5}},
	}
	distances, err := Dijkstra(graph, 0)
	if err != nil || distances[3] != 4 {
		t.Fatalf("Dijkstra() = %v, %v", distances, err)
	}
	path, cost, found := AStar(graph, 0, 3, func(int) int { return 0 })
	if !found || cost != 4 || !reflect.DeepEqual(path, []int{0, 2, 1, 3}) {
		t.Fatalf("AStar() = %v, %d, %t", path, cost, found)
	}
	unweighted := map[int][]int{0: {1, 2}, 1: {3}, 2: {3}}
	if got := BreadthFirstSearch(unweighted, 0); !reflect.DeepEqual(got, []int{0, 1, 2, 3}) {
		t.Fatalf("BFS() = %v", got)
	}
	negativeEdges := WeightedGraph{0: {{To: 1, Weight: 4}}, 1: {{To: 2, Weight: -2}}}
	bellmanFord, err := BellmanFord(negativeEdges, 0)
	if err != nil || bellmanFord[2] != 2 {
		t.Fatalf("BellmanFord() = %v, %v", bellmanFord, err)
	}
	negativeEdges[2] = []WeightedEdge{{To: 1, Weight: 1}}
	if _, err := BellmanFord(negativeEdges, 0); err != ErrNegativeCycle {
		t.Fatalf("BellmanFord() error = %v, want ErrNegativeCycle", err)
	}
}
