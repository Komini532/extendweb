package run

import (
	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

// 「?」のマスで起きる出来事。
const (
	EventRest   = "rest"
	EventDeal   = "deal"
	EventStrong = "strong"
	EventStory  = "story"
)

// Events は出来事の全種類。
var Events = []string{EventRest, EventDeal, EventStrong, EventStory}

// Node は1マス。Event が空なら、Foe と戦う。
type Node struct {
	Event string
	Foe   content.Encounter
}

// BuildRoute は一本道を作る。最後の敵は末尾に固定し、「?」は並べない。
// 出来事は、4種が一巡するまで同じものを出さない。
func BuildRoute(v content.Venue, rng battle.Rand) []Node {
	gaps := make([]int, len(v.Route)+1) // i 番目の隙間は、i 番目の敵の手前
	for i := range gaps {
		gaps[i] = i
	}
	shuffle(gaps, rng)
	before := make([]bool, len(gaps))
	for _, g := range gaps[:v.Events] {
		before[g] = true
	}
	kinds := append([]string(nil), Events...)
	shuffle(kinds, rng)

	var nodes []Node
	n := 0
	for i := range gaps {
		if before[i] {
			nodes = append(nodes, Node{Event: kinds[n%len(kinds)]})
			n++
		}
		foe := v.Last
		if i < len(v.Route) {
			foe = v.Route[i]
		}
		nodes = append(nodes, Node{Foe: foe})
	}
	return nodes
}

func shuffle[T any](s []T, rng battle.Rand) {
	for i := len(s) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}
