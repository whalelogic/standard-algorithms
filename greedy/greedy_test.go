package greedy

import "testing"

func TestGreedyAlgorithms(t *testing.T) {
	activities, err := ActivitySelection([]Activity{{1, 4}, {3, 5}, {0, 6}, {5, 7}, {8, 9}})
	if err != nil || len(activities) != 3 {
		t.Fatalf("ActivitySelection() = %v, %v", activities, err)
	}
	codes, err := HuffmanCoding(map[rune]int{'a': 5, 'b': 9, 'c': 12, 'd': 13, 'e': 16, 'f': 45})
	if err != nil || len(codes) != 6 || len(codes['f']) >= len(codes['a']) {
		t.Fatalf("HuffmanCoding() = %v, %v", codes, err)
	}
	edges := []Edge{{0, 1, 10}, {0, 2, 6}, {0, 3, 5}, {1, 3, 15}, {2, 3, 4}}
	_, kruskalCost, err := Kruskal(4, edges)
	if err != nil || kruskalCost != 19 {
		t.Fatalf("Kruskal() weight = %d, %v", kruskalCost, err)
	}
	_, primCost, err := Prim(4, edges)
	if err != nil || primCost != kruskalCost {
		t.Fatalf("Prim() weight = %d, %v; want %d", primCost, err, kruskalCost)
	}
	jobs, profit, err := JobScheduling([]Job{{"a", 2, 100}, {"b", 1, 19}, {"c", 2, 27}, {"d", 1, 25}, {"e", 3, 15}})
	if err != nil || profit != 142 || len(jobs) != 3 {
		t.Fatalf("JobScheduling() = %v, %d, %v", jobs, profit, err)
	}
	value, err := FractionalKnapsack([]Item{{10, 60}, {20, 100}, {30, 120}}, 50)
	if err != nil || value != 240 {
		t.Fatalf("FractionalKnapsack() = %f, %v", value, err)
	}
}
