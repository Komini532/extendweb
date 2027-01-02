package sim

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/run"
)

// MaxTurns は、自動対戦を打ち切るターン数。ゲームの規則には上限がない。
const MaxTurns = 200

// Undecided は、打ち切った戦闘の結末。
const Undecided = "undecided"

// GearTally は、装力の個数が2以上だった攻撃を数える。[0] は自分の攻撃、[1] は自分が受けた攻撃。
type GearTally struct{ On, Hits [2]int }

func (g *GearTally) count(ev []battle.Event, side int) {
	for _, e := range ev {
		if e.Type != battle.EvHit {
			continue
		}
		i := 0
		if e.Side != side {
			i = 1
		}
		g.Hits[i]++
		if e.Gear[i] >= 2 {
			g.On[i]++
		}
	}
}

func (g *GearTally) add(o GearTally) {
	for i := range g.On {
		g.On[i] += o.On[i]
		g.Hits[i] += o.Hits[i]
	}
}

// Result は1セッションの結果。
type Result struct {
	Outcome    string // run の結末か Undecided
	Exp        int
	Best, Shot int64          // 最高の一撃（祭壇を含む）、祭壇の一発
	Hit        int64          // 戦闘の中での最高の一撃
	Used       map[string]int // スキルごとの使用回数
	Turns      []int          // 戦闘ごとのターン数
	HPLeft     int64
	LostTo     string // 負けた敵か、決着のつかなかった敵
	Gear       GearTally
}

// newRand は、実行の番号ごとに独立した乱数を作る。
func newRand(seed, i uint64) *rand.Rand {
	var b [32]byte
	binary.LittleEndian.PutUint64(b[0:], seed)
	binary.LittleEndian.PutUint64(b[8:], i)
	return rand.New(rand.NewChaCha8(b))
}

// parallel は f(0)〜f(n-1) を並列に呼ぶ。
func parallel(n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				f(i)
			}
		})
	}
	wg.Wait()
}

// RunMany は、同じ条件のセッションを n 回行う。結果は並列数によらない。
func RunMany(c *content.Catalog, venue string, level int, p Policy, n int, seed uint64) []Result {
	out := make([]Result, n)
	parallel(n, func(i int) { out[i] = session(c, venue, level, p, newRand(seed, uint64(i))) })
	return out
}

// session は1セッションを最後まで行う。方針が規則に合わない選択をしたら、プログラムの誤りなので止める。
func session(c *content.Catalog, venue string, level int, p Policy, rng *rand.Rand) Result {
	player := p.Loadout(c, rng)
	player.Level = level
	s, err := run.Start(c, venue, player, rng)
	r := Result{Used: map[string]int{}}
	for err == nil && s.Phase != run.PhaseDone {
		switch s.Phase {
		case run.PhasePick:
			s, err = run.Pick(c, s, p.PickAura(c, &s, rng), rng)
		case run.PhaseRoad:
			s, err = run.Advance(c, s, rng)
		case run.PhaseEvent:
			s, err = run.ChooseEvent(c, s, p.Event(c, &s, rng), rng)
		case run.PhaseAltar:
			s, err = run.FireAltar(c, s, p.Altar(c, &s, rng), rng)
		case run.PhaseBattle:
			var cfg *battle.Config
			if cfg, err = run.BattleConfig(c, &s); err != nil {
				break
			}
			var ev []battle.Event
			s, ev, err = run.Act(c, s, p.Battle(cfg, s.Battle, 0, rng), rng)
			if err != nil {
				break
			}
			r.Gear.count(ev, 0)
			for _, e := range ev {
				if e.Type == battle.EvAction && e.Side == 0 {
					r.Used[e.Skill]++
				}
			}
			r.Hit = s.Best
			if s.Battle.Over {
				r.Turns = append(r.Turns, s.Battle.Turn)
			} else if s.Battle.Turn > MaxTurns {
				r.Turns = append(r.Turns, MaxTurns)
				r.LostTo = s.Foe.Enemy
				s = run.Abandon(s)
				r.Outcome = Undecided
			}
		}
	}
	if err != nil {
		panic(fmt.Sprintf("自動で遊ぶ方針の誤り: %v", err))
	}
	if r.Outcome == "" {
		r.Outcome = s.Outcome
	}
	if r.Outcome == run.Lost {
		r.LostTo = s.Foe.Enemy
	}
	r.Exp, r.Best, r.HPLeft = s.Exp, s.Best, s.HP
	if s.Shot != nil {
		r.Shot = s.Shot.Damage
	}
	return r
}

// DuelResult は対戦の集計。Gear は側0のもの。
type DuelResult struct {
	Wins      [2]int
	Undecided int
	Turns     []int
	Gear      GearTally
}

// Duel は、Lv.1、オーラなしの対戦を n 回行う。
func Duel(c *content.Catalog, a, b run.Player, pa, pb Policy, n int, seed uint64) DuelResult {
	a.Level, b.Level = 1, 1
	cfg := &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{run.PlayerSpec(c, a), run.PlayerSpec(c, b)}}
	policies := [2]Policy{pa, pb}
	winner := make([]int, n)
	tally := make([]GearTally, n)
	d := DuelResult{Turns: make([]int, n)}
	parallel(n, func(i int) {
		rng := newRand(seed, uint64(i))
		s, _ := battle.Start(cfg, rng)
		for !s.Over && s.Turn <= MaxTurns {
			var actions [2]string
			for side := range actions {
				if s.Awaiting[side] {
					actions[side] = policies[side].Battle(cfg, &s, side, rng)
				}
			}
			next, ev, err := battle.Resolve(cfg, s, actions, rng)
			if err != nil {
				panic(fmt.Sprintf("自動で遊ぶ方針の誤り: %v", err))
			}
			tally[i].count(ev, 0)
			s = next
		}
		winner[i], d.Turns[i] = -1, min(s.Turn, MaxTurns)
		if s.Over {
			winner[i] = s.Winner
		}
	})
	for i, w := range winner {
		if w < 0 {
			d.Undecided++
		} else {
			d.Wins[w]++
		}
		d.Gear.add(tally[i])
	}
	return d
}

// Percentile は、小さい方から p% の位置の値。空なら 0。
func Percentile(v []int64, p int) int64 { return permille(v, p*10) }

func permille(v []int64, p int) int64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(v))
	i := (len(s)*p + 999) / 1000
	return s[max(i, 1)-1]
}
