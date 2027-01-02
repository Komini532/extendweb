package battle

import (
	"slices"

	"github.com/komini532/extendweb/server/internal/number"
)

// action は、処理している1つの行動。
type action struct {
	side    int
	skill   Skill
	pre     State  // 行動の直前の状態。条件と倍率はこれで決める
	instant []Buff // この行動にだけ働くバフ
	hit     bool
	dealt   int64 // 実際に減らした相手の HP
	shown   int64 // 画面に出すダメージ
}

// prepare は「行動前」の効果を働かせ、行動の直前の状態を写し取る。
func (e *engine) prepare(side int, sk Skill) *action {
	e.fireSkill(AtBeforeAction, side, sk.ID)
	return &action{side: side, skill: sk, pre: e.s.clone(), hit: true}
}

// act は1人の行動を処理し、再行動が当たったかを返す。
func (e *engine) act(side int, sk Skill) bool {
	e.emit(Event{Type: EvAction, Side: side, Skill: sk.ID})
	a := e.prepare(side, sk)

	me := &e.s.Sides[side]
	me.Used[sk.ID] = true
	if sk.CT > 0 {
		me.Locked[sk.ID] = sk.CT + 1
	}
	attacks := sk.PowerBP > 0
	if attacks {
		me.AttackUses++
		e.attack(a)
	}
	if e.s.Sides[1-side].HP == 0 { // 倒した。自分の HP に関わる効果だけを済ませる
		e.apply(a, AtAfterAction, DoLifesteal)
		e.apply(a, AtAfterAction, DoLoseHP)
		e.over(side)
		return false
	}
	if attacks && a.hit {
		e.struck(1-side, a.shown)
		if me.HP == 0 { // 反撃で倒れた
			e.over(1 - side)
			return false
		}
	}
	e.apply(a, AtAfterAction, DoLifesteal)
	if attacks {
		me.Buffs = slices.DeleteFunc(me.Buffs, func(b Buff) bool { return b.Kind == Charge })
	}
	e.apply(a, AtAfterAction, DoDispel)
	e.apply(a, AtAfterAction, DoGrant)
	if !attacks {
		e.apply(a, AtOnSupport, DoGrant)
	}
	e.apply(a, AtAfterAction, DoLoseHP)
	return e.rerun(a)
}

// attack は命中と運を抽選し、当たればダメージを与える。
func (e *engine) attack(a *action) {
	if a.hit = roll(e.rng, a.skill.HitBP); !a.hit {
		e.emit(Event{Type: EvMiss, Side: a.side, Skill: a.skill.ID})
		return
	}
	lucky, dmg, gear := e.strike(a)
	target := &e.s.Sides[1-a.side]
	before := target.HP
	loss := e.absorb(1-a.side, dmg)
	endured := loss >= target.HP && e.endure(1-a.side)
	if endured {
		loss = target.HP - 1
	}
	target.HP = number.Add(target.HP, -loss)
	target.HitThisTurn = true
	a.dealt, a.shown = before-target.HP, dmg
	e.emit(Event{
		Type: EvHit, Side: a.side, Skill: a.skill.ID, Damage: dmg, Lucky: lucky, Final: target.HP == 0,
		Gear: gear,
	})
	if endured {
		e.emit(Event{Type: EvEndure, Side: 1 - a.side})
	}
}

// strike は、当たった攻撃の運を抽選し、ダメージと、両者の装力の個数を返す。
func (e *engine) strike(a *action) (lucky bool, dmg int64, gear [2]int) {
	e.apply(a, AtOnAttack, DoGrant)
	r := e.cfg.Rules
	me, foe := &a.pre.Sides[a.side], &a.pre.Sides[1-a.side]
	lucky = roll(e.rng, r.LuckBaseBP+r.LuckStepBP*(count(me.Buffs, Luck)+count(a.instant, Luck)))
	atkGear := e.gear(&a.pre, a.side, a.skill.ID, AtkUp, AtkDown)
	defGear := e.gear(&a.pre, 1-a.side, "", DefUp, DefDown)
	dmg = damage(r, blow{
		Attack:  e.cfg.Sides[a.side].Attack,
		PowerBP: a.skill.PowerBP,
		Atk:     slices.Concat(a.instant, me.Buffs, atkGear),
		Def:     slices.Concat(foe.Buffs, defGear),
		Lucky:   lucky,
	})
	return lucky, dmg, [2]int{
		count(atkGear, AtkUp) - count(atkGear, AtkDown),
		count(defGear, DefUp) - count(defGear, DefDown),
	}
}

// gear は、いま働いている装備の効果を、枠「装力」のバフとして返す。
func (e *engine) gear(s *State, side int, skillID string, up, down Kind) (buffs []Buff) {
	for _, ef := range e.cfg.Sides[side].Gear {
		if ef.Do == DoModifier && (ef.Kind == up || ef.Kind == down) && Holds(e.cfg, s, side, skillID, ef.When) {
			buffs = append(buffs, Buff{Kind: ef.Kind, Slot: Gear, Count: ef.Count})
		}
	}
	return
}

// rerun は行動の直後に再行動を抽選する。
func (e *engine) rerun(a *action) bool {
	r := e.cfg.Rules
	n := count(e.s.Sides[a.side].Buffs, Rerun) + count(a.instant, Rerun)
	if !roll(e.rng, r.RerunStepBP*min(n, r.RerunMax)) {
		return false
	}
	e.emit(Event{Type: EvRerun, Side: a.side})
	return true
}

func count(buffs []Buff, k Kind) int {
	n := 0
	for _, b := range buffs {
		if b.Kind == k {
			n += b.Count
		}
	}
	return n
}

// roll は bp/10000 の確率で真を返す。必ず決まる場合は乱数を使わない。
func roll(rng Rand, bp int) bool {
	switch {
	case bp <= 0:
		return false
	case bp >= int(number.BP):
		return true
	}
	return rng.IntN(int(number.BP)) < bp
}
