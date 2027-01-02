package battle

import (
	"fmt"
	"slices"
)

// Shot は祭壇に放った一発。
type Shot struct {
	Skill  string
	Damage int64
	Lucky  bool
}

// Altar は、相手のいない新しい戦闘の1ターン目として、スキルを1回だけ放つ。
// CT、ICT、命中は見ない。
func Altar(r Rules, sp Spec, skillID string, rng Rand) (Shot, error) {
	i := slices.IndexFunc(sp.Skills, func(sk Skill) bool { return sk.ID == skillID })
	if i < 0 || sp.Skills[i].PowerBP == 0 {
		return Shot{}, fmt.Errorf("%w: %q は祭壇に放てない", ErrAction, skillID)
	}
	s := State{Turn: 1, Step: 1, Solo: true, Sides: [2]Fighter{newFighter(sp), newFighter(Spec{})}}
	e := &engine{cfg: &Config{Rules: r, Sides: [2]Spec{sp, {}}}, s: &s, rng: rng}
	e.battleStart()
	lucky, dmg, _ := e.strike(e.prepare(0, sp.Skills[i]))
	return Shot{Skill: skillID, Damage: dmg, Lucky: lucky}, nil
}

// Estimate は、いま使ったときのダメージを見積もる。必ず当たり、確率の効果と運は外れるとみなす。
// 攻撃しないスキルは 0。状態は書き換えない。
func Estimate(cfg *Config, s *State, side int, skillID string) int64 {
	// 「行動前」の効果はバフを足すだけなので、表は写さず、足したときに元の配列へ書かないようにする
	next := *s
	for i := range next.Sides {
		next.Sides[i].Buffs = slices.Clip(next.Sides[i].Buffs)
	}
	e := &engine{cfg: cfg, s: &next, rng: unlucky{}}
	sk := e.skill(side, skillID)
	if sk.PowerBP == 0 {
		return 0
	}
	e.fireSkill(AtBeforeAction, side, sk.ID)
	_, dmg, _ := e.strike(&action{side: side, skill: sk, pre: next, hit: true})
	return dmg
}

// unlucky は、確率の抽選がすべて外れる乱数。
type unlucky struct{}

func (unlucky) IntN(n int) int { return n - 1 }
