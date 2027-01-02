// Package battle は戦闘の処理を行う。
// 状態、両者の行動、乱数を受け取り、次の状態と出来事の一覧を返すだけで、
// 通信・DB・画面のことも、どちらがプレイヤーかも知らない。
package battle

// Kind はバフの種類。
type Kind string

const (
	AtkUp   Kind = "atk_up"
	AtkDown Kind = "atk_down"
	DefUp   Kind = "def_up"
	DefDown Kind = "def_down"
	Charge  Kind = "charge"
	Luck    Kind = "luck"
	Rerun   Kind = "rerun"
	Barrier Kind = "barrier"
)

// Kinds は全種類のバフ。
var Kinds = []Kind{AtkUp, AtkDown, DefUp, DefDown, Charge, Luck, Rerun, Barrier}

// Slot は倍率の枠。枠どうしは掛け合わせ、同じ枠の中では個数を足す。
type Slot string

const (
	Blessing Slot = "blessing" // 祝福。敵では特性と呼ぶ
	Might    Slot = "might"    // 地力
	Gear     Slot = "gear"     // 装力
)

// Buff は付与1回分のバフ。
type Buff struct {
	Kind   Kind
	Slot   Slot
	Count  int
	Turns  int   // 残りターン。0 は戦闘中ずっと
	Amount int64 // バリアの残量
}

// Cond は、書かれた欄をすべて満たすと真になる条件。ゼロ値の欄は見ない。
type Cond struct {
	TurnMod         int   `toml:"turn_mod"` // TurnRem と組で使う
	TurnRem         []int `toml:"turn_rem"`
	TurnMax         int   `toml:"turn_max"`  // このターンまで
	HPMinBP         int64 `toml:"hp_min_bp"` // 割合がこれ以上
	HPMaxBP         int64 `toml:"hp_max_bp"` // 割合がこれ以下
	SelfHas         Kind  `toml:"self_has"`
	FoeHas          Kind  `toml:"foe_has"`
	FoeLacks        Kind  `toml:"foe_lacks"`
	FoeUnfavorable  bool  `toml:"foe_unfavorable"` // 相手に不利なバフがある
	HitThisTurn     bool  `toml:"hit_this_turn"`   // このターンに攻撃を受けた
	BuffKindsOdd    bool  `toml:"buff_kinds_odd"`
	HPHundredsEven  bool  `toml:"hp_hundreds_even"`
	SkillUnused     bool  `toml:"skill_unused"`      // この戦闘でまだ使っていないスキル
	LockedSkillsMin int   `toml:"locked_skills_min"` // CT か ICT で使えないスキルの数
	HPRatioBelowFoe bool  `toml:"hp_ratio_below_foe"`
}

// 効果が働く時期。
const (
	AtBattleStart  = "battle_start"
	AtTurnStart    = "turn_start"
	AtBeforeAction = "before_action"
	AtOnAttack     = "on_attack" // この攻撃時
	AtAfterAction  = "after_action"
	AtOnSupport    = "on_support" // 攻撃しないスキルを使ったとき
	AtOnStruck     = "on_struck"  // 攻撃を受けたとき
	AtLethal       = "lethal"     // 致命的なダメージを受けたとき
	AtTurnEnd      = "turn_end"
	AtBattleEnd    = "battle_end"
	AtPassive      = "passive"
)

// 効果の種類。
const (
	DoGrant     = "grant"
	DoModifier  = "modifier" // 装備の常時効果
	DoDispel    = "dispel"
	DoHeal      = "heal"
	DoLoseHP    = "lose_hp"
	DoLifesteal = "lifesteal"
	DoReflect   = "reflect"
	DoBarrier   = "barrier"
	DoExtend    = "extend"
	DoEndure    = "endure"
	DoReroll    = "reroll"
)

// Ats と Dos は、定義ファイルの検査に使う一覧。
var (
	Ats = []string{AtBattleStart, AtTurnStart, AtBeforeAction, AtOnAttack, AtAfterAction, AtOnSupport,
		AtOnStruck, AtLethal, AtTurnEnd, AtBattleEnd, AtPassive}
	Dos = []string{DoGrant, DoModifier, DoDispel, DoHeal, DoLoseHP, DoLifesteal, DoReflect, DoBarrier,
		DoExtend, DoEndure, DoReroll}
	Scales = []string{"", ScaleTurn, ScaleAttackUses}
)

const (
	ScaleTurn       = "turn"
	ScaleAttackUses = "attack_uses"
)

// Effect は、スキル・装備・オーラ・特性に共通の効果。
type Effect struct {
	At      string `toml:"at"`
	Do      string `toml:"do"`
	When    Cond   `toml:"when"`
	Chance  int    `toml:"chance_bp"` // 0 は必ず
	Foe     bool   `toml:"foe"`       // 相手に働く
	Kind    Kind   `toml:"kind"`
	Count   int    `toml:"count"`
	Turns   int    `toml:"turns"`
	Instant bool   `toml:"instant"` // 即時
	Lasting bool   `toml:"lasting"` // 戦闘中永続
	Scale   string `toml:"scale"`   // Count の代わりに、この値を Cap まで使う
	Cap     int    `toml:"cap"`
	BP      int64  `toml:"bp"`       // heal, lose_hp, lifesteal, reflect, barrier の割合
	AgainBP int    `toml:"again_bp"` // endure の2回目以降の確率
	Always  bool   `toml:"always"`   // reroll で確率を 100% にする
}

// Skill は戦闘で使う部分だけのスキル。名前や想定タグは持たない。
type Skill struct {
	ID       string   `toml:"id"`
	PowerBP  int64    `toml:"power_bp"` // 0 は攻撃しない
	HitBP    int      `toml:"hit_bp"`
	CT       int      `toml:"ct"`
	ICT      int      `toml:"ict"`
	ActsLast bool     `toml:"acts_last"`
	Effects  []Effect `toml:"effects"`
}

// Spec は、戦う前の一人分の設定。
type Spec struct {
	Attack, MaxHP, HP int64
	Skills            []Skill
	Blessings         []Effect // オーラか特性
	Gear              []Effect
}

// Rules は両者に共通の数値。
type Rules struct {
	StackBP     int64         `toml:"stack_bp"`
	LuckBaseBP  int           `toml:"luck_base_bp"`
	LuckStepBP  int           `toml:"luck_step_bp"`
	LuckMulBP   int64         `toml:"luck_mul_bp"`
	RerunStepBP int           `toml:"rerun_step_bp"`
	RerunMax    int           `toml:"rerun_max"`
	Favorable   map[Kind]bool `toml:"-"` // buffs.toml から入れる
}

// Config は戦闘中に変わらない設定。
type Config struct {
	Rules Rules
	Sides [2]Spec
}

// Fighter は戦闘中の一人分の状態。
type Fighter struct {
	HP          int64
	Buffs       []Buff
	Locked      map[string]int // スキルID → 使えない残りターン
	Used        map[string]bool
	AttackUses  int
	HitThisTurn bool
	Endured     int
}

// Queued は、選び終えてまだ起きていない行動。
type Queued struct {
	Side  int
	Skill string
}

// State は戦闘の状態。JSON で保存して戻せる。
type State struct {
	Turn, Step int      // どちらも1から
	FirstLead  int      // 1ターン目に先に動く側
	Awaiting   [2]bool  // 行動を選ぶ番か
	Queued     []Queued // 起きる順。相手の画面へ送ってはいけない
	Sides      [2]Fighter
	Solo       bool // 祭壇。相手がいない
	Over       bool
	Winner     int
}

// Rand は乱数。*rand.Rand が満たす。
type Rand interface{ IntN(n int) int }

// 出来事の種類。
const (
	EvTurn    = "turn"
	EvAction  = "action"
	EvHit     = "hit"
	EvMiss    = "miss"
	EvHeal    = "heal"
	EvLoseHP  = "lose_hp"
	EvReflect = "reflect"
	EvBuff    = "buff"
	EvDispel  = "dispel"
	EvEndure  = "endure"
	EvRerun   = "rerun"
	EvOver    = "over"
)

// Event は画面や集計に渡す出来事。
type Event struct {
	Type   string
	Side   int // 行動した側。buff・dispel・heal・lose_hp・endure では、変化した側。over では勝者
	Skill  string
	Damage int64 // 画面に出す全額。バリアと残り HP で減らさない
	Lucky  bool
	Final  bool // 最後の一撃
	Kind   Kind
	Count  int
	Amount int64
	Gear   [2]int // hit のとき: 攻撃側の攻撃の装力、受ける側の防御の装力(差し引きの個数)
}
