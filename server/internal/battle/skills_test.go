package battle_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

func TestSkills(t *testing.T) {
	test := func(name string, f func(t *testing.T, w *world)) {
		t.Run(name, func(t *testing.T) { f(t, newWorld(t).start(0)) })
	}
	test("ライジング", func(t *testing.T, w *world) {
		ev := w.play("rising", "wait", noLuck, 3000)
		eqDealt(t, ev, 0, 50)
		eq(t, w.has(0, battle.AtkUp, battle.Might), 1)
		eq(t, w.s.Turn, 2)
		eqDealt(t, w.play("attack", "wait", noLuck), 0, 150)
		eq(t, w.has(0, battle.AtkUp, battle.Might), 0)
	})
	test("ライジングの再行動", func(t *testing.T, w *world) {
		w.play("rising", "wait", noLuck, 2999)
		eq(t, w.s.Step, 2)
		eqDealt(t, w.play("attack", "", noLuck), 0, 150)
	})
	test("再行動のシールドは相手の攻撃に間に合う", func(t *testing.T, w *world) {
		w.play("rising", "attack", noLuck, 2999)
		eqDealt(t, w.play("shield", "", noLuck), 1, 28)
	})
	test("再行動のカウンターは相手より先に起きる", func(t *testing.T, w *world) {
		w.play("rising", "attack", noLuck, 2999)
		ev := w.play("counter", "", noLuck, noLuck)
		eqDealt(t, ev, 0, 75)
		eqDealt(t, ev, 1, 100)
	})
	test("ガードブレイク", func(t *testing.T, w *world) {
		eqDealt(t, w.play("guard_break", "wait", noLuck), 0, 80)
		eq(t, w.has(1, battle.DefDown, battle.Might), 1)
		w.skip(1)
		eqDealt(t, w.play("guard_break", "wait", noLuck), 0, 240) // 3ターン目まで残っている
	})
	test("ターゲット", func(t *testing.T, w *world) {
		before := w.s
		eqDealt(t, w.play("target", "wait", 2999), 0, 160)
		w.s = before
		eqDealt(t, w.play("target", "wait", 3000), 0, 80)
	})
	t.Run("オーバードライブ", func(t *testing.T) {
		for i, left := range []int{2, 0} { // 3個(ターン中のみ)を外すと2個が残り、2個を外すとターンの終わりに何も残らない
			w := newWorld(t).start(1)
			w.s.Sides[1].Buffs = []battle.Buff{{Kind: battle.AtkUp, Slot: battle.Blessing, Count: 3}, {Kind: battle.DefDown, Slot: battle.Might, Count: 1, Turns: 3}}
			ev := w.play("overdrive", "shield", noLuck, i)
			eqDealt(t, ev, 0, 66) // 200 ÷ (1 + 0.5 × (5 - 1))
			eq(t, len(only(ev, battle.EvDispel)), 1)
			eq(t, only(ev, battle.EvDispel)[0].Count, []int{3, 2}[i])
			eq(t, w.has(1, battle.DefUp, battle.Might), left)
			eq(t, w.has(1, battle.AtkUp, battle.Blessing), 3)
			eq(t, w.has(1, battle.DefDown, battle.Might), 1)
		}
	})
	test("オーバードライブ、外す物がない", func(t *testing.T, w *world) {
		eqDealt(t, w.play("overdrive", "wait", noLuck), 0, 200)
	})
	test("溜める", func(t *testing.T, w *world) {
		w.play("charge", "wait")
		w.play("charge", "wait")
		eqDealt(t, w.play("attack", "wait", noLuck), 0, 400)
		eq(t, w.has(0, battle.Charge, battle.Might), 0)
	})
	test("衝撃・再燃", func(t *testing.T, w *world) {
		w.play("charge", "wait")
		eqDealt(t, w.play("afterglow", "wait", noLuck), 0, 250)
		eq(t, w.has(0, battle.Charge, battle.Might), 3)
		w.skip(1)
		eqDealt(t, w.play("attack", "wait", noLuck), 0, 250)
	})
	test("衝撃・再燃、溜めなし", func(t *testing.T, w *world) {
		eqDealt(t, w.play("afterglow", "wait", noLuck), 0, 100)
		eq(t, w.has(0, battle.Charge, battle.Might), 0)
	})
	test("槌の滝が外れる", func(t *testing.T, w *world) {
		w.play("charge", "wait")
		eqDealt(t, w.play("hammer_fall", "wait", 7000), 0)
		eq(t, w.has(0, battle.Charge, battle.Might), 0)
	})
	test("槌の滝の運", func(t *testing.T, w *world) {
		eqDealt(t, w.play("hammer_fall", "wait", 6999, 2499), 0, 280)
	})
	test("大鹿威し", func(t *testing.T, w *world) {
		w.play("charge", "wait")
		eqDealt(t, w.play("deer_scare", "wait", noLuck), 0, 500)
		eq(t, w.has(1, battle.DefDown, battle.Might), 4)
	})
	test("大鹿威し、溜めなし", func(t *testing.T, w *world) {
		eqDealt(t, w.play("deer_scare", "wait", noLuck), 0, 200)
		eq(t, w.has(1, battle.DefDown, battle.Might), 0)
	})
	test("シールドが先", func(t *testing.T, w *world) {
		eqDealt(t, w.play("shield", "attack", noLuck), 1, 28)
		eqDealt(t, w.play("wait", "attack", noLuck), 1, 50)
		eqDealt(t, w.play("wait", "attack", noLuck), 1, 100)
	})
	t.Run("シールドが後", func(t *testing.T) {
		eqDealt(t, newWorld(t).start(1).play("shield", "attack", noLuck), 1, 100)
	})
	test("カウンター", func(t *testing.T, w *world) {
		eqDealt(t, w.play("counter", "attack", noLuck, noLuck), 0, 175)
	})
	test("カウンター、攻撃を受けない", func(t *testing.T, w *world) {
		eqDealt(t, w.play("counter", "wait", noLuck), 0, 50)
	})
	test("スティール", func(t *testing.T, w *world) {
		w.s.Sides[0].HP = 5000
		eqDealt(t, w.play("steal", "wait", noLuck), 0, 80)
		eq(t, w.s.Sides[0].HP, 5024)
	})
	test("スティールは残りHPを超えた分を含めない", func(t *testing.T, w *world) {
		w.s.Sides[0].HP, w.s.Sides[1].HP = 5000, 10
		w.play("steal", "wait", noLuck)
		eq(t, w.s.Over, true)
		eq(t, w.s.Sides[0].HP, 5003)
	})
	test("回復は最大HPで止まる", func(t *testing.T, w *world) {
		w.s.Sides[0].HP = 9990
		ev := w.play("steal", "wait", noLuck)
		eq(t, w.s.Sides[0].HP, 10000)
		eq(t, only(ev, battle.EvHeal)[0].Amount, 10)
	})
	test("サンクチュアリ", func(t *testing.T, w *world) {
		eqDealt(t, w.play("sanctuary", "attack", noLuck, noLuck), 1, 40)
		eq(t, w.has(0, battle.DefUp, battle.Might), 3)
	})
}

func TestGear(t *testing.T) {
	attack := func(w *world) int64 { return dealt(w.play("attack", "wait", noLuck), 0)[0] }
	struck := func(w *world) int64 { return dealt(w.play("wait", "attack", noLuck), 1)[0] }

	t.Run("止まった懐中時計", func(t *testing.T) {
		eq(t, attack(newWorld(t).gear(0, "watch").start(0)), 200)
		eq(t, attack(newWorld(t).gear(0, "watch").start(0).skip(2)), 100)
		eq(t, struck(newWorld(t).gear(0, "watch").start(0)), 100)
		eq(t, struck(newWorld(t).gear(0, "watch").start(0).skip(2)), 150)
	})
	t.Run("穴のあいた財布", func(t *testing.T) {
		w := newWorld(t).gear(0, "wallet").start(0)
		eq(t, attack(w), 200)
		eq(t, w.s.Sides[0].HP, 9800)
		w.s.Sides[0].HP = 150
		w.skip(1)
		eq(t, w.s.Sides[0].HP, 1)
	})
	t.Run("倒した行動でも財布のHPは減る", func(t *testing.T) {
		w := newWorld(t).gear(0, "wallet").start(0)
		w.s.Sides[1].HP = 50
		attack(w)
		eq(t, w.s.Over, true)
		eq(t, w.s.Sides[0].HP, 9800)
	})
	t.Run("迷子の鈴", func(t *testing.T) {
		for n, want := range []int64{100, 200, 100} {
			w := newWorld(t).gear(0, "bell").start(0)
			w.s.Sides[0].Buffs = []battle.Buff{{Kind: battle.DefUp, Slot: battle.Might, Count: 1}, {Kind: battle.Luck, Slot: battle.Blessing, Count: 1}}[:n]
			eq(t, attack(w), want)
		}
	})
	t.Run("迷子の鈴は即時のバフを数えない", func(t *testing.T) {
		w := newWorld(t).gear(0, "bell").start(0)
		eqDealt(t, w.play("target", "wait", noLuck), 0, 80)
	})
	t.Run("欠けたサイコロ", func(t *testing.T) {
		w := newWorld(t).gear(0, "die").start(0)
		eq(t, attack(w), 200)
		w.s.Sides[0].HP = 9900
		eq(t, attack(w), 100)
	})
	t.Run("書きかけの地図", func(t *testing.T) {
		w := newWorld(t).gear(0, "map").start(0)
		eq(t, attack(w), 200)
		eq(t, attack(w), 100)
	})
	t.Run("編みかけの毛布", func(t *testing.T) {
		w := newWorld(t).gear(0, "blanket")
		w.cfg.Sides[0].Skills = []battle.Skill{{ID: "wait", HitBP: 10000}, w.c.Skills["overdrive"].Skill, w.c.Skills["deer_scare"].Skill}
		eq(t, struck(w.start(0)), 50)
		eq(t, struck(w.skip(3)), 100)
	})
	t.Run("重すぎる鍋", func(t *testing.T) {
		eq(t, attack(newWorld(t).gear(0, "pot").start(0)), 66)
		eq(t, attack(newWorld(t).gear(0, "pot").start(0).skip(2)), 100)
		eq(t, struck(newWorld(t).gear(0, "pot").start(0)), 50)
		eq(t, struck(newWorld(t).gear(0, "pot").start(0).skip(2)), 50)
	})
	t.Run("傾いた天秤", func(t *testing.T) {
		w := newWorld(t).gear(0, "scale").start(0)
		eq(t, struck(w), 100)
		w.s.Sides[0].HP, w.s.Sides[1].HP = 4000, 5000
		eq(t, struck(w), 50)
	})
	t.Run("2つの装備は足し合わせる", func(t *testing.T) {
		w := newWorld(t).gear(0, "watch", "wallet").gear(1, "pot").start(0)
		ev := w.play("attack", "wait", noLuck)
		eqDealt(t, ev, 0, 150)
		eq(t, only(ev, battle.EvHit)[0].Gear, [2]int{4, 2})
	})
}

// 想定タグを書き換えても、戦闘の結果は変わらない。
func TestTagsDoNotChangeBattle(t *testing.T) {
	fight := func(c *content.Catalog, seed uint64) (all []battle.Event) {
		rng := rand.New(rand.NewPCG(seed, 0))
		ids := []string{"rising", "guard_break", "target", "overdrive", "charge", "afterglow", "hammer_fall", "deer_scare", "shield", "counter", "steal", "sanctuary"}
		gear := []string{"watch", "wallet", "bell", "die", "map", "blanket", "pot", "scale"}
		cfg := &battle.Config{Rules: c.Rules.Battle}
		for side := range cfg.Sides {
			sp := battle.Spec{Attack: 100, MaxHP: 10000, HP: 10000, Skills: []battle.Skill{c.Skills["attack"].Skill}}
			rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
			for _, id := range ids[:4] {
				sp.Skills = append(sp.Skills, c.Skills[id].Skill)
			}
			sp.Gear = slices.Concat(c.Equipment[gear[rng.IntN(4)]].Effects, c.Equipment[gear[4+rng.IntN(4)]].Effects)
			cfg.Sides[side] = sp
		}
		s, ev := battle.Start(cfg, rng)
		for all = ev; !s.Over && s.Turn <= 50; all = append(all, ev...) {
			var a [2]string
			for side := range a {
				if s.Awaiting[side] {
					u := battle.Usable(cfg, &s, side)
					a[side] = u[rng.IntN(len(u))]
				}
			}
			var err error
			if s, ev, err = battle.Resolve(cfg, s, a, rng); err != nil {
				t.Fatal(err)
			}
		}
		return all
	}
	normal, blank := loadCatalog(t), loadCatalog(t)
	for id, sk := range blank.Skills {
		sk.Tag = "none"
		blank.Skills[id] = sk
	}
	for seed := range uint64(200) {
		if !reflect.DeepEqual(fight(normal, seed), fight(blank, seed)) {
			t.Fatalf("種 %d で結果が変わった", seed)
		}
	}
}
