package battle

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ErrAction は、いま選べない行動を渡されたことを表す。
var ErrAction = errors.New("battle: 選べない行動")

// Start は戦闘を始め、両者が1ターン目の行動を選ぶ状態にする。
func Start(cfg *Config, rng Rand) (State, []Event) {
	s := State{Turn: 1, Step: 1, FirstLead: rng.IntN(2)}
	for side := range s.Sides {
		s.Sides[side] = newFighter(cfg.Sides[side])
	}
	e := &engine{cfg: cfg, s: &s, rng: rng}
	e.battleStart()
	s.Awaiting = [2]bool{true, true}
	return s, e.ev
}

func newFighter(sp Spec) Fighter {
	f := Fighter{HP: sp.HP, Locked: map[string]int{}, Used: map[string]bool{}}
	for _, sk := range sp.Skills {
		if sk.ICT > 0 {
			f.Locked[sk.ID] = sk.ICT
		}
	}
	return f
}

// Resolve は選ばれた行動を処理する。番でない側の行動は空文字にする。
// 再行動が当たるとその場で止まり、その側だけが次の行動を選ぶ状態で返る。
// 渡された状態は書き換えない。
func Resolve(cfg *Config, s State, actions [2]string, rng Rand) (State, []Event, error) {
	if err := check(cfg, &s, actions); err != nil {
		return s, nil, err
	}
	next := s.clone()
	e := &engine{cfg: cfg, s: &next, rng: rng}
	e.enqueue(actions)
	e.run()
	return next, e.ev, nil
}

func check(cfg *Config, s *State, actions [2]string) error {
	if s.Over {
		return fmt.Errorf("%w: 決着が付いている", ErrAction)
	}
	for side, id := range actions {
		if !s.Awaiting[side] {
			if id != "" {
				return fmt.Errorf("%w: 側 %d の番ではない", ErrAction, side)
			}
			continue
		}
		if !slices.Contains(Usable(cfg, s, side), id) {
			return fmt.Errorf("%w: %q は使えない", ErrAction, id)
		}
	}
	return nil
}

// Lead は、このターンに先に動く側。
func Lead(s *State) int { return (s.FirstLead + s.Turn - 1) % 2 }

// FoeToAct は、side がこれから選ぶ行動の後に、相手がこのターンの行動をするかを返す。
func FoeToAct(s *State, side int) bool {
	if s.Awaiting[1-side] {
		return Lead(s) == side
	}
	return slices.ContainsFunc(s.Queued, func(q Queued) bool { return q.Side != side })
}

// Usable は、いま使えるスキルのIDを構成の並び順で返す。
func Usable(cfg *Config, s *State, side int) []string {
	var ids []string
	for _, sk := range cfg.Sides[side].Skills {
		if s.Sides[side].Locked[sk.ID] == 0 {
			ids = append(ids, sk.ID)
		}
	}
	return ids
}

func (s State) clone() State {
	s.Queued = slices.Clone(s.Queued)
	for i := range s.Sides {
		f := &s.Sides[i]
		f.Buffs = slices.Clone(f.Buffs)
		f.Locked = maps.Clone(f.Locked)
		f.Used = maps.Clone(f.Used)
	}
	return s
}

// engine は、写した状態を書き換えながら処理を進める。
type engine struct {
	cfg *Config
	s   *State
	rng Rand
	ev  []Event
}

func (e *engine) emit(ev Event) { e.ev = append(e.ev, ev) }

func (e *engine) battleStart() {
	for side := range e.s.Sides {
		e.fire(AtBattleStart, side)
	}
	e.turnStart()
}

func (e *engine) turnStart() {
	e.emit(Event{Type: EvTurn, Side: Lead(e.s), Count: e.s.Turn})
	for side := range e.s.Sides {
		e.fire(AtTurnStart, side)
	}
}

// enqueue は、選ばれた行動を起きる順に並べる。再行動で選んだ行動は、必ず先頭で起きる。
func (e *engine) enqueue(actions [2]string) {
	s := e.s
	if s.Awaiting[0] && s.Awaiting[1] {
		first := Lead(s)
		if e.skill(first, actions[first]).ActsLast && !e.skill(1-first, actions[1-first]).ActsLast {
			first = 1 - first
		}
		s.Queued = []Queued{{first, actions[first]}, {1 - first, actions[1-first]}}
	} else {
		side := 0
		if s.Awaiting[1] {
			side = 1
		}
		s.Queued = slices.Insert(s.Queued, 0, Queued{side, actions[side]})
	}
	s.Awaiting = [2]bool{}
}

func (e *engine) run() {
	s := e.s
	for len(s.Queued) > 0 {
		q := s.Queued[0]
		s.Queued = s.Queued[1:]
		again := e.act(q.Side, e.skill(q.Side, q.Skill))
		if s.Over {
			return
		}
		if again {
			s.Step++
			s.Awaiting[q.Side] = true
			return
		}
	}
	e.endTurn()
}

func (e *engine) endTurn() {
	s := e.s
	for side := range s.Sides {
		e.fire(AtTurnEnd, side)
	}
	for i := range s.Sides {
		f := &s.Sides[i]
		f.Buffs = slices.DeleteFunc(f.Buffs, func(b Buff) bool { return b.Turns == 1 })
		for j := range f.Buffs {
			if f.Buffs[j].Turns > 0 {
				f.Buffs[j].Turns--
			}
		}
		for id, n := range f.Locked {
			if n <= 1 {
				delete(f.Locked, id)
			} else {
				f.Locked[id] = n - 1
			}
		}
		f.HitThisTurn = false
	}
	s.Turn++
	s.Step = 1
	e.turnStart()
	s.Awaiting = [2]bool{true, true}
}

func (e *engine) over(winner int) {
	s := e.s
	s.Over, s.Winner, s.Queued = true, winner, nil
	e.fire(AtBattleEnd, winner)
	e.emit(Event{Type: EvOver, Side: winner})
}

func (e *engine) skill(side int, id string) Skill {
	skills := e.cfg.Sides[side].Skills
	return skills[slices.IndexFunc(skills, func(sk Skill) bool { return sk.ID == id })]
}
