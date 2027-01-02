// Package run は道中を扱う。マスの並び、3択、出来事、敵の行動の選択、祭壇。
package run

import (
	"slices"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

// enemySpec は、敵を戦闘の一人分の設定にする。
func enemySpec(c *content.Catalog, enc content.Encounter) battle.Spec {
	e := c.Enemies[enc.Enemy]
	sp := battle.Spec{Attack: enc.Attack, MaxHP: enc.HP, HP: enc.HP, Blessings: e.Traits}
	for _, id := range e.Skills {
		sp.Skills = append(sp.Skills, c.Skills[id].Skill)
	}
	for _, id := range e.Gear {
		sp.Gear = append(sp.Gear, c.Equipment[id].Effects...)
	}
	return sp
}

// Choose は敵の行動を選ぶ。habitBP の確率で癖に従い、外れたら使えるほかの行動から等しい確率で選ぶ。
// 癖は上から見て、条件を満たし、いま使える最初のもの。
func Choose(cfg *battle.Config, s *battle.State, side int, habit []content.HabitRule, habitBP int, rng battle.Rand) string {
	usable := battle.Usable(cfg, s, side)
	i := slices.IndexFunc(habit, func(h content.HabitRule) bool {
		return slices.Contains(usable, h.Skill) && battle.Holds(cfg, s, side, h.Skill, h.When)
	})
	if i < 0 {
		return usable[rng.IntN(len(usable))]
	}
	usual := habit[i].Skill
	others := slices.DeleteFunc(usable, func(id string) bool { return id == usual })
	if len(others) == 0 || rng.IntN(10000) < habitBP {
		return usual
	}
	return others[rng.IntN(len(others))]
}
