package battle_test

import (
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
)

func TestAuras(t *testing.T) {
	attack := func(w *world, rolls ...int) int64 {
		w.t.Helper()
		return dealt(w.play("attack", "wait", append([]int{noLuck}, rolls...)...), 0)[0]
	}
	test := func(name string, f func(t *testing.T, w *world)) {
		t.Run(name, func(t *testing.T) { f(t, newWorld(t)) })
	}
	test("ツユクサ", func(t *testing.T, w *world) {
		w.aura(0, "dayflower", 3).start(0)
		eq(t, attack(w), 300)
		eq(t, attack(w), 100)
	})
	test("ヒマワリが当たる", func(t *testing.T, w *world) {
		w.aura(0, "sunflower", 3).start(0, 4999)
		for _, want := range []int64{250, 250, 250, 100} {
			eq(t, attack(w), want)
		}
	})
	test("ヒマワリが外れる", func(t *testing.T, w *world) {
		eq(t, attack(w.aura(0, "sunflower", 3).start(0, 5000)), 100)
	})
	test("タンポポ", func(t *testing.T, w *world) {
		w.aura(0, "dandelion", 2).start(0, 4999)
		eqDealt(t, w.play("wait", "attack", noLuck), 1, 50)
	})
	test("ハルジオン", func(t *testing.T, w *world) {
		w.aura(0, "fleabane", 3).start(0)
		w.s.Sides[0].HP = 2500
		eq(t, attack(w), 250)
		w.s.Sides[0].HP = 2501
		eq(t, attack(w), 100)
	})
	test("スギナ", func(t *testing.T, w *world) {
		w.aura(0, "horsetail", 1).start(0)
		eqDealt(t, w.play("attack", "attack", noLuck, noLuck), 1, 100)
		eqDealt(t, w.play("attack", "attack", noLuck, noLuck), 1, 66)
		eqDealt(t, w.play("attack", "attack", noLuck, noLuck), 1, 50)
		eqDealt(t, w.play("attack", "attack", noLuck, noLuck), 1, 50)
	})
	test("ススキ Lv1", func(t *testing.T, w *world) {
		w.aura(0, "pampas", 1).start(0)
		for _, want := range []int64{150, 200, 200, 100} {
			eq(t, attack(w), want)
		}
	})
	test("ススキ Lv3", func(t *testing.T, w *world) {
		eq(t, attack(w.aura(0, "pampas", 3).start(0).skip(5)), 350)
	})
	test("カタバミ Lv2", func(t *testing.T, w *world) {
		w.aura(0, "woodsorrel", 2).start(0)
		ev := w.play("attack", "attack", noLuck, noLuck)
		eqDealt(t, ev, 0, 200)
		eqDealt(t, ev, 1, 100)
		ev = w.play("attack", "attack", noLuck, noLuck)
		eqDealt(t, ev, 0, 100)
		eqDealt(t, ev, 1, 66)
	})
	test("カタバミ Lv3 は再行動の前にも付く", func(t *testing.T, w *world) {
		w.aura(0, "woodsorrel", 3).start(0)
		eqDealt(t, w.play("rising", "wait", noLuck, 2999), 0, 100)
		// 祝福 2+2 個で3倍、ライジングの地力 1 個で1.5倍
		eqDealt(t, w.play("attack", "", noLuck), 0, 450)
	})
	test("ヒナゲシ", func(t *testing.T, w *world) {
		w.aura(0, "poppy", 2).start(0)
		w.s.Sides[0].HP, w.s.Sides[1].HP = 5000, 100
		attack(w)
		eq(t, w.s.Over, true)
		eq(t, w.s.Sides[0].HP, 5700)
	})
	test("ヒナゲシは負けた側に働かない", func(t *testing.T, w *world) {
		w.aura(1, "poppy", 2).start(0)
		w.s.Sides[1].HP = 100
		attack(w)
		eq(t, w.s.Sides[1].HP, 0)
	})
	test("テントウムシとターゲット", func(t *testing.T, w *world) {
		w.aura(0, "ladybug", 3).start(0)
		eqDealt(t, w.play("target", "wait", 6499), 0, 160)
		eqDealt(t, w.play("attack", "wait", 4000), 0, 100) // 攻撃の後は 40%
	})
	test("トンボ", func(t *testing.T, w *world) {
		w.aura(0, "dragonfly", 3).start(0)
		w.play("attack", "wait", noLuck) // 攻撃では抽選しない
		w.play("charge", "wait", 3499)
		eq(t, w.s.Step, 2)
		w.play("charge", "", 3500)
		eq(t, w.s.Step, 1)
	})
	test("チョウ", func(t *testing.T, w *world) {
		w.aura(0, "butterfly", 1).start(0)
		w.cfg.Sides[1].Attack = 500
		eqDealt(t, w.play("wait", "attack", noLuck), 1, 500)
		eq(t, w.s.Sides[0].HP, 10000)
		eq(t, w.s.Sides[0].Buffs[0].Amount, 300)
		eqDealt(t, w.play("wait", "attack", noLuck), 1, 500)
		eq(t, w.s.Sides[0].HP, 9800)
		eq(t, len(w.s.Sides[0].Buffs), 0)
	})
	test("チョウの期限", func(t *testing.T, w *world) {
		w.aura(0, "butterfly", 1).start(0).skip(2)
		eq(t, len(w.s.Sides[0].Buffs), 1)
		w.skip(1)
		eq(t, len(w.s.Sides[0].Buffs), 0)
	})
	test("バリアが受けた分はスティールで回復しない", func(t *testing.T, w *world) {
		w.aura(1, "butterfly", 1).start(0)
		w.s.Sides[0].HP = 5000
		w.cfg.Sides[0].Attack = 1100
		w.play("steal", "wait", noLuck) // 880 のうち 800 はバリアが受ける
		eq(t, w.s.Sides[0].HP, 5024)
	})
	test("アザミ", func(t *testing.T, w *world) {
		w.aura(0, "thistle", 1).aura(0, "butterfly", 3).start(0)
		w.cfg.Sides[1].Attack = 1000
		ev := w.play("wait", "attack", noLuck, 2999)
		eq(t, w.s.Sides[1].HP, 9920) // バリアが全部受けても、画面の 1000 から計算する
		eq(t, only(ev, battle.EvReflect)[0].Amount, 80)
		eq(t, w.s.Sides[1].HitThisTurn, false)
		w.play("wait", "attack", noLuck, 3000)
		eq(t, w.s.Sides[1].HP, 9920)
	})
	test("反撃もバリアが受ける", func(t *testing.T, w *world) {
		w.aura(0, "thistle", 1).aura(1, "butterfly", 1).start(0)
		w.cfg.Sides[1].Attack = 1000
		w.play("wait", "attack", noLuck, 2999)
		eq(t, w.s.Sides[1].HP, 10000)
	})
	test("オオバコ", func(t *testing.T, w *world) {
		w.aura(0, "plantain", 2).start(1)
		ev := w.play("wait", "attack", noLuck, 4999)
		eqDealt(t, ev, 1, 100) // 受けた一撃そのものは減らない
		eq(t, w.has(0, battle.DefUp, battle.Blessing), 1)
		w.skip(1)
		eqDealt(t, w.play("wait", "attack", noLuck, 5000), 1, 66)
		eq(t, w.has(0, battle.DefUp, battle.Blessing), 0)
	})
	test("オオバコは外れた攻撃で抽選しない", func(t *testing.T, w *world) {
		w.aura(0, "plantain", 2).start(0)
		w.play("wait", "hammer_fall", 7000)
	})
	test("ミツバチ", func(t *testing.T, w *world) {
		w.aura(0, "bee", 3).aura(0, "dayflower", 3).start(0)
		eq(t, attack(w, 4999), 300)
		eq(t, attack(w, 5000), 300)
		eq(t, attack(w), 100)
	})
	test("ミツバチは地力のバフで抽選しない", func(t *testing.T, w *world) {
		w.aura(0, "bee", 3).start(0)
		w.play("shield", "wait")
		eq(t, w.has(0, battle.DefUp, battle.Might), 2)
	})
	test("ミツバチは1つだけ延ばす", func(t *testing.T, w *world) {
		w.aura(0, "bee", 3).aura(0, "dayflower", 3).aura(0, "pampas", 1).start(0)
		w.play("wait", "wait", 4999, 1)
		eq(t, w.has(0, battle.AtkUp, battle.Blessing), 1+2) // 延びたススキ 1 と、2ターン目のススキ 2
	})
	test("四葉 Lv1 は1回引き直す", func(t *testing.T, w *world) {
		eq(t, attack(w.aura(0, "clover", 1).aura(0, "sunflower", 3).start(0, 5000, 4999)), 250)
	})
	test("四葉 Lv1 でも外れる", func(t *testing.T, w *world) {
		eq(t, attack(w.aura(0, "clover", 1).aura(0, "sunflower", 3).start(0, 5000, 5000)), 100)
	})
	test("四葉 Lv3 は必ず当たる", func(t *testing.T, w *world) {
		eq(t, attack(w.aura(0, "clover", 3).aura(0, "sunflower", 3).start(0)), 250)
	})
	test("四葉は運とスキルの抽選に働かない", func(t *testing.T, w *world) {
		w.aura(0, "clover", 3).start(0)
		eqDealt(t, w.play("rising", "wait", noLuck, 3000), 0, 50)
		eqDealt(t, w.play("hammer_fall", "wait", 7000), 0)
	})
	test("黎明 Lv1", func(t *testing.T, w *world) {
		w.aura(0, "daybreak", 1).start(0)
		w.s.Sides[0].HP = 50
		ev := w.play("wait", "attack", noLuck, 4999)
		eq(t, w.s.Sides[0].HP, 1)
		eq(t, only(ev, battle.EvHit)[0].Final, false)
		eq(t, len(only(ev, battle.EvEndure)), 1)
	})
	test("黎明 Lv2 は1回だけ", func(t *testing.T, w *world) {
		w.aura(0, "daybreak", 2).start(0)
		w.s.Sides[0].HP = 50
		w.play("wait", "attack", noLuck)
		eq(t, w.s.Sides[0].HP, 1)
		ev := w.play("wait", "attack", noLuck)
		eq(t, w.s.Over, true)
		eq(t, only(ev, battle.EvHit)[0].Final, true)
	})
	test("黎明 Lv3", func(t *testing.T, w *world) {
		w.aura(0, "daybreak", 3).start(0)
		w.s.Sides[0].HP = 50
		w.play("wait", "attack", noLuck)
		w.play("wait", "attack", noLuck, 999)
		eq(t, w.s.Sides[0].HP, 1)
		w.play("wait", "attack", noLuck, 1000)
		eq(t, w.s.Over, true)
	})
	test("致命的でなければ黎明は働かない", func(t *testing.T, w *world) {
		w.aura(0, "daybreak", 2).start(0)
		w.play("wait", "attack", noLuck)
		eq(t, w.s.Sides[0].Endured, 0)
	})
}

func TestReflectAndWinner(t *testing.T) {
	t.Run("倒す一撃には反撃しない", func(t *testing.T) {
		w := newWorld(t).aura(0, "thistle", 1).start(0)
		w.s.Sides[0].HP, w.s.Sides[1].HP = 50, 5
		ev := w.play("wait", "attack", noLuck)
		eq(t, w.s.Over, true)
		eq(t, w.s.Winner, 1)
		eq(t, w.s.Sides[1].HP, 5)
		eq(t, len(only(ev, battle.EvOver)), 1)
	})
	t.Run("反撃で攻撃した側が倒れる", func(t *testing.T) {
		w := newWorld(t).aura(0, "thistle", 1).aura(0, "poppy", 1).aura(1, "daybreak", 2).start(1)
		w.cfg.Sides[1].Attack = 1000
		w.s.Sides[0].HP, w.s.Sides[1].HP = 5000, 50
		ev := w.play("wait", "attack", noLuck, 2999)
		eq(t, w.s.Over, true)
		eq(t, w.s.Winner, 0)
		eq(t, w.s.Sides[1].HP, 0)
		eq(t, w.s.Sides[0].HP, 4500) // 1000 を受け、勝ってヒナゲシで 500 回復する
		eq(t, len(only(ev, battle.EvOver)), 1)
		eq(t, len(only(ev, battle.EvEndure)), 0)
	})
}

func TestBlessingIsNotDispelled(t *testing.T) {
	w := newWorld(t).aura(1, "sunflower", 1).start(0, 0)
	w.play("overdrive", "wait", noLuck)
	eq(t, w.has(1, battle.AtkUp, battle.Blessing), 1)
}
