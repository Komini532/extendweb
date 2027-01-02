// Package sim は、決まった方針で自動的に遊び、数値を集計する。
// 方針は測定のためのもので、ゲームの規則ではない。
package sim

import (
	"maps"
	"slices"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/number"
	"github.com/komini532/extendweb/server/internal/run"
)

// Policy は自動で遊ぶ方針。
type Policy interface {
	Loadout(c *content.Catalog, rng battle.Rand) run.Player // Level は呼ぶ側が入れる
	PickAura(c *content.Catalog, s *run.State, rng battle.Rand) int
	Event(c *content.Catalog, s *run.State, rng battle.Rand) string
	Battle(cfg *battle.Config, s *battle.State, side int, rng battle.Rand) string
	Altar(c *content.Catalog, s *run.State, rng battle.Rand) string
}

// Naive は考えない遊び方。初めから使えるものと、そのとき選べるものから、等しい確率で選ぶ。
var Naive Policy = naive{}

type naive struct{}

func (naive) Loadout(c *content.Catalog, rng battle.Rand) run.Player {
	skills, gear := Starters(c)
	return run.Player{Skills: sample(skills, run.SkillSlots, rng), Gear: sample(gear, run.GearSlots, rng)}
}

func (naive) PickAura(_ *content.Catalog, s *run.State, rng battle.Rand) int {
	return rng.IntN(len(s.Offers))
}

func (naive) Event(c *content.Catalog, s *run.State, rng battle.Rand) string {
	if s.Event == run.EventRest {
		return []string{run.OptHeal, run.OptTrain}[rng.IntN(2)]
	}
	if s.HP <= number.Portion(s.MaxHP, c.Rules.Events.DealCostBP) {
		return run.OptDecline
	}
	return []string{run.OptAccept, run.OptDecline}[rng.IntN(2)]
}

func (naive) Battle(cfg *battle.Config, s *battle.State, side int, rng battle.Rand) string {
	usable := battle.Usable(cfg, s, side)
	return usable[rng.IntN(len(usable))]
}

func (naive) Altar(c *content.Catalog, s *run.State, _ battle.Rand) string { return strongest(c, s) }

// Starters は、ステージで解放しなくても使えるスキルと装備を返す。通常攻撃は含めない。
func Starters(c *content.Catalog) (skills, gear []string) {
	locked := map[string]bool{content.AttackSkill: true}
	lockedGear := map[string]bool{}
	for _, v := range c.Venues {
		locked[v.UnlockSkill], lockedGear[v.UnlockEquipment] = true, true
	}
	for _, id := range slices.Sorted(maps.Keys(c.Skills)) {
		if !locked[id] && c.Skills[id].Tag != content.TagEnemy {
			skills = append(skills, id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(c.Equipment)) {
		if !lockedGear[id] {
			gear = append(gear, id)
		}
	}
	return skills, gear
}

func sample(from []string, n int, rng battle.Rand) []string {
	pool := slices.Clone(from)
	for i := range n {
		j := i + rng.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	return pool[:n]
}

// strongest は、威力が最大のスキル。同じなら構成の順。
func strongest(c *content.Catalog, s *run.State) string {
	best := content.AttackSkill
	for _, id := range s.Player.Skills {
		if c.Skills[id].PowerBP > c.Skills[best].PowerBP {
			best = id
		}
	}
	return best
}

// Setup は、決まった構成でお膳立てをする遊び方。
func Setup(skills, gear []string) Policy { return setup{skills, gear} }

type setup struct{ skills, gear []string }

func (p setup) Loadout(*content.Catalog, battle.Rand) run.Player {
	return run.Player{Skills: slices.Clone(p.skills), Gear: slices.Clone(p.gear)}
}

// オーラの選びやすさ。一撃を大きくするものを優先する。ここにないものは 1。
var auraScore = map[string]int{
	"dayflower": 6, "sunflower": 5, "woodsorrel": 5, "pampas": 5, "ladybug": 4,
	"clover": 3, "dandelion": 3, "horsetail": 3, "daybreak": 3, "poppy": 3,
	"butterfly": 2, "plantain": 2, "bee": 2,
}

func (setup) PickAura(_ *content.Catalog, s *run.State, _ battle.Rand) int {
	best, bestScore := 0, 0
	for i, id := range s.Offers {
		score := max(auraScore[id], 1)
		if s.Auras[id] > 0 {
			score += 2
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

func (setup) Event(_ *content.Catalog, s *run.State, _ battle.Rand) string {
	healthy := number.CompareRatio(s.HP, s.MaxHP, 6, 10) >= 0
	switch {
	case s.Event == run.EventRest && healthy:
		return run.OptTrain
	case s.Event == run.EventRest:
		return run.OptHeal
	case healthy:
		return run.OptAccept
	}
	return run.OptDecline
}

const (
	guardSkill  = "shield"
	chargeSkill = "charge"
	danger      = 2 // 相手の地力がこの個数以上なら守る
	fullCharge  = 6 // 溜めをこの個数まで重ねる
)

func (setup) Battle(cfg *battle.Config, s *battle.State, side int, _ battle.Rand) string {
	foeHP := s.Sides[1-side].HP
	usable := battle.Usable(cfg, s, side)
	kill, best := "", ""
	var bestDamage int64
	killCT := 0
	for _, sk := range cfg.Sides[side].Skills {
		if sk.PowerBP == 0 || !slices.Contains(usable, sk.ID) {
			continue
		}
		d := battle.Estimate(cfg, s, side, sk.ID)
		if d >= foeHP && (kill == "" || sk.CT < killCT) {
			kill, killCT = sk.ID, sk.CT
		}
		if d > bestDamage {
			best, bestDamage = sk.ID, d
		}
	}
	threat, charge := 0, 0
	for _, b := range s.Sides[1-side].Buffs {
		if b.Slot == battle.Might && (b.Kind == battle.AtkUp || b.Kind == battle.Charge) {
			threat += b.Count
		}
	}
	for _, b := range s.Sides[side].Buffs {
		if b.Kind == battle.Charge {
			charge += b.Count
		}
	}
	switch {
	case kill != "":
		return kill
	case charge >= fullCharge: // 守っている間に溜めが切れないよう、先に撃つ
		return best
	case threat >= danger && battle.FoeToAct(s, side) && slices.Contains(usable, guardSkill):
		return guardSkill
	case slices.Contains(usable, chargeSkill) && bestDamage < foeHP/2:
		return chargeSkill
	}
	return best
}

func (setup) Altar(c *content.Catalog, s *run.State, _ battle.Rand) string { return strongest(c, s) }
