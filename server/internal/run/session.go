package run

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/number"
)

// Phase は、次に何をする場面か。
type Phase string

const (
	PhasePick   Phase = "pick"   // 3択から選ぶ
	PhaseRoad   Phase = "road"   // 次のマスへ進む
	PhaseEvent  Phase = "event"  // 出来事の選択肢から選ぶ
	PhaseBattle Phase = "battle" // 戦闘の行動を選ぶ
	PhaseAltar  Phase = "altar"  // 祭壇に放つスキルを選ぶ
	PhaseDone   Phase = "done"
)

// 結末。
const (
	Cleared   = "cleared"
	Lost      = "lost"
	Abandoned = "abandoned"
)

// 出来事の選択肢。
const (
	OptHeal    = "heal"    // 休憩: 回復して3択を1回
	OptTrain   = "train"   // 休憩: 3択を2回
	OptAccept  = "accept"  // 取引に応じる
	OptDecline = "decline" // 取引を断る
)

// 構成の枠の数。
const (
	SkillSlots = 4
	GearSlots  = 2
)

var (
	// ErrPhase は、いまの場面でできない操作を表す。
	ErrPhase = errors.New("run: いまはできない操作")
	// ErrChoice は、選べない選択肢を表す。
	ErrChoice = errors.New("run: 選べない選択肢")
	// ErrLoadout は、規則に合わない構成を表す。
	ErrLoadout = errors.New("run: 規則に合わない構成")
)

// Player は出発する人のレベルと構成。Skills に通常攻撃は含めない。
type Player struct {
	Level  int
	Skills []string
	Gear   []string
}

// State はセッションの状態。JSON で保存して戻せる。
type State struct {
	Venue             string
	Player            Player
	Attack, MaxHP, HP int64
	Auras             map[string]int // ID → Lv
	Route             []Node
	Pos               int // 次に進むマス
	Phase             Phase
	Offers            []string
	Pending           []string // これから出す3択の、割合の名前
	Event             string
	Foe               content.Encounter
	LastZako          content.Encounter
	Battle            *battle.State
	Exp               int
	Best              int64 // 最高の一撃。祭壇を含む
	Shot              *battle.Shot
	Outcome           string
}

// Start はセッションを始め、出発時の3択を出す。
func Start(c *content.Catalog, venue string, p Player, rng battle.Rand) (State, error) {
	v, ok := c.Venues[venue]
	if !ok {
		return State{}, fmt.Errorf("run: 存在しない舞台 %q", venue)
	}
	if err := checkPlayer(c, p); err != nil {
		return State{}, err
	}
	s := State{
		Venue: venue, Player: p,
		Attack: Base(c.Rules.Level, p.Level), MaxHP: MaxHP(c.Rules.Level, p.Level),
		Auras: map[string]int{}, Route: BuildRoute(v, rng),
		Pending: slices.Repeat([]string{v.Table}, v.Departure),
	}
	s.HP = s.MaxHP
	s.proceed(c, rng)
	return s, nil
}

func checkPlayer(c *content.Catalog, p Player) error {
	if p.Level < 1 || p.Level > c.Rules.Level.Cap {
		return fmt.Errorf("%w: レベル %d", ErrLoadout, p.Level)
	}
	if len(p.Skills) != SkillSlots || len(p.Gear) > GearSlots {
		return fmt.Errorf("%w: スキル %d 個、装備 %d 個", ErrLoadout, len(p.Skills), len(p.Gear))
	}
	for i, id := range p.Skills {
		sk, ok := c.Skills[id]
		if !ok || id == content.AttackSkill || sk.Tag == content.TagEnemy || slices.Contains(p.Skills[:i], id) {
			return fmt.Errorf("%w: スキル %q", ErrLoadout, id)
		}
	}
	for i, id := range p.Gear {
		if _, ok := c.Equipment[id]; !ok || slices.Contains(p.Gear[:i], id) {
			return fmt.Errorf("%w: 装備 %q", ErrLoadout, id)
		}
	}
	return nil
}

func (s *State) expect(p Phase) error {
	if s.Phase != p {
		return fmt.Errorf("%w: 場面 %q", ErrPhase, s.Phase)
	}
	return nil
}

// proceed は、残りの3択があれば出し、なければ次の場面へ移す。
func (s *State) proceed(c *content.Catalog, rng battle.Rand) {
	v := c.Venues[s.Venue]
	s.Offers = nil
	switch {
	case len(s.Pending) > 0:
		s.Offers = Offer(c, v, s.Pending[0], s.Auras, rng)
		s.Pending = s.Pending[1:]
		s.Phase = PhasePick
	case s.Pos < len(s.Route):
		s.Phase = PhaseRoad
	default: // 最後の敵の後。祭壇のない舞台は、ここに来る前に終わる
		s.Phase = PhaseAltar
	}
}

func (s *State) finish(outcome string) {
	s.Phase, s.Outcome, s.Offers, s.Pending = PhaseDone, outcome, nil, nil
}

// Pick は3択から1つを選ぶ。同じオーラを重ねると Lv が上がる。
func Pick(c *content.Catalog, s State, index int, rng battle.Rand) (State, error) {
	if err := s.expect(PhasePick); err != nil {
		return s, err
	}
	if index < 0 || index >= len(s.Offers) {
		return s, fmt.Errorf("%w: %d 番目", ErrChoice, index)
	}
	s.Auras = maps.Clone(s.Auras)
	s.Auras[s.Offers[index]]++
	s.proceed(c, rng)
	return s, nil
}

// Advance は次のマスへ進む。
func Advance(c *content.Catalog, s State, rng battle.Rand) (State, error) {
	if err := s.expect(PhaseRoad); err != nil {
		return s, err
	}
	node := s.Route[s.Pos]
	s.Pos++
	s.Event = node.Event
	v, ev := c.Venues[s.Venue], c.Rules.Events
	switch node.Event {
	case "":
		return s, s.fight(c, node.Foe, rng)
	case EventStrong:
		base := s.LastZako
		if base.Enemy == "" {
			base = firstZako(c, v)
		}
		hp := number.New(base.HP).Mul(ev.StrongHPTimes, 1).Floor()
		return s, s.fight(c, content.Encounter{Enemy: v.Strong, HP: hp, Attack: base.Attack}, rng)
	case EventStory:
		s.heal(ev.StoryHealBP)
		s.Pending = []string{v.Table}
		s.proceed(c, rng)
	default:
		s.Phase = PhaseEvent
	}
	return s, nil
}

// firstZako は、その舞台で最初に出るザコ。ザコがいなければ最初の敵。
func firstZako(c *content.Catalog, v content.Venue) content.Encounter {
	for _, enc := range v.Route {
		if c.Enemies[enc.Enemy].Rank == content.RankZako {
			return enc
		}
	}
	return v.Route[0]
}

func (s *State) heal(bp int64) {
	s.HP = min(number.Add(s.HP, number.Portion(s.MaxHP, bp)), s.MaxHP)
}

func (s *State) fight(c *content.Catalog, foe content.Encounter, rng battle.Rand) error {
	s.Foe = foe
	cfg, err := BattleConfig(c, s)
	if err != nil {
		return err
	}
	b, _ := battle.Start(cfg, rng)
	s.Battle, s.Phase = &b, PhaseBattle
	return nil
}

// ChooseEvent は、休憩と取引の選択肢から選ぶ。
func ChooseEvent(c *content.Catalog, s State, option string, rng battle.Rand) (State, error) {
	if err := s.expect(PhaseEvent); err != nil {
		return s, err
	}
	table, ev := c.Venues[s.Venue].Table, c.Rules.Events
	switch s.Event + "/" + option {
	case EventRest + "/" + OptHeal:
		s.heal(ev.RestHealBP)
		s.Pending = []string{table}
	case EventRest + "/" + OptTrain:
		s.Pending = []string{table, table}
	case EventDeal + "/" + OptAccept:
		cost := number.Portion(s.MaxHP, ev.DealCostBP)
		if s.HP <= cost {
			return s, fmt.Errorf("%w: HP が足りない", ErrChoice)
		}
		s.HP -= cost
		s.Pending = []string{content.TableHigh}
	case EventDeal + "/" + OptDecline:
		s.Pending = []string{table}
	default:
		return s, fmt.Errorf("%w: %q", ErrChoice, option)
	}
	s.proceed(c, rng)
	return s, nil
}

// BattleConfig は、いまの相手との戦闘の設定を作る。自分が側0、敵が側1。
func BattleConfig(c *content.Catalog, s *State) (*battle.Config, error) {
	if _, ok := c.Enemies[s.Foe.Enemy]; !ok {
		return nil, fmt.Errorf("run: 存在しない敵 %q", s.Foe.Enemy)
	}
	return &battle.Config{Rules: c.Rules.Battle, Sides: [2]battle.Spec{s.spec(c), enemySpec(c, s.Foe)}}, nil
}

// spec は、いまの HP とオーラを持つ自分の設定。
func (s *State) spec(c *content.Catalog) battle.Spec {
	sp := PlayerSpec(c, s.Player)
	sp.Attack, sp.MaxHP, sp.HP = s.Attack, s.MaxHP, s.HP
	for _, id := range slices.Sorted(maps.Keys(s.Auras)) {
		sp.Blessings = append(sp.Blessings, c.Auras[id].Levels[s.Auras[id]-1].Effects...)
	}
	return sp
}

// PlayerSpec は、オーラのない満タンの HP での設定。通常攻撃を先頭に加える。
func PlayerSpec(c *content.Catalog, p Player) battle.Spec {
	l := c.Rules.Level
	sp := battle.Spec{
		Attack: Base(l, p.Level), MaxHP: MaxHP(l, p.Level), HP: MaxHP(l, p.Level),
		Skills: []battle.Skill{c.Skills[content.AttackSkill].Skill},
	}
	for _, id := range p.Skills {
		sp.Skills = append(sp.Skills, c.Skills[id].Skill)
	}
	for _, id := range p.Gear {
		sp.Gear = append(sp.Gear, c.Equipment[id].Effects...)
	}
	return sp
}

// Act は自分の行動を処理し、次に自分が選ぶ番か、決着まで進める。敵の行動は癖に従って選ぶ。
func Act(c *content.Catalog, s State, skillID string, rng battle.Rand) (State, []battle.Event, error) {
	if err := s.expect(PhaseBattle); err != nil {
		return s, nil, err
	}
	cfg, err := BattleConfig(c, &s)
	if err != nil {
		return s, nil, err
	}
	enemy := c.Enemies[s.Foe.Enemy]
	b, mine := *s.Battle, skillID
	var all []battle.Event
	for {
		actions := [2]string{mine, ""}
		if b.Awaiting[1] && !b.Over {
			actions[1] = Choose(cfg, &b, 1, enemy.Habit, c.Rules.HabitBP, rng)
		}
		next, ev, err := battle.Resolve(cfg, b, actions, rng)
		if err != nil {
			return s, nil, err
		}
		b, mine, all = next, "", append(all, ev...)
		if b.Over || b.Awaiting[0] {
			break
		}
	}
	for _, e := range all {
		if e.Type == battle.EvHit && e.Side == 0 {
			s.Best = max(s.Best, e.Damage)
		}
	}
	s.Battle, s.HP = &b, b.Sides[0].HP
	if b.Over {
		s.settle(c, b.Winner == 0, enemy, rng)
	}
	return s, all, nil
}

// settle は戦闘の後始末をする。経験値は倒した時点で確定する。
func (s *State) settle(c *content.Catalog, won bool, enemy content.Enemy, rng battle.Rand) {
	if !won {
		s.finish(Lost)
		return
	}
	v := c.Venues[s.Venue]
	s.Exp += enemy.Exp
	if enemy.Rank == content.RankZako {
		s.LastZako = s.Foe
	}
	switch {
	case s.Pos == len(s.Route) && v.Altar == 0:
		s.finish(Cleared)
		return
	case s.Pos < len(s.Route) && enemy.Rank == content.RankStrong:
		s.Pending = []string{content.TableHigh, content.TableHigh}
	default:
		s.Pending = []string{v.Table}
	}
	s.proceed(c, rng)
}

// FireAltar は、祭壇に最後の一発を放って終える。
func FireAltar(c *content.Catalog, s State, skillID string, rng battle.Rand) (State, error) {
	if err := s.expect(PhaseAltar); err != nil {
		return s, err
	}
	shot, err := battle.Altar(c.Rules.Battle, s.spec(c), skillID, rng)
	if err != nil {
		return s, err
	}
	s.Shot, s.Best = &shot, max(s.Best, shot.Damage)
	s.finish(Cleared)
	return s, nil
}

// Abandon はセッションを放棄する。経験値と記録は残り、オーラは消える。
func Abandon(s State) State {
	if s.Phase == PhaseDone {
		return s
	}
	s.finish(Abandoned)
	s.Auras = map[string]int{}
	return s
}
