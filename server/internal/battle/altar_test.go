package battle_test

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
)

func TestAltar(t *testing.T) {
	// Lv.10 相当で、攻撃の祝福を積んだ状態
	w := newWorld(t).gear(0, "watch", "wallet").
		aura(0, "dayflower", 3).aura(0, "sunflower", 3).aura(0, "clover", 3).
		aura(0, "woodsorrel", 1).aura(0, "pampas", 1).aura(0, "fleabane", 3)
	sp := w.cfg.Sides[0]
	sp.Attack, sp.MaxHP = 118, 11800
	for i := range sp.Skills {
		sp.Skills[i].ICT = 4 // 祭壇では CT も ICT も見ない
	}
	cases := []struct {
		name, skill string
		hp          int64
		roll        int
		want        battle.Shot
	}{
		{"オーバードライブ", "overdrive", 11800, noLuck, battle.Shot{Skill: "overdrive", Damage: 4248}},
		{"HPが25%", "overdrive", 2950, noLuck, battle.Shot{Skill: "overdrive", Damage: 5310}},
		{"HPが25%で運も当たる", "overdrive", 2950, 499, battle.Shot{Skill: "overdrive", Damage: 10620, Lucky: true}},
		{"槌の滝は必ず当たり、運が上がる", "hammer_fall", 11800, 2499, battle.Shot{Skill: "hammer_fall", Damage: 5947, Lucky: true}},
		{"カウンターの条件は満たさない", "counter", 11800, noLuck, battle.Shot{Skill: "counter", Damage: 1062}},
		{"ガードブレイクの条件は満たさない", "guard_break", 11800, noLuck, battle.Shot{Skill: "guard_break", Damage: 1699}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sp := sp
			sp.HP = c.hp
			r := &script{[]int{c.roll}}
			got, err := battle.Altar(w.cfg.Rules, sp, c.skill, r)
			if err != nil {
				t.Fatal(err)
			}
			eq(t, got, c.want)
			eq(t, len(r.vals), 0)
		})
	}
	for _, id := range []string{"charge", "zzz", ""} {
		_, err := battle.Altar(w.cfg.Rules, sp, id, &script{})
		if !errors.Is(err, battle.ErrAction) {
			t.Errorf("%q: %v", id, err)
		}
	}
}

func TestEstimateMatchesResolve(t *testing.T) {
	compared := 0
	for seed := range uint64(100) {
		w := newWorld(t).gear(0, "watch", "map").gear(1, "blanket", "pot").
			aura(0, "woodsorrel", 3).aura(0, "fleabane", 3).aura(0, "pampas", 3).aura(1, "dandelion", 3)
		rng := rand.New(rand.NewPCG(seed, 1))
		w.cfg.Sides[0].HP = int64(1000 + rng.IntN(9000))
		w.s, _ = battle.Start(w.cfg, rng)
		for !w.s.Over && w.s.Turn < 20 {
			var a [2]string
			for side := range a {
				if w.s.Awaiting[side] {
					u := battle.Usable(w.cfg, &w.s, side)
					a[side] = u[rng.IntN(len(u))]
				}
			}
			first := battle.Lead(&w.s) == 0 && a[0] != "counter" || !w.s.Awaiting[1]
			before := w.s
			var est int64
			if a[0] != "" && first {
				est = battle.Estimate(w.cfg, &w.s, 0, a[0])
			}
			next, ev, err := battle.Resolve(w.cfg, w.s, a, rng)
			if err != nil {
				t.Fatal(err)
			}
			eq(t, reflect.DeepEqual(before, w.s), true)
			w.s = next
			if a[0] == "" || !first {
				continue
			}
			if hits := only(ev, battle.EvHit); len(hits) > 0 && hits[0].Side == 0 && !hits[0].Lucky {
				eq(t, est, hits[0].Damage)
				compared++
			}
		}
	}
	if compared < 100 {
		t.Errorf("比べた回数が少ない: %d", compared)
	}
}

func TestEstimateOfSupport(t *testing.T) {
	w := newWorld(t).start(0)
	eq(t, battle.Estimate(w.cfg, &w.s, 0, "charge"), 0)
	eq(t, battle.Estimate(w.cfg, &w.s, 0, "hammer_fall"), 140) // 必ず当たり、運は外れとして見積もる
}
