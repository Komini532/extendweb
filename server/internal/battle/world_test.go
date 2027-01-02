package battle_test

import (
	"os"
	"slices"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// script は決めた値を順に返す乱数。尽きたら panic する。
type script struct{ vals []int }

func (s *script) IntN(n int) int {
	if len(s.vals) == 0 {
		panic("想定より多く乱数を使った")
	}
	v := s.vals[0]
	s.vals = s.vals[1:]
	if v >= n {
		panic("乱数の範囲を超えた値")
	}
	return v
}

const noLuck = 9999

func loadCatalog(t *testing.T) *content.Catalog {
	t.Helper()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// world は、本物の定義で1戦を進める道具。側0が自分、側1が相手。
// 両者とも攻撃力 100、HP 10000。スキルは全種類を、ICT を 0 にして持つ。wait は何も起こさない。
type world struct {
	t   *testing.T
	c   *content.Catalog
	cfg *battle.Config
	s   battle.State
}

func newWorld(t *testing.T) *world {
	c := loadCatalog(t)
	skills := []battle.Skill{{ID: "wait", HitBP: 10000}}
	for _, sk := range c.Skills {
		b := sk.Skill
		b.ICT = 0
		skills = append(skills, b)
	}
	sp := battle.Spec{Attack: 100, MaxHP: 10000, HP: 10000, Skills: skills}
	return &world{t: t, c: c, cfg: &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{sp, sp}}}
}

func (w *world) gear(side int, ids ...string) *world {
	for _, id := range ids {
		e, ok := w.c.Equipment[id]
		if !ok {
			w.t.Fatalf("装備 %q がない", id)
		}
		w.cfg.Sides[side].Gear = append(w.cfg.Sides[side].Gear, e.Effects...)
	}
	return w
}

// start は、側 lead が先手の戦闘を始める。rolls は開始時の効果の抽選。
func (w *world) start(lead int, rolls ...int) *world {
	w.t.Helper()
	r := &script{append([]int{lead}, rolls...)}
	w.s, _ = battle.Start(w.cfg, r)
	if len(r.vals) != 0 {
		w.t.Errorf("使わなかった乱数: %v", r.vals)
	}
	return w
}

func (w *world) play(a0, a1 string, rolls ...int) []battle.Event {
	w.t.Helper()
	r := &script{rolls}
	next, ev, err := battle.Resolve(w.cfg, w.s, [2]string{a0, a1}, r)
	if err != nil {
		w.t.Fatal(err)
	}
	if len(r.vals) != 0 {
		w.t.Errorf("使わなかった乱数: %v", r.vals)
	}
	w.s = next
	return ev
}

// skip は、両者が何もせずに n ターン進める。
func (w *world) skip(n int) *world {
	w.t.Helper()
	for range n {
		w.play("wait", "wait")
	}
	return w
}

func only(ev []battle.Event, typ string) []battle.Event {
	return slices.DeleteFunc(slices.Clone(ev), func(e battle.Event) bool { return e.Type != typ })
}

// dealt は、side が当てた攻撃のダメージを順に返す。
func dealt(ev []battle.Event, side int) (d []int64) {
	for _, e := range only(ev, battle.EvHit) {
		if e.Side == side {
			d = append(d, e.Damage)
		}
	}
	return
}

func eqDealt(t *testing.T, ev []battle.Event, side int, want ...int64) {
	t.Helper()
	if got := dealt(ev, side); !slices.Equal(got, want) {
		t.Errorf("側 %d のダメージ %v, want %v", side, got, want)
	}
}

// has は、種類と枠が合うバフの個数の合計。
func (w *world) has(side int, k battle.Kind, slot battle.Slot) int {
	n := 0
	for _, b := range w.s.Sides[side].Buffs {
		if b.Kind == k && b.Slot == slot {
			n += b.Count
		}
	}
	return n
}

// aura は、側 side にオーラを Lv lv で付ける。start の前に呼ぶ。
func (w *world) aura(side int, id string, lv int) *world {
	a, ok := w.c.Auras[id]
	if !ok {
		w.t.Fatalf("オーラ %q がない", id)
	}
	w.cfg.Sides[side].Blessings = append(w.cfg.Sides[side].Blessings, a.Levels[lv-1].Effects...)
	return w
}
