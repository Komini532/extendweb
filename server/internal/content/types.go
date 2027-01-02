// Package content は、定義ファイルを読み込み、検査する。
package content

import "github.com/komini532/extendweb/server/internal/battle"

// Skill は、戦闘で使う部分に、名前・説明・想定タグを加えたもの。
// 想定タグは集計と自動対戦だけが使い、battle には渡らない。
type Skill struct {
	battle.Skill
	Name string `toml:"name"`
	Text string `toml:"text"`
	Tag  string `toml:"tag"`
}

// Equipment は装備。
type Equipment struct {
	ID      string          `toml:"id"`
	Name    string          `toml:"name"`
	Text    string          `toml:"text"`
	Effects []battle.Effect `toml:"effects"`
}

// Aura は道中で得る祝福。Levels[0] が Lv1。
type Aura struct {
	ID     string      `toml:"id"`
	Name   string      `toml:"name"`
	Rarity string      `toml:"rarity"`
	Levels []AuraLevel `toml:"levels"`
}

// AuraLevel は、その Lv のときだけ働く効果。
type AuraLevel struct {
	Text    string          `toml:"text"`
	Effects []battle.Effect `toml:"effects"`
}

// MaxAuraLevel はオーラの最大の Lv。
const MaxAuraLevel = 3

// 敵の格。
const (
	RankZako   = "zako"
	RankStrong = "strong"
	RankBoss   = "boss"
)

// Enemy は敵。Traits は特性で、戦闘処理では祝福と同じものとして扱う。
type Enemy struct {
	ID      string          `toml:"id"`
	Concept string          `toml:"concept"`
	Rank    string          `toml:"rank"`
	Exp     int             `toml:"exp"`
	Skills  []string        `toml:"skills"`
	Gear    []string        `toml:"gear"`
	Traits  []battle.Effect `toml:"traits"`
	Habit   []HabitRule     `toml:"habit"`
}

// HabitRule は行動の癖の1行。
type HabitRule struct {
	Skill string      `toml:"skill"`
	When  battle.Cond `toml:"when"`
}

// Encounter は、HP と攻撃力を決めて出す敵。
type Encounter struct {
	Enemy  string `toml:"enemy"`
	HP     int64  `toml:"hp"`
	Attack int64  `toml:"attack"`
}

// 舞台の種類。
const (
	KindRegion = "region"
	KindStage  = "stage"
)

// Venue はセッションの舞台。地域かステージ。
type Venue struct {
	ID              string      `toml:"id"`
	Name            string      `toml:"name"`
	Kind            string      `toml:"kind"`
	Level           int         `toml:"level"`     // 目安のレベル
	Departure       int         `toml:"departure"` // 出発時の3択の回数
	Events          int         `toml:"events"`    // 「?」の数
	Route           []Encounter `toml:"route"`     // 最後の敵を除く、決まった順の敵
	Last            Encounter   `toml:"last"`
	Strong          string      `toml:"strong"` // 「?」で出る強敵
	Auras           []string    `toml:"auras"`
	Table           string      `toml:"table"` // 通常の3択に使う割合の名前
	Altar           int64       `toml:"altar"` // 祭壇の必要量。0 なら祭壇はない
	UnlockEquipment string      `toml:"unlock_equipment"`
	UnlockSkill     string      `toml:"unlock_skill"`
}

// TableHigh は、高いレアリティが出やすい3択に使う割合の名前。
const TableHigh = "high"

// Buff はバフの種類の説明。
type Buff struct {
	ID        battle.Kind `toml:"id"`
	Name      string      `toml:"name"`
	Text      string      `toml:"text"`
	Favorable bool        `toml:"favorable"`
}

// Level はレベルの数値。Need[i] は Lv.(i+1) から次までの経験値。
type Level struct {
	Base     int64 `toml:"base"`
	GrowthBP int64 `toml:"growth_bp"`
	Cap      int   `toml:"cap"`
	Need     []int `toml:"need"`
}

// EventRules は「?」のマスの出来事の数値。
type EventRules struct {
	RestHealBP    int64 `toml:"rest_heal_bp"`
	DealCostBP    int64 `toml:"deal_cost_bp"`
	StoryHealBP   int64 `toml:"story_heal_bp"`
	StrongHPTimes int64 `toml:"strong_hp_times"`
}

// AttackSkill は、枠とは別に、いつも使える通常攻撃の ID。
const AttackSkill = "attack"

// TagEnemy は、敵専用のスキルの tag。
const TagEnemy = "enemy"

// Rules は全体の数値。
type Rules struct {
	Battle  battle.Rules `toml:"battle"`
	Level   Level        `toml:"level"`
	HabitBP int          `toml:"habit_bp"`
	Events  EventRules   `toml:"events"`
}

// Catalog は読み込んだ定義のすべて。
type Catalog struct {
	Rules     Rules
	Buffs     map[battle.Kind]Buff
	Skills    map[string]Skill
	Equipment map[string]Equipment
	Auras     map[string]Aura
	Enemies   map[string]Enemy
	Venues    map[string]Venue
	Tables    map[string]map[string]int // 割合の名前 → レアリティ → 重み
}
