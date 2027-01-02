package battle

import (
	"slices"

	"github.com/komini532/extendweb/server/internal/number"
)

// Holds は、side から見て条件を満たすかを返す。skillID は、これから使うスキル。
func Holds(cfg *Config, s *State, side int, skillID string, c Cond) bool {
	me, foe := &s.Sides[side], &s.Sides[1-side]
	if s.Solo && (c.FoeHas != "" || c.FoeLacks != "" || c.FoeUnfavorable || c.HitThisTurn || c.HPRatioBelowFoe) {
		return false
	}
	maxHP := cfg.Sides[side].MaxHP
	switch {
	case c.TurnMod > 0 && !slices.Contains(c.TurnRem, s.Turn%c.TurnMod),
		c.TurnMax > 0 && s.Turn > c.TurnMax,
		c.HPMinBP > 0 && number.CompareRatio(me.HP, maxHP, c.HPMinBP, number.BP) < 0,
		c.HPMaxBP > 0 && number.CompareRatio(me.HP, maxHP, c.HPMaxBP, number.BP) > 0,
		c.SelfHas != "" && !has(me, c.SelfHas),
		c.FoeHas != "" && !has(foe, c.FoeHas),
		c.FoeLacks != "" && has(foe, c.FoeLacks),
		c.FoeUnfavorable && !slices.ContainsFunc(foe.Buffs, func(b Buff) bool { return !cfg.Rules.Favorable[b.Kind] }),
		c.HitThisTurn && !me.HitThisTurn,
		c.BuffKindsOdd && buffKinds(me)%2 == 0,
		c.HPHundredsEven && me.HP/100%2 != 0,
		c.SkillUnused && (skillID == "" || me.Used[skillID]),
		c.LockedSkillsMin > 0 && lockedSkills(me) < c.LockedSkillsMin,
		c.HPRatioBelowFoe && number.CompareRatio(me.HP, maxHP, foe.HP, cfg.Sides[1-side].MaxHP) >= 0:
		return false
	}
	return true
}

func has(f *Fighter, k Kind) bool {
	return slices.ContainsFunc(f.Buffs, func(b Buff) bool { return b.Kind == k })
}

// buffKinds は付いているバフの種類の数。枠が違っても同じ名前なら1種類。
func buffKinds(f *Fighter) int {
	n := 0
	for i, b := range f.Buffs {
		if !slices.ContainsFunc(f.Buffs[:i], func(x Buff) bool { return x.Kind == b.Kind }) {
			n++
		}
	}
	return n
}

func lockedSkills(f *Fighter) int {
	n := 0
	for _, turns := range f.Locked {
		if turns > 0 {
			n++
		}
	}
	return n
}
