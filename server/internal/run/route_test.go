package run

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestRoute(t *testing.T) {
	v := loadCatalog(t).Venues["meadow"]
	appear := map[string]int{}
	for seed := range uint64(1000) {
		nodes := BuildRoute(v, rand.New(rand.NewPCG(seed, 0)))
		eq(t, len(nodes), 10)
		eq(t, nodes[9].Foe.Enemy, "boss")
		var events, foes []string
		for i, n := range nodes {
			if n.Event == "" {
				foes = append(foes, n.Foe.Enemy)
				continue
			}
			if i > 0 && nodes[i-1].Event != "" {
				t.Fatalf("種 %d: 「?」が並んだ", seed)
			}
			if slices.Contains(events, n.Event) {
				t.Fatalf("種 %d: 同じ出来事が2つある", seed)
			}
			events = append(events, n.Event)
			appear[n.Event]++
		}
		eq(t, len(events), 3)
		eq(t, slices.Equal(foes, []string{"zako1", "zako2", "zako3", "zako4", "zako5", "zako6", "boss"}), true)
	}
	for _, e := range Events {
		if appear[e] < 700 || appear[e] > 800 {
			t.Errorf("%s が出た割合 %d/1000", e, appear[e])
		}
	}
}

func TestRouteCyclesEvents(t *testing.T) {
	v := loadCatalog(t).Venues["meadow"]
	v.Events = 6
	for seed := range uint64(100) {
		var events []string
		for _, n := range BuildRoute(v, rand.New(rand.NewPCG(seed, 0))) {
			if n.Event != "" {
				events = append(events, n.Event)
			}
		}
		eq(t, len(events), 6)
		first := slices.Sorted(slices.Values(events[:4]))
		eq(t, slices.Equal(first, slices.Sorted(slices.Values(Events))), true)
		eq(t, events[4] != events[5], true)
	}
}
