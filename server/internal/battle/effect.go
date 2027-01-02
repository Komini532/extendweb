package battle

import (
	"slices"

	"github.com/komini532/extendweb/server/internal/number"
)

// fire は、行動と関係なく働く時期の祝福の効果を処理する。
func (e *engine) fire(at string, side int) { e.fireSkill(at, side, "") }

func (e *engine) fireSkill(at string, side int, skillID string) {
	for _, ef := range e.cfg.Sides[side].Blessings {
		if ef.At == at && ef.Do == DoGrant && Holds(e.cfg, e.s, side, skillID, ef.When) {
			e.grant(ef, Blessing, side, nil)
		}
	}
}

// apply は、行動のスキル、行動した側の祝福、装備のうち、時期と種類が合う効果を処理する。
// 条件は行動の直前の状態で判定する。外れたら、相手への効果は働かない。
func (e *engine) apply(a *action, at, do string) {
	e.applyFrom(a, a.skill.Effects, Might, at, do)
	e.applyFrom(a, e.cfg.Sides[a.side].Blessings, Blessing, at, do)
	e.applyFrom(a, e.cfg.Sides[a.side].Gear, Gear, at, do)
}

func (e *engine) applyFrom(a *action, effects []Effect, slot Slot, at, do string) {
	for _, ef := range effects {
		if ef.At != at || ef.Do != do || ef.Foe && !a.hit || !Holds(e.cfg, &a.pre, a.side, a.skill.ID, ef.When) {
			continue
		}
		switch ef.Do {
		case DoGrant:
			e.grant(ef, slot, a.side, a)
		case DoDispel:
			e.dispel(1 - a.side)
		case DoLifesteal:
			e.heal(a.side, number.Portion(a.dealt, ef.BP))
		case DoLoseHP:
			e.loseHP(a.side, ef.BP)
		}
	}
}

// grant はバフを付ける。「即時」は状態に残さず、行動 a にだけ働かせる。
func (e *engine) grant(ef Effect, slot Slot, side int, a *action) {
	f := &e.s.Sides[side]
	n := ef.Count
	switch ef.Scale {
	case ScaleTurn:
		n = min(e.s.Turn, ef.Cap)
	case ScaleAttackUses:
		n = min(f.AttackUses, ef.Cap)
	}
	if n == 0 || ef.Chance > 0 && !roll(e.rng, ef.Chance) {
		return
	}
	b := Buff{Kind: ef.Kind, Slot: slot, Count: n, Turns: ef.Turns}
	if ef.Instant {
		a.instant = append(a.instant, b)
		return
	}
	to := side
	if ef.Foe {
		to = 1 - side
	}
	e.s.Sides[to].Buffs = append(e.s.Sides[to].Buffs, b)
	e.emit(Event{Type: EvBuff, Side: to, Kind: b.Kind, Count: n})
}

// dispel は、有利な地力のバフから等しい確率で1つ選び、付与1回分をまとめて外す。
func (e *engine) dispel(side int) {
	f := &e.s.Sides[side]
	var at []int
	for i, b := range f.Buffs {
		if b.Slot == Might && e.cfg.Rules.Favorable[b.Kind] {
			at = append(at, i)
		}
	}
	if len(at) == 0 {
		return
	}
	i := at[pickOne(e.rng, len(at))]
	e.emit(Event{Type: EvDispel, Side: side, Kind: f.Buffs[i].Kind, Count: f.Buffs[i].Count})
	f.Buffs = slices.Delete(f.Buffs, i, i+1)
}

// pickOne は 0〜n-1 から等しい確率で選ぶ。1つしかなければ乱数を使わない。
func pickOne(rng Rand, n int) int {
	if n == 1 {
		return 0
	}
	return rng.IntN(n)
}

// heal は最大 HP を超えない範囲で回復する。
func (e *engine) heal(side int, amount int64) {
	f := &e.s.Sides[side]
	after := min(number.Add(f.HP, amount), max(e.cfg.Sides[side].MaxHP, f.HP))
	if after == f.HP {
		return
	}
	e.emit(Event{Type: EvHeal, Side: side, Amount: after - f.HP})
	f.HP = after
}

// loseHP は最大 HP の割合だけ HP を減らす。これでは倒れず、最低 1 が残る。
func (e *engine) loseHP(side int, bp int64) {
	f := &e.s.Sides[side]
	after := max(number.Add(f.HP, -number.Portion(e.cfg.Sides[side].MaxHP, bp)), 1)
	e.emit(Event{Type: EvLoseHP, Side: side, Amount: f.HP - after})
	f.HP = after
}
