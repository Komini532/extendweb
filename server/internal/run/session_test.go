package run

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
)

func testPlayer() Player {
	return Player{Level: 10, Skills: []string{"rising", "guard_break", "overdrive", "shield"}, Gear: []string{"watch", "wallet"}}
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// god は、どの敵も一撃で倒し、倒されない状態にする。
func god(s State) State {
	s.Attack, s.MaxHP, s.HP = 1_000_000_000, 1_000_000_000_000, 1_000_000_000_000
	return s
}

// at は、次のマスを node にした、3択の残っていない状態を作る。
func at(t *testing.T, c *content.Catalog, node Node) State {
	t.Helper()
	s := must[State](t)(Start(c, "meadow", testPlayer(), rand.New(rand.NewPCG(1, 1))))
	s.Phase, s.Offers, s.Pending = PhaseRoad, nil, nil
	s.Route = append([]Node{node}, s.Route...)
	return s
}

// win は、いまの戦闘に勝つまで通常攻撃を続ける。
func win(t *testing.T, c *content.Catalog, s State, rng battle.Rand) State {
	t.Helper()
	for s.Phase == PhaseBattle {
		var err error
		if s, _, err = Act(c, s, "attack", rng); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// step は、いまの場面で決まった選択を1つ行う。event は休憩と取引での選択。
func step(t *testing.T, c *content.Catalog, s State, rng battle.Rand, event map[string]string) State {
	t.Helper()
	ok := must[State](t)
	switch s.Phase {
	case PhasePick:
		return ok(Pick(c, s, 0, rng))
	case PhaseRoad:
		return ok(Advance(c, s, rng))
	case PhaseEvent:
		return ok(ChooseEvent(c, s, event[s.Event], rng))
	case PhaseBattle:
		return win(t, c, s, rng)
	case PhaseAltar:
		return ok(FireAltar(c, s, "overdrive", rng))
	}
	t.Fatalf("知らない場面: %q", s.Phase)
	return s
}

var thrifty = map[string]string{EventRest: OptHeal, EventDeal: OptDecline}
var greedy = map[string]string{EventRest: OptTrain, EventDeal: OptAccept}

func TestStart(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(1, 0))
	s := must[State](t)(Start(c, "meadow", testPlayer(), rng))
	eq(t, s.Attack, 118)
	eq(t, s.HP, 11800)
	eq(t, s.MaxHP, 11800)
	eq(t, s.Phase, PhasePick)
	eq(t, len(s.Offers), 3)
	eq(t, len(s.Pending), 2)
	eq(t, len(s.Route), 10)
}

func TestStartValidatesLoadout(t *testing.T) {
	c := loadCatalog(t)
	cases := []struct {
		name, venue string
		edit        func(p *Player)
	}{
		{"存在しない舞台", "nowhere", func(p *Player) {}},
		{"スキルが3つ", "meadow", func(p *Player) { p.Skills = p.Skills[:3] }},
		{"同じスキルが2つ", "meadow", func(p *Player) { p.Skills[1] = "rising" }},
		{"存在しないスキル", "meadow", func(p *Player) { p.Skills[1] = "zzz" }},
		{"通常攻撃を枠に入れる", "meadow", func(p *Player) { p.Skills[1] = "attack" }},
		{"敵専用のスキル", "meadow", func(p *Player) { p.Skills[1] = "rampage" }},
		{"同じ装備が2つ", "meadow", func(p *Player) { p.Gear[1] = "watch" }},
		{"装備が3つ", "meadow", func(p *Player) { p.Gear = append(p.Gear, "pot") }},
		{"存在しない装備", "meadow", func(p *Player) { p.Gear[1] = "zzz" }},
		{"レベル 0", "meadow", func(p *Player) { p.Level = 0 }},
		{"上限を超えるレベル", "meadow", func(p *Player) { p.Level = 31 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			tc.edit(&p)
			if _, err := Start(c, tc.venue, p, fixed(0)); err == nil {
				t.Error("誤りにならなかった")
			}
		})
	}
	p := testPlayer()
	p.Gear = nil // プロローグでは装備を付けない
	must[State](t)(Start(c, "meadow", p, fixed(0)))
}

func TestPickCounts(t *testing.T) {
	c := loadCatalog(t)
	for venue, want := range map[string][2]int{
		"meadow": {13, 15}, "field_watch": {9, 11}, "endless_queue": {10, 10}, "fickle_shortcut": {9, 11}, "three_bouts": {10, 10},
	} {
		lo, hi := 99, 0
		for seed := range uint64(200) {
			rng := rand.New(rand.NewPCG(seed, 0))
			s := god(must[State](t)(Start(c, venue, testPlayer(), rng)))
			event, picks := thrifty, 0
			if seed%2 == 1 {
				event = greedy
			}
			for s.Phase != PhaseDone {
				if s.Phase == PhasePick {
					picks++
					eq(t, len(s.Offers), 3)
				}
				s = step(t, c, s, rng, event)
			}
			eq(t, s.Outcome, Cleared)
			lo, hi = min(lo, picks), max(hi, picks)
		}
		if lo != want[0] || hi != want[1] {
			t.Errorf("%s の3択: %d〜%d 回, want %v", venue, lo, hi, want)
		}
	}
}

func TestAuraLevelsUp(t *testing.T) {
	c := loadCatalog(t)
	s := must[State](t)(Start(c, "endless_queue", testPlayer(), fixed(0)))
	for lv := 1; lv <= 3; lv++ {
		s.Offers, s.Phase = []string{"bee", "poppy", "thistle"}, PhasePick
		before := s
		s = must[State](t)(Pick(c, s, 0, fixed(0)))
		eq(t, s.Auras["bee"], lv)
		eq(t, before.Auras["bee"], lv-1) // 渡した状態は変わらない
	}
	for _, i := range []int{-1, 3} {
		s.Offers, s.Phase = []string{"bee", "poppy", "thistle"}, PhasePick
		_, err := Pick(c, s, i, fixed(0))
		eq(t, errors.Is(err, ErrChoice), true)
	}
}

func TestRest(t *testing.T) {
	c := loadCatalog(t)
	s := at(t, c, Node{Event: EventRest})
	s.HP = 1000
	s = must[State](t)(Advance(c, s, fixed(0)))
	eq(t, s.Phase, PhaseEvent)
	healed := must[State](t)(ChooseEvent(c, s, OptHeal, fixed(0)))
	eq(t, healed.HP, 4540)
	eq(t, healed.Phase, PhasePick)
	eq(t, len(healed.Pending), 0)
	trained := must[State](t)(ChooseEvent(c, s, OptTrain, fixed(0)))
	eq(t, trained.HP, 1000)
	eq(t, len(trained.Pending), 1)
	_, err := ChooseEvent(c, s, OptAccept, fixed(0))
	eq(t, errors.Is(err, ErrChoice), true)
}

func TestDealBoundary(t *testing.T) {
	c := loadCatalog(t)
	s := at(t, c, Node{Event: EventDeal})
	s.HP = 1770
	s = must[State](t)(Advance(c, s, fixed(0)))
	_, err := ChooseEvent(c, s, OptAccept, fixed(0))
	eq(t, errors.Is(err, ErrChoice), true)
	eq(t, errors.Is(err, ErrPhase), false)
	eq(t, must[State](t)(ChooseEvent(c, s, OptDecline, fixed(0))).HP, 1770)
	s.HP = 1771
	s = must[State](t)(ChooseEvent(c, s, OptAccept, fixed(0)))
	eq(t, s.HP, 1)
	eq(t, s.Phase, PhasePick)
	eq(t, len(s.Pending), 0)
}

// 取引は高いレアリティの割合、断れば通常の割合で3択を出す。
func TestDealUsesHighTable(t *testing.T) {
	c := loadCatalog(t)
	s := must[State](t)(Advance(c, at(t, c, Node{Event: EventDeal}), fixed(0)))
	// 重みの合計はどちらも 100。50 は、通常なら common、高い方なら rare になる
	eq(t, c.Auras[must[State](t)(ChooseEvent(c, s, OptDecline, fixed(50))).Offers[0]].Rarity, "common")
	eq(t, c.Auras[must[State](t)(ChooseEvent(c, s, OptAccept, fixed(50))).Offers[0]].Rarity, "rare")
}

func TestStory(t *testing.T) {
	c := loadCatalog(t)
	s := at(t, c, Node{Event: EventStory})
	s.HP = 11000
	s = must[State](t)(Advance(c, s, fixed(0)))
	eq(t, s.HP, 11800)
	eq(t, s.Phase, PhasePick)
	eq(t, len(s.Pending), 0)
}

func TestStrongUsesLastZako(t *testing.T) {
	c := loadCatalog(t)
	s := at(t, c, Node{Event: EventStrong})
	first := must[State](t)(Advance(c, s, fixed(0)))
	eq(t, first.Foe, content.Encounter{Enemy: "strong", HP: 600, Attack: 90})
	eq(t, first.Phase, PhaseBattle)

	s.Route = append([]Node{{Foe: content.Encounter{Enemy: "zako3", HP: 700, Attack: 110}}}, s.Route...)
	rng := rand.New(rand.NewPCG(1, 0))
	s = god(s)
	for s.Pos < 2 {
		s = step(t, c, s, rng, thrifty)
	}
	eq(t, s.Foe, content.Encounter{Enemy: "strong", HP: 1400, Attack: 110})
	s = win(t, c, s, rng)
	eq(t, s.Exp, 40)
	eq(t, s.Phase, PhasePick)
	eq(t, len(s.Pending), 1)
	eq(t, s.LastZako.Enemy, "zako3")
}

func TestExpKeptOnLoss(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(1, 0))
	s := god(at(t, c, Node{Foe: content.Encounter{Enemy: "zako1", HP: 300, Attack: 90}}))
	s.Route = append([]Node{s.Route[0]}, s.Route...)
	for s.Pos < 2 || s.Phase != PhaseRoad {
		s = step(t, c, s, rng, thrifty)
	}
	s.Attack, s.HP = 1, 1
	s.Route[2] = Node{Foe: content.Encounter{Enemy: "zako3", HP: 1_000_000, Attack: 1000}}
	for s.Phase != PhaseDone {
		s = step(t, c, s, rng, thrifty)
	}
	eq(t, s.Exp, 20)
	eq(t, s.Outcome, Lost)
	eq(t, s.HP, 0)
	eq(t, s.Shot == nil, true)
}

func TestHPCarriesOver(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(4, 0))
	s := at(t, c, Node{Foe: content.Encounter{Enemy: "zako1", HP: 300, Attack: 90}})
	s.HP = 9000
	s = must[State](t)(Advance(c, s, rng))
	eq(t, s.Battle.Sides[0].HP, 9000)
	s = win(t, c, s, rng)
	if s.HP >= 9000 || s.HP <= 0 { // 財布で必ず減る
		t.Errorf("戦闘の後の HP: %d", s.HP)
	}
	hp := s.HP
	s.Phase, s.Pending, s.Offers = PhaseRoad, nil, nil
	s.Route[1] = s.Route[0]
	s = must[State](t)(Advance(c, s, rng))
	eq(t, s.Battle.Sides[0].HP, hp)
}

func TestAltarAfterBoss(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(5, 0))
	s := god(must[State](t)(Start(c, "meadow", testPlayer(), rng)))
	for s.Pos < len(s.Route) || s.Phase != PhaseBattle {
		s = step(t, c, s, rng, thrifty)
	}
	exp := s.Exp
	s = win(t, c, s, rng)
	eq(t, s.Exp, exp+100)
	eq(t, s.Phase, PhasePick)
	eq(t, len(s.Pending), 0)
	s = step(t, c, s, rng, thrifty)
	eq(t, s.Phase, PhaseAltar)
	_, err := FireAltar(c, s, "shield", rng)
	eq(t, errors.Is(err, battle.ErrAction), true)
	s = must[State](t)(FireAltar(c, s, "overdrive", rng))
	eq(t, s.Phase, PhaseDone)
	eq(t, s.Outcome, Cleared)
	eq(t, s.Best >= s.Shot.Damage && s.Shot.Damage > 0, true)
}

func TestStageHasNoAltar(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(6, 0))
	s := god(must[State](t)(Start(c, "field_watch", testPlayer(), rng)))
	for s.Phase != PhaseDone {
		if s.Phase == PhaseAltar {
			t.Fatal("ステージに祭壇がある")
		}
		s = step(t, c, s, rng, thrifty)
	}
	eq(t, s.Outcome, Cleared)
	eq(t, s.Shot == nil, true)
	eq(t, s.Foe.Enemy, "boss")
}

func TestBestCountsOwnHitsOnly(t *testing.T) {
	c := loadCatalog(t)
	s := at(t, c, Node{Foe: content.Encounter{Enemy: "zako1", HP: 1_000_000, Attack: 50_000}})
	s.HP, s.MaxHP = 1_000_000_000, 1_000_000_000
	s = must[State](t)(Advance(c, s, fixed(0)))
	var best int64
	for range 5 {
		var ev []battle.Event
		var err error
		if s, ev, err = Act(c, s, "attack", fixed(9999)); err != nil {
			t.Fatal(err)
		}
		for _, e := range ev {
			if e.Type == battle.EvHit && e.Side == 0 {
				best = max(best, e.Damage)
			}
		}
	}
	eq(t, s.Best, best)
	eq(t, best < 50_000, true)
}

func TestAbandon(t *testing.T) {
	c := loadCatalog(t)
	rng := rand.New(rand.NewPCG(7, 0))
	s := god(must[State](t)(Start(c, "meadow", testPlayer(), rng)))
	for s.Exp < 20 {
		s = step(t, c, s, rng, thrifty)
	}
	a := Abandon(s)
	eq(t, a.Outcome, Abandoned)
	eq(t, a.Phase, PhaseDone)
	eq(t, a.Exp, s.Exp)
	eq(t, a.Best, s.Best)
	eq(t, len(a.Auras), 0)
	eq(t, len(s.Auras) > 0, true)

	s.Phase, s.Outcome = PhaseDone, Cleared
	eq(t, Abandon(s).Outcome, Cleared)
}

func TestPhaseGuards(t *testing.T) {
	c := loadCatalog(t)
	base := at(t, c, Node{Event: EventRest})
	fight := must[State](t)(Advance(c, at(t, c, Node{Event: EventStrong}), fixed(0)))
	ops := map[Phase]func(s State) (State, error){
		PhasePick:   func(s State) (State, error) { return Pick(c, s, 0, fixed(0)) },
		PhaseRoad:   func(s State) (State, error) { return Advance(c, s, fixed(0)) },
		PhaseEvent:  func(s State) (State, error) { return ChooseEvent(c, s, OptHeal, fixed(0)) },
		PhaseBattle: func(s State) (State, error) { s, _, err := Act(c, s, "attack", fixed(0)); return s, err },
		PhaseAltar:  func(s State) (State, error) { return FireAltar(c, s, "attack", fixed(0)) },
	}
	for _, phase := range []Phase{PhasePick, PhaseRoad, PhaseEvent, PhaseBattle, PhaseAltar, PhaseDone} {
		for op, f := range ops {
			if op == phase {
				continue
			}
			s := base
			if phase == PhaseBattle {
				s = fight
			}
			s.Phase = phase
			got, err := f(s)
			if !errors.Is(err, ErrPhase) || !reflect.DeepEqual(got, s) {
				t.Errorf("場面 %s で操作 %s: %v", phase, op, err)
			}
		}
	}
	_, _, err := Act(c, fight, "zzz", fixed(0))
	eq(t, errors.Is(err, battle.ErrAction), true)
}

// 連打が再行動に当たり続けても、1回の呼び出しで自分の番まで進む。
func TestEnemyRerunsWithoutWaiting(t *testing.T) {
	c := loadCatalog(t)
	longest := 0
	for seed := range uint64(200) {
		rng := rand.New(rand.NewPCG(seed, 0))
		s := at(t, c, Node{Foe: content.Encounter{Enemy: "zako6", HP: 1_000_000, Attack: 1}})
		s = must[State](t)(Advance(c, s, rng))
		next, ev, err := Act(c, s, "attack", rng)
		if err != nil {
			t.Fatal(err)
		}
		eq(t, next.Battle.Awaiting[0], true)
		eq(t, next.Battle.Turn, 2)
		n := 0
		for _, e := range ev {
			if e.Type == battle.EvAction && e.Side == 1 {
				n++
			}
		}
		longest = max(longest, n)
	}
	eq(t, longest >= 3, true)
}

// 自分だけの再行動の間、敵の選んだ行動は変わらない。
func TestEnemyKeepsChoiceDuringRerun(t *testing.T) {
	c := loadCatalog(t)
	seen := 0
	for seed := range uint64(300) {
		rng := rand.New(rand.NewPCG(seed, 0))
		s := at(t, c, Node{Foe: content.Encounter{Enemy: "zako5", HP: 1_000_000, Attack: 1}})
		s = must[State](t)(Advance(c, s, rng))
		s, _, err := Act(c, s, "rising", rng)
		if err != nil {
			t.Fatal(err)
		}
		if s.Battle.Step != 2 || len(s.Battle.Queued) == 0 {
			continue
		}
		seen++
		chosen := s.Battle.Queued[0].Skill
		_, ev, err := Act(c, s, "attack", rng)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ev {
			if e.Type == battle.EvAction && e.Side == 1 {
				eq(t, e.Skill, chosen)
				break
			}
		}
	}
	eq(t, seen > 10, true)
}

func TestResumeFromJSON(t *testing.T) {
	c := loadCatalog(t)
	src := rand.NewChaCha8([32]byte{9})
	rng := rand.New(src)
	s := must[State](t)(Start(c, "meadow", testPlayer(), rng))
	s.MaxHP, s.HP = 100_000, 100_000
	advance := func(s State, rng battle.Rand) State {
		if s.Phase == PhaseBattle {
			s, _, err := Act(c, s, battle.Usable(must[*battle.Config](t)(BattleConfig(c, &s)), s.Battle, 0)[0], rng)
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
		return step(t, c, s, rng, greedy)
	}
	for s.Exp < 30 || s.Phase != PhaseBattle || s.Battle.Turn < 2 {
		s = advance(s, rng)
	}
	saved := must[[]byte](t)(json.Marshal(s))
	savedRng := must[[]byte](t)(src.MarshalBinary())

	var back State
	if err := json.Unmarshal(saved, &back); err != nil {
		t.Fatal(err)
	}
	src2 := new(rand.ChaCha8)
	if err := src2.UnmarshalBinary(savedRng); err != nil {
		t.Fatal(err)
	}
	rng2 := rand.New(src2)
	for s.Phase != PhaseDone {
		s, back = advance(s, rng), advance(back, rng2)
	}
	eq(t, reflect.DeepEqual(s, back), true)
}
