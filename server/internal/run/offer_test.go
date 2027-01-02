package run

import (
	"math/rand/v2"
	"testing"
)

func TestOfferRates(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(1, 0))
	n := map[string]int{}
	for range 100000 {
		got := Offer(c, c.Venues["meadow"], "normal", nil, rng)
		if len(got) != 3 || got[0] == got[1] || got[1] == got[2] || got[0] == got[2] {
			t.Fatalf("3択が正しくない: %v", got)
		}
		n[c.Auras[got[0]].Rarity]++
	}
	for r, want := range map[string]int{"common": 74000, "rare": 20000, "epic": 5000, "mythic": 1000} {
		if d := n[r] - want; d < -1000 || d > 1000 {
			t.Errorf("%s: %d, want 約 %d", r, n[r], want)
		}
	}
	if n["mythic"] < 800 || n["mythic"] > 1200 {
		t.Errorf("mythic: %d", n["mythic"])
	}
}

func TestOfferSkipsMaxed(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(2, 0))
	owned := map[string]int{"clover": 3, "daybreak": 3, "sunflower": 2}
	n := map[string]int{}
	for range 99000 {
		got := Offer(c, c.Venues["meadow"], "normal", owned, rng)
		n[c.Auras[got[0]].Rarity]++
		for _, id := range got {
			if owned[id] == 3 {
				t.Fatalf("Lv3 の %s が出た", id)
			}
		}
	}
	eq(t, n["mythic"], 0)
	for r, want := range map[string]int{"common": 74000, "rare": 20000, "epic": 5000} {
		if d := n[r] - want; d < -1000 || d > 1000 {
			t.Errorf("%s: %d, want 約 %d", r, n[r], want)
		}
	}
}

func TestOfferNeverRunsShort(t *testing.T) {
	c := loadCatalog(t)
	v := c.Venues["meadow"]
	v.Auras = []string{"sunflower", "dandelion", "fleabane", "dayflower", "poppy", "thistle", "butterfly", "clover"}
	rng := rand.New(rand.NewPCG(3, 0))
	for range 300 {
		owned := map[string]int{}
		for range 15 {
			got := Offer(c, v, "normal", owned, rng)
			if len(got) != 3 {
				t.Fatalf("選択肢が足りない: %v (持ち物 %v)", got, owned)
			}
			best := got[0]
			for _, id := range got {
				if owned[id] > owned[best] {
					best = id
				}
			}
			owned[best]++
		}
	}
}
