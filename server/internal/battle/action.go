package battle

import "github.com/komini532/extendweb/server/internal/number"

// action は、処理している1つの行動。
type action struct {
	side    int
	skill   Skill
	pre     State  // 行動の直前の状態。条件と倍率はこれで決める
	instant []Buff // この行動にだけ働くバフ
	hit     bool
}

// act は1人の行動を処理し、再行動が当たったかを返す。
func (e *engine) act(side int, sk Skill) bool {
	e.emit(Event{Type: EvAction, Side: side, Skill: sk.ID})
	e.fireSkill(AtBeforeAction, side, sk.ID)
	a := &action{side: side, skill: sk, pre: e.s.clone(), hit: true}

	me := &e.s.Sides[side]
	me.Used[sk.ID] = true
	if sk.CT > 0 {
		me.Locked[sk.ID] = sk.CT + 1
	}
	if sk.PowerBP > 0 {
		me.AttackUses++
		e.attack(a)
		if e.s.Over {
			return false
		}
	}
	e.apply(a, AtAfterAction, DoGrant)
	if sk.PowerBP == 0 {
		e.apply(a, AtOnSupport, DoGrant)
	}
	return e.rerun(a)
}

// attack は命中と運を抽選し、当たればダメージを与える。
func (e *engine) attack(a *action) {
	if a.hit = roll(e.rng, a.skill.HitBP); !a.hit {
		e.emit(Event{Type: EvMiss, Side: a.side, Skill: a.skill.ID})
		return
	}
	e.apply(a, AtOnAttack, DoGrant)
	r := e.cfg.Rules
	me, foe := &a.pre.Sides[a.side], &a.pre.Sides[1-a.side]
	lucky := roll(e.rng, r.LuckBaseBP+r.LuckStepBP*(count(me.Buffs, Luck)+count(a.instant, Luck)))
	dmg := damage(r, strike{
		Attack:  e.cfg.Sides[a.side].Attack,
		PowerBP: a.skill.PowerBP,
		Atk:     append(a.instant, me.Buffs...),
		Def:     foe.Buffs,
		Lucky:   lucky,
	})
	target := &e.s.Sides[1-a.side]
	target.HP = number.Add(target.HP, -dmg)
	target.HitThisTurn = true
	dead := target.HP == 0
	e.emit(Event{Type: EvHit, Side: a.side, Skill: a.skill.ID, Damage: dmg, Lucky: lucky, Final: dead})
	if dead {
		e.over(a.side)
	}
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
