# 段階1: 戦闘と数値 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 画面も通信も DB もない状態で、地域1と4つのステージを規則どおりに自動で戦わせ、一撃の分布と踏破率を企画者が読めるレポートにする。

**Architecture:** `battle` は「状態 + 両者の行動 + 乱数 → 次の状態 + 出来事」だけを行う純粋な部品で、プレイヤーと敵を区別しない。スキル・装備・オーラ・特性の効果は、すべて同じ `Effect` 型のデータで表し、TOML から読む。`run` が道中を進め、`sim` が両者の行動を自動で選んで集計する。

**Tech Stack:** Go 1.27（`math/big`、`math/bits`、`math/rand/v2`）、`github.com/pelletier/go-toml/v2` v2.4.3。ほかの依存は入れない。

**Spec:** `docs/rpg/spec.md`（3・5・6・7・9・11・13章）、`docs/rpg/principles.md`

## Global Constraints

- モジュールは `server/go.mod`、パスは `github.com/komini532/extendweb/server`、`go 1.27`
- 値の上限は 9007199254740991。途中計算は `math/big` の整数で行い、途中で `int64` に収まることを前提にしない
- 倍率は分母 10000 の整数（1.5倍 = 15000）。分子と分母をすべて掛けてから、最後に一度だけ割って切り捨てる。小数型は、レポートの割合表示以外で使わない
- HP、累計ダメージは、足し算のたびに 0〜上限へ収める
- プレイヤーと敵は同じ計算処理を通る。`battle` に「プレイヤーか敵か」の分岐を書かない
- 想定タグは `battle` に渡さない。`battle` の型にタグの欄を作らない
- 乱数は引数で受け取る。同じ入力からは必ず同じ結果が出る。map の列挙順に結果を依存させない
- 渡された状態は書き換えない。新しい状態を返す
- 数値は `content/*.toml` に置く。コードに個別のスキル名や装備名を書かない（テストと `sim` の方針は除く）
- コメントと、利用者に見せる文は日本語で書く
- テストは `server/` で `go test ./...`、コミット前に `gofmt -l .` の出力が空で `go vet ./...` が通ること

## Review Focus

1. **HP が上限に近いときの割合の判定**: `hp × 10000` は `int64` を超える。「HP 50% 以下」などが逆転せず、正しく判定される（Task 1）
2. **決着のつかない戦闘**: 膠着防止がないので、守り同士は終わらない。自動対戦は止まらず、「未決着」として数える（Task 12）
3. **渡した状態の使い回し**: 同じ状態から2回計算しても結果が同じで、元の状態の map や slice が書き換わらない（Task 4）
4. **使えないスキルや、番でない側の行動**: CT 中のスキル、構成にないスキル、行動の番でない側への指定は、状態を変えずにエラーになる（Task 4）
5. **倒す一撃への反撃**: アザミを持つ側がその一撃で倒れたら反撃は起きず、勝者は必ず1人に決まる。反撃で攻撃側が倒れる場合も同じ（Task 7）

## 仕様にない点の決め方

仕様が黙っている点を、次のように決めて進める。企画者が変えたいときは、ここを直せば該当タスクに伝わる。

| 点 | 決め方 | タスク |
|---|---|---|
| 道中でレベルが上がったとき | 経験値はその場で確定する。攻撃力と最大 HP は出発時のレベルのまま、次のセッションから変わる | 11 |
| スティールの回復量 | 実際に減らした HP の 30%。バリアが受けた分は含めない | 6 |
| 「攻撃スキルの使用回数」（スギナ） | 通常攻撃を含む、威力を持つ行動すべてを数える。外れても数える | 7 |
| 「バフの種類」（迷子の鈴） | バリア、溜め、運、再行動も1種類と数える。「即時」は付いた扱いにしない | 6 |
| 割合の端数 | 切り捨てる | 1 |
| 敵の装備 | ザコ1 懐中時計、ザコ2 財布、ザコ3 鍋、ザコ4 天秤、ザコ5 鈴、ザコ6 サイコロ、強敵 財布、大ボス 懐中時計と財布 | 9 |
| ステージのザコの並びと HP | Task 10 の表のとおり | 10 |
| 強敵が最初のマスに出たとき | 仕様の「ザコ1」を、そのセッションの最初のザコと読む | 11 |

## この段階で作らないもの

画面、通信、DB、ログイン、プロローグ、解放の保存、PvP の相手探しと時間切れ、Lv3 のオーラのレアリティ表記の変化、定義の版の記録。どれも段階2以降で扱う。

## File Structure

```
content/
  rules.toml  buffs.toml  skills.toml  equipment.toml  auras.toml  enemies.toml  venues.toml
server/
  go.mod
  internal/number/number.go      上限、倍率の積、割合
  internal/battle/types.go       型の定義だけ
  internal/battle/mult.go        3つの枠の倍率とダメージ
  internal/battle/cond.go        条件の判定
  internal/battle/turn.go        ターンの進行（Start、Resolve）
  internal/battle/action.go      1人の行動の処理
  internal/battle/effect.go      効果の適用
  internal/battle/altar.go       祭壇の一発、見積もり
  internal/content/types.go      名前・説明・タグを加えた定義の型
  internal/content/load.go       読み込み
  internal/content/check.go      検査
  internal/run/level.go          レベルと経験値
  internal/run/route.go          マスの並び
  internal/run/offer.go          3択の抽選
  internal/run/habit.go          敵の行動の癖
  internal/run/session.go        セッションの進行
  internal/sim/policy.go         自動で遊ぶ方針
  internal/sim/runner.go         大量実行と集計
  internal/sim/report.go         Markdown のレポート
  cmd/simulate/main.go           コマンド
```

---

### Task 1: number — 上限と倍率

**Files:**
- Create: `server/go.mod`, `server/internal/number/number.go`
- Modify: `docs/rpg/spec.md`
- Test: `server/internal/number/number_test.go`

**Interfaces:**
- Produces:
  - `const Max int64 = 9007199254740991`、`const BP int64 = 10000`
  - `type Product struct`（非公開の欄に分子と分母の `*big.Int`）
  - `func New(base int64) *Product`、`func (p *Product) Mul(num, den int64) *Product`、`func (p *Product) Floor() int64`（0〜Max に収める）
  - `func Add(a, b int64) int64`（0〜Max に収める。b は負でもよい）
  - `func Portion(v, bp int64) int64`（v の bp/10000。切り捨て）
  - `func CompareRatio(a, aMax, b, bMax int64) int`（a/aMax と b/bMax を比べて -1、0、1）

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestProduct(t *testing.T) {
	// 118 × 200% × 祝福13個(7.5倍) × 装力4個(3倍) × 運2倍 = 10620
	got := New(118).Mul(20000, BP).Mul(10000+5000*13, BP).Mul(10000+5000*4, BP).Mul(20000, BP).Floor()
	eq(t, got, 10620)
	eq(t, New(100).Mul(BP, 15000).Floor(), 66)                     // 切り捨て
	eq(t, New(1).Mul(15000, BP).Mul(15000, BP).Floor(), 2)         // 最後に一度だけ割る(2.25)。途中で割ると1になる
	eq(t, New(Max).Mul(20000, BP).Mul(BP, 20000).Floor(), Max)     // 途中で int64 を超えても正確
	eq(t, New(Max).Mul(20000, BP).Floor(), Max)                    // 上限に収める
}
func TestAdd(t *testing.T) {
	eq(t, Add(Max, 1), Max); eq(t, Add(5, -9), 0); eq(t, Add(2, 3), 5)
}
func TestPortion(t *testing.T) {
	eq(t, Portion(11800, 1500), 1770); eq(t, Portion(99, 3000), 29); eq(t, Portion(Max, BP), Max)
}
func TestCompareRatioNearMax(t *testing.T) { // Review Focus 1
	eq(t, CompareRatio(Max/2, Max, 5000, BP), -1)   // (Max-1)/2 は半分より僅かに小さい
	eq(t, CompareRatio(Max/2+1, Max, 5000, BP), 1)
	eq(t, CompareRatio(5900, 11800, 5000, BP), 0)
}
```

`eq` はこのファイルに置く汎用の比較関数（`func eq[T comparable](t *testing.T, got, want T)`、`t.Helper()` つき）。以後のパッケージも同じものを `_test.go` に置く。

- [ ] **Step 2: 失敗を確かめる** — `cd server && go test ./internal/number/`。Expected: FAIL（`undefined: New`）
- [ ] **Step 3: `number.go` を実装する** — `CompareRatio` は `bits.Mul64` で 128 ビットの積を作って比べる。`Portion` は `New(v).Mul(bp, BP).Floor()` でよい
- [ ] **Step 4: 通ることを確かめる** — 同じコマンド。Expected: `ok`
- [ ] **Step 5: 「仕様にない点の決め方」を仕様に写す** — 表の各行を、`docs/rpg/spec.md` の該当する章（道中のレベルと強敵は6章と9章、スティールは7章、迷子の鈴は5章、スギナ・敵の装備・ステージの並びは9章、端数は3章）に1行ずつ書き足す
- [ ] **Step 6: コミット** — `git add server docs/rpg/spec.md && git commit -m "feat: 上限つきの倍率計算を追加"`

---

### Task 2: battle — 型とダメージの式

**Files:**
- Create: `server/internal/battle/types.go`, `server/internal/battle/mult.go`
- Test: `server/internal/battle/mult_test.go`

**Interfaces:**
- Consumes: Task 1 の全部
- Produces（後のタスクはすべてこの型を使う）:

```go
type Kind string // atk_up atk_down def_up def_down charge luck rerun barrier
type Slot string // blessing(祝福・特性) might(地力) gear(装力)

type Buff struct {
	Kind   Kind
	Slot   Slot
	Count  int
	Turns  int   // 残りターン。0 は戦闘中ずっと
	Amount int64 // バリアの残量
}

// Cond は書かれた欄をすべて満たすと真。ゼロ値の欄は見ない
type Cond struct {
	TurnMod         int   `toml:"turn_mod"`          // TurnRem と組で使う
	TurnRem         []int `toml:"turn_rem"`
	TurnMax         int   `toml:"turn_max"`          // このターンまで
	HPMinBP         int64 `toml:"hp_min_bp"`         // 割合がこれ以上
	HPMaxBP         int64 `toml:"hp_max_bp"`         // 割合がこれ以下
	SelfHas         Kind  `toml:"self_has"`
	FoeHas          Kind  `toml:"foe_has"`
	FoeLacks        Kind  `toml:"foe_lacks"`
	FoeUnfavorable  bool  `toml:"foe_unfavorable"`   // 相手に不利なバフがある
	HitThisTurn     bool  `toml:"hit_this_turn"`     // このターンに攻撃を受けた
	BuffKindsOdd    bool  `toml:"buff_kinds_odd"`
	HPHundredsEven  bool  `toml:"hp_hundreds_even"`
	SkillUnused     bool  `toml:"skill_unused"`      // この戦闘でまだ使っていないスキル
	LockedSkillsMin int   `toml:"locked_skills_min"` // CT か ICT で使えないスキルの数
	HPRatioBelowFoe bool  `toml:"hp_ratio_below_foe"`
}

type Effect struct {
	At      string `toml:"at"`        // 下の一覧
	Do      string `toml:"do"`        // 下の一覧
	When    Cond   `toml:"when"`
	Chance  int    `toml:"chance_bp"` // 0 は必ず
	Foe     bool   `toml:"foe"`       // 相手に働く
	Kind    Kind   `toml:"kind"`
	Count   int    `toml:"count"`
	Turns   int    `toml:"turns"`
	Instant bool   `toml:"instant"`   // 即時
	Lasting bool   `toml:"lasting"`   // 戦闘中永続
	Scale   string `toml:"scale"`     // "turn" か "attack_uses"。Count の代わりに、この値を Cap まで使う
	Cap     int    `toml:"cap"`
	BP      int64  `toml:"bp"`        // heal, lose_hp, lifesteal, reflect, barrier の割合
	AgainBP int    `toml:"again_bp"`  // endure の2回目以降の確率
	Always  bool   `toml:"always"`    // reroll で確率を 100% にする
}
// At: battle_start turn_start before_action on_attack after_action on_support(非攻撃スキル使用時)
//     on_struck(攻撃を受けたとき) lethal turn_end battle_end passive
// Do: grant modifier(装備の常時効果) dispel heal lose_hp lifesteal reflect barrier extend endure reroll

type Skill struct {
	ID       string   `toml:"id"`
	PowerBP  int64    `toml:"power_bp"` // 0 は攻撃しない
	HitBP    int      `toml:"hit_bp"`
	CT       int      `toml:"ct"`
	ICT      int      `toml:"ict"`
	ActsLast bool     `toml:"acts_last"`
	Effects  []Effect `toml:"effects"`
}
type Spec struct { // 戦う前の一人分
	Attack, MaxHP, HP int64
	Skills            []Skill
	Blessings         []Effect // オーラか特性
	Gear              []Effect
}
type Rules struct {
	StackBP     int64         `toml:"stack_bp"`      // 5000
	LuckBaseBP  int           `toml:"luck_base_bp"`  // 500
	LuckStepBP  int           `toml:"luck_step_bp"`  // 500
	LuckMulBP   int64         `toml:"luck_mul_bp"`   // 20000
	RerunStepBP int           `toml:"rerun_step_bp"` // 500
	RerunMax    int           `toml:"rerun_max"`     // 16
	Favorable   map[Kind]bool `toml:"-"`             // buffs.toml から入れる
}
type Config struct { Rules Rules; Sides [2]Spec }
type Fighter struct {
	HP          int64
	Buffs       []Buff
	Locked      map[string]int  // スキルID → 使えない残りターン
	Used        map[string]bool
	AttackUses  int
	HitThisTurn bool
	Endured     int
}
type State struct {
	Turn, Step int     // どちらも1から
	FirstLead  int     // 1ターン目に先に動く側
	Awaiting   [2]bool // 行動を選ぶ番か
	Queued     []Queued // 選び終えて、まだ起きていない行動。起きる順。相手の画面へ送ってはいけない
	Sides      [2]Fighter
	Solo       bool    // 祭壇。相手がいない
	Over       bool
	Winner     int
}
type Queued struct { Side int; Skill string }
type Rand interface{ IntN(n int) int } // *rand.Rand が満たす
type Event struct {
	Type   string // turn action hit miss heal lose_hp reflect buff dispel endure rerun over
	Side   int    // 起こした側。over では勝者
	Skill  string
	Damage int64  // 画面に出す全額。バリアと残り HP で減らさない
	Lucky  bool
	Final  bool   // 最後の一撃
	Kind   Kind
	Count  int
	Amount int64
	Gear   [2]int // hit のとき: 攻撃側の攻撃の装力、受ける側の防御の装力(差し引きの個数)
}
```

  - `func slotMult(p *number.Product, r Rules, buffs []Buff, slot Slot, up, down Kind, invert bool)`: 1つの枠の倍率を積に掛ける。`invert` は防御側で、分子と分母を入れ替える
  - `type strike struct { Attack, PowerBP int64; Atk, Def []Buff; Lucky bool }`、`func damage(r Rules, s strike) int64`

`battle_test` 用の共通の補助は `server/internal/battle/helper_test.go` に置く: `testRules()`（上のコメントの値と、有利 = atk_up def_up charge luck rerun barrier）、`script`（`[]int` を順に返す `Rand`。尽きたら `panic`）、`eq`。

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestDamage(t *testing.T) {
	b := func(k Kind, s Slot, n int) Buff { return Buff{Kind: k, Slot: s, Count: n} }
	cases := []struct{ name string; s strike; want int64 }{
		{"素の一撃", strike{100, 10000, nil, nil, false}, 100},
		{"祝福4個で3倍", strike{100, 10000, []Buff{b("atk_up", "blessing", 4)}, nil, false}, 300},
		{"同じ枠は個数を足す", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("atk_up", "might", 1)}, nil, false}, 200},
		{"3枠は掛け合わせる 3×2×1.5", strike{100, 10000, []Buff{b("atk_up", "blessing", 4), b("atk_up", "might", 2), b("atk_up", "gear", 1)}, nil, false}, 900},
		{"差し引き-1個は1/1.5", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("atk_down", "might", 2)}, nil, false}, 66},
		{"相殺は枠の中だけ 1.5/1.5", strike{100, 10000, []Buff{b("atk_up", "blessing", 1), b("atk_down", "might", 1)}, nil, false}, 100},
		{"溜めは上昇と足す", strike{100, 10000, []Buff{b("atk_up", "might", 1), b("charge", "might", 3)}, nil, false}, 300},
		{"溜めは低下と相殺しない 2.5/1.5", strike{100, 10000, []Buff{b("atk_down", "might", 1), b("charge", "might", 3)}, nil, false}, 166},
		{"防御5個で1/3.5", strike{100, 10000, nil, []Buff{b("def_up", "might", 5)}, false}, 28},
		{"防御低下4個で3倍", strike{100, 10000, nil, []Buff{b("def_down", "might", 4)}, false}, 300},
		{"運の一撃", strike{100, 8000, nil, nil, true}, 160},
		{"最低1", strike{1, 5000, nil, []Buff{b("def_up", "might", 9)}, false}, 1},
	}
	for _, c := range cases { t.Run(c.name, func(t *testing.T) { eq(t, damage(testRules(), c.s), c.want) }) }
}
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/ -run TestDamage`。Expected: FAIL（`undefined: strike`）
- [ ] **Step 3: `types.go` と `mult.go` を実装する** — 枠の差し引きを `net = up − down` とし、倍率は `(10000 + 5000 × (max(net,0) + charge)) / (10000 + 5000 × max(−net,0))`。`charge` は攻撃側でだけ数える
- [ ] **Step 4: 通ることを確かめる** — 同じコマンド。Expected: `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 戦闘の型とダメージの式を追加"`

---

### Task 3: battle — 条件の判定

**Files:**
- Create: `server/internal/battle/cond.go`
- Test: `server/internal/battle/cond_test.go`

**Interfaces:**
- Consumes: Task 2 の `Cond`、`Config`、`State`、Task 1 の `CompareRatio`
- Produces: `func Holds(cfg *Config, s *State, side int, skillID string, c Cond) bool`。`s.Solo` のとき、相手に関わる欄（`FoeHas`、`FoeLacks`、`FoeUnfavorable`、`HPRatioBelowFoe`、`HitThisTurn`）が書かれていれば偽

- [ ] **Step 1: 失敗するテストを書く** — 表形式の `TestHolds`。基本の状態は「3ターン目、両者 HP 10000/10000、バフなし」で、各行はそこから変える点、条件、期待値を持つ

| 名前 | 変える点 | 条件 | 期待 |
|---|---|---|---|
| 条件なし | | `Cond{}` | 真 |
| 3の倍数 | | `TurnMod:3, TurnRem:{0}` | 真 |
| 3の倍数以外 | | `TurnMod:3, TurnRem:{1,2}` | 偽 |
| 3ターン目まで | | `TurnMax:3` | 真 |
| 4ターン目は外れる | Turn=4 | `TurnMax:3` | 偽 |
| 50%ちょうどは以上 | 自 HP 5000 | `HPMinBP:5000` | 真 |
| 50%ちょうどは以下 | 自 HP 5000 | `HPMaxBP:5000` | 真 |
| 1だけ超える | 自 HP 5001 | `HPMaxBP:5000` | 偽 |
| 相手の不利なバフ | 相手に def_down | `FoeUnfavorable` | 真 |
| 有利なバフは数えない | 相手に def_up | `FoeUnfavorable` | 偽 |
| 種類0は奇数でない | | `BuffKindsOdd` | 偽 |
| 同じ名前は1種類 | 自分に atk_up を blessing と might | `BuffKindsOdd` | 真 |
| 2種類 | 自分に atk_up と luck | `BuffKindsOdd` | 偽 |
| 百の位 0 | 自 HP 10000 | `HPHundredsEven` | 真 |
| 百の位 9 | 自 HP 9950 | `HPHundredsEven` | 偽 |
| 未使用 | | `SkillUnused`、skill "a" | 真 |
| 使用済み | Used["a"] | `SkillUnused`、skill "a" | 偽 |
| 使えない2つ | Locked a=1 b=4 c=0 | `LockedSkillsMin:2` | 真 |
| 割合が低い | 自 4000/10000、相手 5000/10000 | `HPRatioBelowFoe` | 真 |
| 同じ割合 | | `HPRatioBelowFoe` | 偽 |
| 両方を満たす | 自 HP 5000 | `HPMaxBP:5000, TurnMax:2` | 偽 |
| 祭壇では相手の条件は偽 | Solo | `FoeLacks:"def_down"` | 偽 |

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/ -run TestHolds`。Expected: FAIL（`undefined: Holds`）
- [ ] **Step 3: `Holds` を実装する**
- [ ] **Step 4: 通ることを確かめる** — Expected: `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 効果の条件の判定を追加"`

---

### Task 4: battle — ターンの進行

**Files:**
- Create: `server/internal/battle/turn.go`, `server/internal/battle/action.go`, `server/internal/battle/effect.go`
- Test: `server/internal/battle/turn_test.go`

**Interfaces:**
- Consumes: Task 2、3
- Produces:
  - `func Start(cfg *Config, rng Rand) (State, []Event)`: 先手を `rng.IntN(2)` で決め、`battle_start` と1ターン目の `turn_start` を働かせ、両者を待つ状態にする。ICT を `Locked` に入れる
  - `func Resolve(cfg *Config, s State, actions [2]string, rng Rand) (State, []Event, error)`: 番でない側は空文字。再行動が当たった所で止まって返り、次の呼び出しで続きから進む
  - `func FoeToAct(s *State, side int) bool`: 相手がこのターンにまだ動いておらず、自分がこれから選ぶ行動の後に動くか
  - `func Lead(s *State) int`: このターンに先に動く側（`(FirstLead + Turn − 1) % 2`）
  - `func Usable(cfg *Config, s *State, side int) []string`: `Spec.Skills` の並び順
  - `var ErrAction = errors.New("battle: 選べない行動")`（`errors.Is` で判定できるよう包んで返す）

**処理の順**（この順を変えると結果が変わる。以後のタスクもこれに従う）:

1. 1人の行動: `before_action` の付与 → 自分と相手の状態を写し取る（以後の「行動の直前」の判定はこの写しで行う） → 攻撃なら命中の抽選、運の抽選、ダメージ、バリア、`lethal`、勝敗 → 受けた側の `on_struck` → `lifesteal` → 溜めの解除 → `dispel` → `after_action` と `on_support` の付与 → `lose_hp` → 再行動の抽選。`Used`、`AttackUses`、CT は写しを取った後に記録する
2. 両者の行動を受け取ったら、起きる順に `Queued` へ入れ、先頭から1つずつ処理する。再行動が当たったら、その側だけを `Awaiting` にして `Step` を1増やし、相手の行動を `Queued` に残したまま返る。次の `Resolve` は、受け取った行動をその場で処理し（`ActsLast` は見ない）、また抽選する。外れたら `Queued` の残りへ進む
3. `Queued` が空になったらターン終了: `turn_end`（延長） → バフの残りターンを1減らし、0 になったものを外す → `Locked` を1減らす → 次のターン → `HitThisTurn` を戻す → `turn_start`

**抽選の決まり**: `roll(rng, bp)` は bp ≤ 0 なら偽、bp ≥ 10000 なら真を返し、どちらも乱数を使わない。それ以外は `rng.IntN(10000) < bp`。CT は `Locked[id] = CT + 1` を入れる（同じターンの再行動でも使えず、ターン終了で1減る）。`Step` が1のとき、`ActsLast` を片方だけが選んだら、その側を後にする。

- [ ] **Step 1: 失敗するテストを書く** — 両者 攻撃力 100、HP 10000。スキルは `attack`(100%)、`weak`(命中 7000)、`ct1`(CT1)、`ict3`(ICT3)、`last`(ActsLast)、`again`(`after_action` で rerun +6 即時)、`up2`(威力なし、atk_up +1 を2ターン)をテスト内で定義する。運の抽選には 9999（外れ）を渡す

```go
func TestInitiativeAlternates(t *testing.T)   // FirstLead=1 なら Lead は 1,0,1,0。1ターン目の hit の順は side 1, 0
func TestActsLast(t *testing.T)               // 先手が last なら後に動く。両者とも last なら元の順。次のターンの Lead は変わらない
func TestDamageAndLuck(t *testing.T)          // 運の抽選 499 で Damage 200・Lucky、500 で 100。HP は 9800 / 9900
func TestMiss(t *testing.T)                   // 命中 6999 は hit、7000 は miss。miss のとき運の乱数を使わない。CT は消費する
func TestCooldown(t *testing.T)               // ct1 を1ターン目に使うと2ターン目は使えず、3ターン目に使える
func TestInitialCooldown(t *testing.T)        // ict3 は1〜3ターン目に使えず、4ターン目に使える
func TestBuffDuration(t *testing.T)           // 1ターン目の up2 は、同じターンの後の行動と2ターン目に働き、3ターン目の初めには外れている
func TestRerunIsImmediate(t *testing.T)       // 先手が again で抽選 2999: 相手の attack はまだ起きず HP 10000 のまま、Step=2・Awaiting は先手だけ・Queued は相手の attack。続けて attack を選ぶと、出来事の順は 先手→先手→後手
func TestRerunMiss(t *testing.T)              // 抽選 3000 なら止まらず、後手の行動まで進んで次のターン
func TestRerunChains(t *testing.T)            // Step=2 でまた again を使うと再び抽選し、当たれば Step=3。後手の再行動は、後手の行動の直後に起きる
func TestRerunIgnoresActsLast(t *testing.T)   // 先手が再行動で last を選ぶと、残っている後手の行動より先に起きる
func TestOverkillShownInFull(t *testing.T)    // 残り HP 30 に 100 を当てると Damage=100、Final=true、HP=0、Over、Winner=攻撃側。倒れた側の行動は起きない
func TestRejectsBadActions(t *testing.T)      // Review Focus 4: 使えない ct1、構成にない "zzz"、番の側が空文字、番でない側に "attack"（再行動を待つ間の相手を含む）、Over の後。すべて ErrAction で、返る状態は元と等しい
func TestInputStateUntouched(t *testing.T)    // Review Focus 3: 同じ s と同じ種で2回 Resolve した結果が等しく、呼ぶ前に取った s の深い写しと s が等しい(reflect.DeepEqual)
func TestStateSurvivesJSON(t *testing.T)      // 5ターン進めた State を JSON にして戻し、続きの結果が戻さない場合と等しい
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/`。Expected: FAIL（`undefined: Start`）
- [ ] **Step 3: 実装する** — このタスクで働かせる効果は `Do: "grant"` だけ（全部の `At`、`Foe`、`Instant`、`Lasting`）。相手への効果は、攻撃が外れたら働かない。自分への効果は、外れても働く。`Resolve` は最初に状態を深く写す
- [ ] **Step 4: 通ることを確かめる** — Expected: `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: ターンの進行、行動順、再行動を追加"`

---

### Task 5: content — 読み込みと検査、スキルと装備のデータ

**Files:**
- Create: `server/internal/content/types.go`, `load.go`, `check.go`, `content/rules.toml`, `content/buffs.toml`, `content/skills.toml`, `content/equipment.toml`
- Test: `server/internal/content/load_test.go`

**Interfaces:**
- Consumes: Task 2 の `Skill`、`Effect`、`Rules`
- Produces:

```go
type Skill struct { battle.Skill; Name, Text, Tag string } // Tag: attack charge guard none enemy
type Equipment struct { ID, Name, Text string; Effects []battle.Effect }
type Level struct { Base, GrowthBP int64; Cap int; Need []int } // Need[i] は Lv.(i+1) から次までの経験値
type Rules struct { Battle battle.Rules; Level Level; HabitBP int }
type Catalog struct { Rules Rules; Skills map[string]Skill; Equipment map[string]Equipment; /* Task 7, 9, 10 で Auras, Enemies, Venues を足す */ }
func Load(fsys fs.FS) (*Catalog, error) // すべての誤りを errors.Join でまとめて返す
```

  欄の TOML 名は小文字の蛇形（`name`、`text`、`tag`、`effects`、`growth_bp` など）。`battle.Skill` は無名で埋め込めば同じ段の欄として読める（go-toml v2.4.3 で確認済み）。

**データ**: 値は仕様 5章「装備」、7章「スキル」「地力のバフ」の表から写す。`text` は仕様の「効果」の文をそのまま入れる。ID は次のとおり。

| ID | 名前 | ID | 名前 |
|---|---|---|---|
| attack | 通常攻撃 | rising | ライジング |
| guard_break | ガードブレイク | target | ターゲット |
| overdrive | オーバードライブ | charge | 溜める |
| afterglow | 衝撃・再燃 | hammer_fall | 槌の滝 |
| deer_scare | 大鹿威し | shield | シールド |
| counter | カウンター | steal | スティール |
| sanctuary | サンクチュアリ | | |
| watch | 止まった懐中時計 | wallet | 穴のあいた財布 |
| bell | 迷子の鈴 | die | 欠けたサイコロ |
| map | 書きかけの地図 | blanket | 編みかけの毛布 |
| pot | 重すぎる鍋 | scale | 傾いた天秤 |

書き方の見本（「この攻撃時」は `on_attack` + `instant`、付与は `after_action`、装備は `passive` + `modifier`）:

```toml
[[skill]]
id = "guard_break"
name = "ガードブレイク"
tag = "attack"
power_bp = 8000
hit_bp = 10000
ct = 1
effects = [
  { at = "on_attack", do = "grant", when = { foe_has = "def_down" }, kind = "atk_up", count = 2, instant = true },
  { at = "after_action", do = "grant", foe = true, kind = "def_down", count = 1, turns = 3 },
]

[[equipment]]
id = "watch"
name = "止まった懐中時計"
effects = [
  { at = "passive", do = "modifier", when = { turn_mod = 3, turn_rem = [1, 2] }, kind = "atk_up", count = 2 },
  { at = "passive", do = "modifier", when = { turn_mod = 3, turn_rem = [0] }, kind = "def_down", count = 1 },
]
```

`rules.toml`: Task 2 の `Rules` のコメントの値、`base = 100`、`growth_bp = 200`、`cap = 30`、`need` は `10 × L × L` を L=1〜29 で並べた29個、`habit_bp = 8000`。

**検査**（`check.go`）: ID の重複と空、`tag`・`at`・`do`・`kind`・`scale` が一覧にあること、`hit_bp` と `chance_bp` が 0〜10000、`power_bp`・`count`・`turns`・`ct`・`ict` が 0 以上、`grant` は `turns > 0`・`instant`・`lasting` のうちちょうど1つ、`turn_mod` があれば `turn_rem` が1つ以上あり全部 0 以上 `turn_mod` 未満、`need` の数が `cap − 1`。誤りの文は「ファイル名: 種類 "ID": 内容」。

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestLoadRealContent(t *testing.T) {
	c, err := Load(os.DirFS("../../../content")); if err != nil { t.Fatal(err) }
	eq(t, len(c.Skills), 13); eq(t, len(c.Equipment), 8); eq(t, len(c.Rules.Level.Need), 29)
	eq(t, c.Skills["overdrive"].PowerBP, 20000); eq(t, c.Skills["overdrive"].CT, 5); eq(t, c.Skills["overdrive"].ICT, 4)
	eq(t, c.Skills["hammer_fall"].HitBP, 7000); eq(t, c.Rules.Battle.Favorable["charge"], true); eq(t, c.Rules.Battle.Favorable["def_down"], false)
}
func TestLoadReportsPlace(t *testing.T) // fstest.MapFS で正しい一式を1か所ずつ壊す。エラー文に下の語がすべて含まれること
```

| 壊し方 | 含まれる語 |
|---|---|
| `skills.toml` に id "attack" を2つ | `skills.toml`、`attack`、`重複` |
| `powr_bp` という欄 | `skills.toml`、`powr_bp` |
| `power_bp = "a"` | `skills.toml`、行番号 |
| `hit_bp = 10001` | `skills.toml`、スキルの ID、`hit_bp` |
| `kind = "atk_upp"` | スキルの ID、`atk_upp` |
| `grant` に `turns` も `instant` もない | スキルの ID、`turns` |
| 2つのファイルを同時に壊す | 両方のファイル名 |

- [ ] **Step 2: 失敗を確かめる** — `go get github.com/pelletier/go-toml/v2@v2.4.3 && go test ./internal/content/`。Expected: FAIL（`undefined: Load`）
- [ ] **Step 3: 実装し、データを書く** — `DisallowUnknownFields` を使う。欄の誤りは `*toml.StrictMissingError` の `String()`、型の誤りは `*toml.DecodeError` の `Position()` で場所を出す
- [ ] **Step 4: 通ることを確かめる** — Expected: `ok`
- [ ] **Step 5: コミット** — `git add content server && git commit -m "feat: 定義ファイルの読み込みと、スキル・装備のデータを追加"`

---

### Task 6: スキル13種と装備8種の働き

**Files:**
- Modify: `server/internal/battle/action.go`, `effect.go`
- Test: `server/internal/battle/skills_test.go`（`package battle_test`。本物の `content` を読む）

**Interfaces:**
- Consumes: Task 4 の `Start`/`Resolve`、Task 5 の `content.Load`
- Produces: `Do` の `modifier`、`dispel`、`lifesteal`、`lose_hp` が働く。`hit` の出来事の `Gear` が埋まる

`modifier` は、攻撃のたびに条件を判定し、枠 `gear` の一時的な `Buff` として `damage` に渡す。攻撃側の装備は `atk_up`/`atk_down`、受ける側の装備は `def_up`/`def_down` だけを使う。`dispel` は相手の `might` の有利なバフから `rng.IntN(候補の数)` で1つ選ぶ。候補が1つなら乱数を使わない。

- [ ] **Step 1: 失敗するテストを書く** — 両者 攻撃力 100、HP 10000/10000。特に書かない限り、自分が先手、運は外れ、相手は何も起こさない行動（テスト用の威力なしスキル `wait`）

`TestSkills`（表形式）:

| 場面 | 期待 |
|---|---|
| rising | 50。自分に atk_up 1(2ターン)。再行動 30%（2999 当たり、3000 外れ）。当たって続けて attack を撃つと 150 |
| 先手で rising → 再行動で shield、相手が attack | 受けるダメージ 28（相手が動く前に守りが付く） |
| 先手で rising → 再行動で counter、相手が attack | counter は相手より先に起きて 75（50 × 1.5）。攻撃を受けた条件は満たさない |
| guard_break を素の相手に | 80。相手に def_down 1(3ターン) |
| guard_break を def_down 1 の相手に | 240（80 × 2 × 1.5） |
| target | 運 30%。2999 で 160・Lucky、3000 で 80 |
| overdrive | 200。相手の shield の2つの付与のうち1つだけが消え、オーラ(blessing)の atk_up は消えない |
| charge → charge → attack | 溜め 6個で 400。攻撃後に溜めは 0 |
| charge → afterglow | 250。その後に溜め 3(3ターン)がある |
| 溜めなしで afterglow | 100。溜めは付かない |
| charge → hammer_fall が外れる(7000) | miss。溜めは消える |
| charge → deer_scare | 500。相手に def_down 4(3ターン)。溜めなしなら 200 で def_down は付かない（ICT を 0 にした写しを使う） |
| 先手で shield、相手が attack | 受けるダメージ 28。次のターンに相手の attack は 50 |
| 後手で shield、相手が attack | 受けるダメージ 100 |
| counter、相手が attack | 後に動き 175。相手が wait なら 50 |
| steal、自分の HP 5000 | 80 与えて HP 5024。相手の残り HP が 10 なら回復は 3 |
| sanctuary | 200。自分に def_up 3(3ターン)（ICT を 0 にした写し） |

`TestGear`（attack を撃つ。装備は1つ）:

| 装備と状態 | 期待 |
|---|---|
| watch 1ターン目 / 3ターン目 | 200 / 100。3ターン目に受けるダメージは 150 |
| wallet | 200。行動後 HP 9800。HP 150 なら行動後 1 |
| bell 付いたバフが0種 / 1種 / 2種 | 100 / 200 / 100 |
| die HP 10000 / 9900 | 200 / 100 |
| map 1回目 / 2回目 | 200 / 100 |
| blanket 構成に overdrive と deer_scare、1ターン目 | 受けるダメージ 50 |
| pot 1ターン目 / 3ターン目 | 66 / 100。受けるダメージはどちらも 50 |
| scale 自 4000・相手 5000 / 同じ割合 | 受けるダメージ 50 / 100 |
| watch と wallet、1ターン目 | 300。`Event.Gear[0] == 4` |

`TestTagsDoNotChangeBattle`: 全スキルの `Tag` を `"none"` に書き換えた写しと元の `Catalog` で、種 1〜200 の戦闘（両者は乱数で使える行動を選ぶ、50ターンで打ち切り）の出来事の列が完全に一致する。

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/ -run 'TestSkills|TestGear|TestTags'`。Expected: FAIL（overdrive の解除、装備の倍率が期待と違う）
- [ ] **Step 3: 4つの `Do` を実装する**
- [ ] **Step 4: 通ることを確かめる** — `go test ./...`。Expected: 全部 `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: スキル13種と装備8種の効果を追加"`

---

### Task 7: オーラ16種

**Files:**
- Create: `content/auras.toml`
- Modify: `server/internal/content/types.go`, `load.go`, `check.go`、`server/internal/battle/effect.go`, `action.go`, `turn.go`
- Test: `server/internal/battle/auras_test.go`（`package battle_test`）、`server/internal/content/load_test.go`

**Interfaces:**
- Produces: `type Aura struct { ID, Name, Rarity string; Levels [3]AuraLevel }`、`type AuraLevel struct { Text string; Effects []battle.Effect }`、`Catalog.Auras map[string]Aura`。`Rarity` は `common rare epic mythic`。検査に「レアリティが一覧にある」「Lv が3つある」を足す

**データ**: 仕様 9章「祝福（オーラ）」の4つの表と補足から写す。ID: `sunflower` ヒマワリ、`dandelion` タンポポ、`fleabane` ハルジオン、`dayflower` ツユクサ、`horsetail` スギナ、`poppy` ヒナゲシ、`woodsorrel` カタバミ、`thistle` アザミ、`plantain` オオバコ、`pampas` ススキ、`butterfly` チョウ、`ladybug` テントウムシ、`dragonfly` トンボ、`bee` ミツバチ、`clover` 四葉のクローバー、`daybreak` 黎明。

**働き方**:
- `Blessings` の付与は枠 `blessing`。確率のある効果は、`reroll` を持つなら最大 `Count + 1` 回抽選し、1回でも当たれば成功とする（仕様の 1−(外れる確率)^(n+1) と同じ）。`Always` なら抽選しない。運、命中、再行動、スキルの効果には働かない
- 運と再行動の個数は、全部の枠を合算する。再行動は合算してから16個で頭打ち
- `reflect`: 画面に出るダメージの `BP`。受けた側が生きているときだけ働く。`on_struck` を起こさず、`endure` で防げない
- `endure`: 攻撃で HP が 0 になるとき HP 1 で残る。`Endured == 0` なら `Chance`、1以上なら `AgainBP`（0 なら働かない）。成功で `Endured` を1増やす
- `barrier`: 最大 HP の `BP`。ダメージを先に受け、`Damage` の表示は変えない。なくなれば外す
- `extend`: 枠 `blessing` で `Turns == 1` のバフがあるときだけ抽選し、当たれば1つを1ターン延ばす。候補が複数なら `rng.IntN`
- `battle_end` の `heal`: 勝った側だけに働く

- [ ] **Step 1: 失敗するテストを書く** — 表形式の `TestAuras`。両者 攻撃力 100、HP 10000、運は外れ。受けるダメージの大きさが書いてある行は、相手の攻撃力で合わせる

| 場面 | 期待 |
|---|---|
| dayflower Lv3、1ターン目 / 2ターン目 | 300 / 100 |
| sunflower Lv3、抽選 4999 / 5000 | 250 / 100。当たれば3ターン目まで続き、4ターン目は 100 |
| fleabane Lv3、HP 2500 / 2501 | 250 / 100 |
| horsetail Lv1、攻撃を3回使った後のターン | 受けるダメージ 50（最大2）。1ターン目は 100 |
| pampas Lv1 の1・2・3・4ターン目 | 150・200・200・100 |
| pampas Lv3 の6ターン目 | 350（最大5） |
| woodsorrel Lv3 の1ターン目に再行動 | 1回目 200、2回目は「行動前」が重なって 300 |
| poppy Lv2、HP 5000 で勝つ | HP 5700 |
| ladybug Lv3 と target | 運 65%（5 + 35 + 25） |
| dragonfly Lv3 で charge | 再行動 35%。attack では抽選しない |
| butterfly Lv1、500 を受ける | 表示 500、HP 10000、バリア残り 300。次に 500 を受けると HP 9800 |
| butterfly Lv1、3ターン受けない | 4ターン目の初めにバリアはない |
| thistle Lv1、画面のダメージ 1000、抽選 2999 | 相手の HP が 80 減る。受けた側のバリアが全部受けても 80 |
| plantain Lv2、抽選 4999 | def_up 1(3ターン)。攻撃が外れたら抽選しない |
| bee Lv3、dayflower が切れる1ターン目、抽選 4999 | 2ターン目も dayflower が働く。might のバフだけなら抽選しない |
| clover Lv1 と sunflower、抽選 5000, 4999 | 当たる |
| clover Lv3 と sunflower | 乱数を使わず当たる |
| daybreak Lv2、致命の一撃を2回 | 1回目は HP 1、2回目で倒れる |
| daybreak Lv3、2回目の抽選 999 | HP 1 で残る |

```go
func TestReflectAndWinner(t *testing.T) // Review Focus 5: 倒す一撃には thistle が働かず Winner は攻撃側。
                                        // 攻撃側の HP が 50 で 80 の反撃を受けたら攻撃側が倒れ、Winner は受けた側。攻撃側の daybreak は働かない。over は1回だけ
func TestBlessingIsNotDispelled(t *testing.T) // overdrive は sunflower の atk_up を外さない
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/ -run 'TestAuras|TestReflect|TestBlessing'`。Expected: FAIL
- [ ] **Step 3: データを書き、残りの `Do` を実装する**
- [ ] **Step 4: 通ることを確かめる** — `go test ./...`。Expected: 全部 `ok`。`len(c.Auras) == 16` も `TestLoadRealContent` に足す
- [ ] **Step 5: コミット** — `git commit -m "feat: 草原のオーラ16種を追加"`

---

### Task 8: 祭壇の一発と見積もり

**Files:**
- Create: `server/internal/battle/altar.go`
- Test: `server/internal/battle/altar_test.go`（`package battle_test`）

**Interfaces:**
- Produces:
  - `type Shot struct { Skill string; Damage int64; Lucky bool }`
  - `func Altar(r Rules, sp Spec, skillID string, rng Rand) (Shot, error)`: `Solo` の戦闘の1ターン目として `battle_start`、`turn_start`、`before_action` を働かせ、CT・ICT・命中を無視して1回撃つ。威力のないスキルと構成にないスキルは `ErrAction`
  - `func Estimate(cfg *Config, s *State, side int, skillID string) int64`: 運なし・必ず命中として、いま撃ったときのダメージ。状態も乱数も使わない。威力がなければ 0

- [ ] **Step 1: 失敗するテストを書く** — Lv.10 相当（攻撃力 118、最大 HP 11800）、装備は watch と wallet、オーラは dayflower Lv3・sunflower Lv3・clover Lv3・woodsorrel Lv1・pampas Lv1・fleabane Lv3

| 場面 | 期待 |
|---|---|
| overdrive、HP 11800、運 外れ | 4248（118 × 2 × 6 × 3） |
| overdrive、HP 2950（25%）、運 外れ / 当たり | 5310 / 10620 |
| hammer_fall（運 25%、抽選 2499） | 命中の乱数を使わず必ず当たり、Lucky |
| counter | 条件を満たさず、威力 50% のまま |
| guard_break | 条件を満たさず、威力 80% のまま |
| charge | `ErrAction` |

`TestEstimateMatchesResolve`: 種 1〜100 で、`Estimate` の値が、運が外れて命中したときの `hit` の `Damage` と一致する。

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/battle/ -run 'TestAltar|TestEstimate'`。Expected: FAIL（`undefined: Altar`）
- [ ] **Step 3: 実装する** — ダメージの計算は Task 4 の処理を使い回し、式を2か所に書かない
- [ ] **Step 4: 通ることを確かめる** — Expected: `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 祭壇の一発と、ダメージの見積もりを追加"`

---

### Task 9: 敵8種と行動の癖

**Files:**
- Create: `content/enemies.toml`, `server/internal/run/habit.go`
- Modify: `content/skills.toml`（敵専用13種）、`server/internal/content/types.go`, `load.go`, `check.go`
- Test: `server/internal/run/habit_test.go`、`server/internal/content/load_test.go`

**Interfaces:**
- Produces:
  - `type HabitRule struct { Skill string; When battle.Cond }`
  - `type Enemy struct { ID, Concept string; Exp int; Skills, Gear []string; Traits []battle.Effect; Habit []HabitRule }`、`Catalog.Enemies map[string]Enemy`
  - `func Choose(cfg *battle.Config, s *battle.State, side int, habit []content.HabitRule, habitBP int, rng battle.Rand) string`: 上から順に「条件を満たし、いま使える」最初のものを癖とする。`habitBP` の確率で癖を返し、外れたらほかの使えるスキルから等しい確率で選ぶ。ほかになければ癖を返す

**データ**: 仕様 9章「敵」の2つの表から写す。`attack` は全員の `Skills` に入れる。装備は「仕様にない点の決め方」の表。経験値はザコ 10、強敵 30、大ボス 100。

敵の ID: `zako1`〜`zako6`、`strong`、`boss`。スキルの ID: `dash` 突っ込む、`brace` 力む、`stomp` 踏み鳴らす、`slam` 叩きつける、`big_swing` 大振り、`set_guard` 構える、`strike_back` 打ち返す、`bite` 食らいつく、`tangle` 絡みつく、`follow_up` 追い打ち、`flurry` 連打、`rampage` 大暴れ、`rage` 荒れ狂う（`tag = "enemy"`）。

特性の時期: ターンだけで決まるもの（zako1、zako3、strong）は `turn_start` に1ターンの付与、HP や相手の状態で決まるもの（zako2、zako4、zako5、boss）は `on_attack` の `instant`、zako6 は `battle_start` の `lasting`。boss は「常に +2」と「HP 30% 以下で さらに +2」の2つに分ける。

癖の見本（大ボス）:

```toml
habit = [
  { skill = "rage", when = { hp_max_bp = 3000 } },
  { skill = "tangle", when = { hp_max_bp = 6000, foe_lacks = "def_down" } },
  { skill = "follow_up", when = { hp_max_bp = 6000 } },
  { skill = "stomp", when = { turn_mod = 3, turn_rem = [1] } },
  { skill = "big_swing", when = { turn_mod = 3, turn_rem = [2] } },
  { skill = "attack" },
]
```

検査に足す: 敵の `skills`・`gear`・`habit` の ID が存在する、`habit` のスキルが `skills` にある、`habit` の最後に条件がない。

- [ ] **Step 1: 失敗するテストを書く** — `TestHabit`（抽選は 0 = 癖どおり）

| 敵と状態 | 期待する行動 |
|---|---|
| zako1 の1・2・3ターン目（dash の CT1） | dash, attack, dash |
| zako2 の1・2・3・4ターン目 | brace, slam, attack, brace |
| zako3 の1・2ターン目 | set_guard, strike_back |
| zako4 HP 51% / 50% | attack / bite |
| zako5 相手に def_down なし / あり | tangle / follow_up |
| strong の4・5・6ターン目 | attack, rampage, attack |
| boss HP 61% の1・2ターン目 | stomp, big_swing |
| boss HP 60% で相手に def_down なし / HP 30% | tangle / rage |

`TestHabitDeviates`: 種を固定して1万回選ばせ、癖の割合が 78〜82%、残りが使えるほかのスキルだけになる。`TestLoadReportsPlace` に「存在しない装備の ID」「habit に skills にない ID」の2行を足す。`TestLoadRealContent` は `len(c.Skills) == 26`、`len(c.Enemies) == 8` にする。

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/run/ ./internal/content/`。Expected: FAIL
- [ ] **Step 3: 実装し、データを書く**
- [ ] **Step 4: 通ることを確かめる** — `go test ./...`。Expected: 全部 `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 地域1の敵8種と、行動の癖を追加"`

---

### Task 10: レベル、舞台、マスの並び、3択

**Files:**
- Create: `content/venues.toml`, `server/internal/run/level.go`, `route.go`, `offer.go`
- Modify: `server/internal/content/types.go`, `load.go`, `check.go`
- Test: `server/internal/run/level_test.go`, `route_test.go`, `offer_test.go`

**Interfaces:**
- Produces:

```go
// content
type Encounter struct { Enemy string; HP, Attack int64 }
type Venue struct {
	ID, Name, Kind string      // region か stage
	Level, Departure, Events int // 目安のレベル、出発時の3択の回数、「?」の数
	Route  []Encounter           // 最後の敵を除く、決まった順のザコ
	Last   Encounter
	Auras  []string
	Table  string                // 通常の3択に使う割合の名前
	Altar  int64                 // 0 なら祭壇なし
	Unlocks []string
}
// Catalog に Venues map[string]Venue と Tables map[string]map[string]int（"normal"、"high"）を足す

// run
func Base(l content.Level, level int) int64      // 100 + 2 × (Lv − 1)
func MaxHP(l content.Level, level int) int64     // Base × 100
func LevelFor(l content.Level, exp int) int      // 上限で止まる
type Node struct { Event string; Foe content.Encounter } // Event が空なら戦闘
func BuildRoute(v content.Venue, rng battle.Rand) []Node
func Offer(c *content.Catalog, v content.Venue, table string, owned map[string]int, rng battle.Rand) []string
```

**データ**: 割合は `normal` = 74/20/5/1、`high` = 45/35/16/4。地域1（`meadow`）は仕様 9章「数値の裏付け」の表のまま、`departure = 3`、`events = 3`、`altar = 10000`。ステージは仕様 9章の2つの表に、次の並びを入れる。攻撃力は、書いたもの以外は地域1の同じ敵と同じ。

| ID | ザコの並び（敵:HP） | 最後の敵 |
|---|---|---|
| `field_watch` 畑の見張り番 | zako1:300 zako2:450 zako3:700 zako4:1000 | boss:5000、攻撃力 150 |
| `endless_queue` 終わらない行列 | zako1:300 zako2:400 zako3:500 zako4:650 zako5:800 zako6:1000 zako2:1250 | zako5:1500 |
| `fickle_shortcut` 気まぐれな近道 | zako2:400 zako4:800 zako5:1300 | strong:3500、攻撃力 140 |
| `three_bouts` 三本勝負（`departure = 6`、`table = "high"`） | strong:1200、攻撃力 110 / strong:2200、攻撃力 120 | strong:3500、攻撃力 140 |

検査に足す: 敵・オーラ・解放の ID が存在する、オーラが8種以上、`Events` が「ザコの数 + 1」以下、割合の合計が正。

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestLevel(t *testing.T) // Base: Lv1=100 Lv10=118 Lv30=158。MaxHP Lv10=11800。LevelFor: 0→1 9→1 10→2 160→4 2849→9 2850→10 2880→10 10億→30
func TestRoute(t *testing.T) // meadow を種 1〜1000 で: 10マス、最後は boss、「?」は3つで隣り合わず、3つとも別の出来事、ザコの順は zako1〜6。4種の出来事がどれも出る割合は 70〜80%
func TestRouteCyclesEvents(t *testing.T) // Events=6、ザコ6 の仮の舞台: 先頭4つの「?」で4種が一巡する
func TestOfferRates(t *testing.T) // 何も持たずに normal で10万回: 1枠目のレアリティが 74/20/5/1 の ±1 ポイント。3つは必ず別のオーラ
func TestOfferSkipsMaxed(t *testing.T) // Lv3 の mythic 2種を持つと mythic は出ず、ほかの割合は 74:20:5 のまま
func TestOfferNeverRunsShort(t *testing.T) // 8種だけの仮の舞台で、毎回同じオーラを優先して15回選んでも、毎回3つ出る
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/run/`。Expected: FAIL
- [ ] **Step 3: 実装し、データを書く** — 「?」は「ザコの数 + 1」個の隙間から、重複なしで選ぶ。出来事は4種を混ぜた並びを必要な分だけ繰り返す。3択は、出せるオーラが残るレアリティだけで割合を引く（引き直しと同じ分布になる）
- [ ] **Step 4: 通ることを確かめる** — Expected: `ok`。`TestLoadRealContent` に `len(c.Venues) == 5` を足す
- [ ] **Step 5: コミット** — `git commit -m "feat: レベル、舞台のデータ、マスの並び、3択の抽選を追加"`

---

### Task 11: セッションの進行

**Files:**
- Create: `server/internal/run/session.go`
- Test: `server/internal/run/session_test.go`

**Interfaces:**
- Consumes: Task 4、8、9、10
- Produces:

```go
type Phase string // pick(3択) road(次へ進む) event(出来事の選択) battle altar done
type Player struct { Level int; Skills, Gear []string }
type State struct {
	Venue       string
	Player      Player
	Attack, MaxHP, HP int64
	Auras       map[string]int // ID → Lv
	Route       []Node
	Pos         int            // 次に進むマス
	Phase       Phase
	Offers      []string
	Pending     []string       // これから出す3択の割合の名前
	Event       string
	Foe         content.Encounter
	LastZako    content.Encounter
	Battle      *battle.State
	Exp         int
	Best        int64          // 最高の一撃。祭壇を含む
	Shot        *battle.Shot
	Outcome     string         // cleared lost abandoned
}
func Start(c *content.Catalog, venue string, p Player, rng battle.Rand) (State, error)
func Pick(c *content.Catalog, s State, index int, rng battle.Rand) (State, error)
func Advance(c *content.Catalog, s State, rng battle.Rand) (State, error)
func ChooseEvent(c *content.Catalog, s State, option string, rng battle.Rand) (State, error) // rest: heal か train / deal: accept か decline
func Act(c *content.Catalog, s State, skillID string, rng battle.Rand) (State, []battle.Event, error) // 敵の番なら Choose で選ぶ。自分の番が来るか、戦闘が終わるまで進める
func FireAltar(c *content.Catalog, s State, skillID string, rng battle.Rand) (State, error)
func Abandon(s State) State
func BattleConfig(c *content.Catalog, s *State) (*battle.Config, error) // 自分が側0、敵が側1
var ErrPhase = errors.New("run: いまはできない操作")
```

**進み方**:
- 出発: `Departure` 回ぶんを `Pending` に積む。スキルは4つ（重複なし、`attack` は数に入れず常に足す）、装備は2つまで（重複なし）。違えばエラー
- ザコに勝つと舞台の `Table` で1回。「?」の強敵に勝つと `high` で2回。舞台の最後の敵に勝つと、祭壇があれば `Table` で1回の後に `altar`、なければ `done`（cleared）
- 三本勝負の途中の強敵は、`Route` の敵だが「強敵」なので `high` で2回とする（仕様の3択10回に合う）
- `rest`: heal は最大 HP の 30% 回復と3択1回、train は3択2回。`deal`: accept は HP が最大 HP の 15% を超えるときだけ選べ、15% を失って `high` を1回。decline は通常1回。`story` は選択なしで 15% 回復と3択1回。`strong` は `LastZako`（なければ `Route[0]`）の HP 2倍・攻撃力そのままの `strong` と戦う
- 経験値は倒した時点で足す。HP は戦闘をまたいで引き継ぐ。負ければ `done`（lost）
- `Best` は自分の `hit` の `Damage` と祭壇の最大値

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestStartValidatesLoadout(t *testing.T)   // スキル3つ、同じスキル2つ、同じ装備2つ、存在しない舞台はエラー
func TestPickCounts(t *testing.T)              // 全勝させて数えた3択の回数: meadow 13〜15、field_watch 9〜11、endless_queue 10、fickle_shortcut 9〜11、three_bouts 10（種 1〜200）
func TestAuraLevelsUp(t *testing.T)            // 同じオーラを3回選ぶと Lv3。以後の Offers に出ない
func TestRest(t *testing.T)                    // HP 1000/11800: heal で 4540・3択1回、train で 1000・3択2回
func TestDealBoundary(t *testing.T)            // 最大 11800: HP 1770 の accept は ErrPhase でなく選択のエラー、1771 なら HP 1・high 1回
func TestStory(t *testing.T)                   // HP 11000/11800 は 11800 で止まる
func TestStrongUsesLastZako(t *testing.T)      // zako3(700, 110)の後は HP 1400・攻撃力 110。最初のマスなら HP 600・攻撃力 90
func TestExpKeptOnLoss(t *testing.T)           // zako 2体の後に負けると Exp 20、Outcome lost、Shot nil
func TestHPCarriesOver(t *testing.T)           // 戦闘の終わりの HP が次の戦闘の初めの HP
func TestAltarAfterBoss(t *testing.T)          // boss の後は3択1回→altar。FireAltar の後 done・cleared、Shot あり、Best ≥ Shot.Damage
func TestStageHasNoAltar(t *testing.T)         // field_watch は最後の敵に勝つと3択なしで done・cleared
func TestAbandon(t *testing.T)                 // Exp と Best は残り、Outcome abandoned、Auras は空
func TestEnemyRerunsWithoutWaiting(t *testing.T) // zako6 の連打が再行動に当たり続けても、Act は1回の呼び出しで自分の番まで進む。自分だけの再行動の間、敵は選び直さない
func TestPhaseGuards(t *testing.T)             // 各 Phase で、合わない操作はすべて ErrPhase。元の状態は変わらない
func TestResumeFromJSON(t *testing.T)          // 途中の State を JSON、乱数(ChaCha8)を MarshalBinary で保存して戻すと、最後まで同じ結果になる
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/run/`。Expected: FAIL（`undefined: Start`）
- [ ] **Step 3: 実装する**
- [ ] **Step 4: 通ることを確かめる** — `go test ./...`。Expected: 全部 `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 道中、出来事、祭壇を通したセッションの進行を追加"`

---

### Task 12: 自動で遊ぶ方針と大量実行

**Files:**
- Create: `server/internal/sim/policy.go`, `server/internal/sim/runner.go`
- Modify: `docs/rpg/spec.md`（11章「部品の分け方」に `sim/  自動で遊ぶ方針と集計` を1行足す）
- Test: `server/internal/sim/runner_test.go`

**Interfaces:**
- Consumes: Task 11 の全部、Task 8 の `Estimate`
- Produces:

```go
type Policy interface {
	Loadout(c *content.Catalog, rng battle.Rand) run.Player          // Level は呼ぶ側が入れる
	PickAura(c *content.Catalog, s *run.State, rng battle.Rand) int
	Event(s *run.State, rng battle.Rand) string
	Battle(cfg *battle.Config, s *battle.State, side int, rng battle.Rand) string
	Altar(c *content.Catalog, s *run.State, rng battle.Rand) string
}
var Naive Policy
func Setup(skills, gear []string) Policy
const MaxTurns = 200
type Result struct { Outcome string; Exp int; Best, Shot int64; Turns []int; HPLeft int64; GearOn, GearHits [2]int } // Outcome に undecided を足す
func RunMany(c *content.Catalog, venue string, level int, p Policy, n int, seed uint64) []Result
type DuelResult struct { Wins [2]int; Undecided int; Turns []int }
func Duel(c *content.Catalog, a, b run.Player, pa, pb Policy, n int, seed uint64) DuelResult // Lv.1、オーラなし
func Percentile(v []int64, p int) int64
```

**方針**:
- `Naive`（考えない遊び方）: 最初から使えるスキルと装備（どの舞台の `Unlocks` にもない、`tag` が `enemy` でないもの）から4つと2つを等しい確率で選ぶ。オーラ、出来事、戦闘中の行動も、選べるものから等しい確率。祭壇は威力が最大のスキル
- `Setup`（お膳立てをする遊び方）: 構成は引数で固定。
  - 戦闘は、上から順に最初に当てはまるもの: (1) `Estimate` が相手の HP 以上の攻撃があれば、その中で CT が最小のもの (2) 相手に枠 `might` の atk_up か charge が2個以上あり、`FoeToAct` が真で `shield` が使えるなら `shield` (3) 溜めの合計が6個未満で `charge` が使え、最大の `Estimate` が相手の HP の半分未満なら `charge` (4) `Estimate` が最大の攻撃
  - オーラは点の高いもの: dayflower 6、sunflower・woodsorrel・pampas 5、ladybug 4、clover・dandelion・horsetail・daybreak・poppy 3、butterfly・plantain・bee 2、残り 1。持っていれば +2。同点は先に並んだもの
  - 出来事は、HP が 60% 未満なら heal と decline、以上なら train と accept
  - 祭壇は `tag` を見ず、`PowerBP` が最大のスキル（同点は構成の順）

i 番目の実行の乱数は、`seed` と `i` を `binary.LittleEndian` で32バイトの先頭に並べた `rand.NewChaCha8` で作る。並列数を変えても結果は変わらない。`GearOn` は装力の個数が2以上だった攻撃の数（自分の攻撃、自分が受けた攻撃）、`GearHits` はその母数。

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestRunManyIsReproducible(t *testing.T) // 同じ seed の結果が等しく、GOMAXPROCS を 1 と 4 にしても等しい。seed が違えば違う
func TestUndecidedStops(t *testing.T)        // Review Focus 2: 両者が必ず "attack" を避けて shield と charge だけを選ぶ仮の方針で Duel すると、止まって Undecided == n
func TestNaiveUsesStarterOnly(t *testing.T)  // 1000回の Loadout に target、sanctuary、afterglow、hammer_fall、map、scale、bell、die と敵専用スキルが出ない
func TestSetupBattleRules(t *testing.T)      // (1)〜(4)のそれぞれに当てはまる状態を1つずつ作り、選ぶスキルを確かめる
func TestPercentile(t *testing.T)            // {1..100} の p50=50、p99=99、p100=100。空なら 0
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/sim/`。Expected: FAIL
- [ ] **Step 3: 実装し、仕様の11章に1行足す**
- [ ] **Step 4: 通ることを確かめる** — `go test ./...`。Expected: 全部 `ok`
- [ ] **Step 5: コミット** — `git commit -m "feat: 自動で遊ぶ方針と大量実行を追加"`

---

### Task 13: simulate コマンドとレポート

**Files:**
- Create: `server/internal/sim/report.go`, `server/cmd/simulate/main.go`
- Test: `server/internal/sim/report_test.go`

**Interfaces:**
- Consumes: Task 12 の全部
- Produces: `func WriteReport(w io.Writer, c *content.Catalog, n int, seed uint64) error`、コマンド `go run ./cmd/simulate -content ../content -runs 5000 -seed 1 -out ../docs/rpg/reports/stage1-data.md`（既定値はこの例のとおり。`-out -` で標準出力）

お膳立ての構成は2つ: 「溜め型」= charge, deer_scare, shield, steal + watch, wallet、「攻め型」= rising, guard_break, overdrive, shield + watch, wallet。

**レポートの節**（見出しの文言はこのまま。各節の表の直前に、比べる目標を仕様の文で1行書く）:

1. `## 一撃の大きさ（地域1、Lv.10）` — 方針3つ（考えない、溜め型、攻め型）ごとに、最高の一撃と祭壇の一発の p50・p90・p99・p99.9・最大と、10,000 以上の割合
2. `## 踏破率（地域1）` — Lv.1、3、6、8、10、12 × 方針3つ。負けたマスの内訳
3. `## 祭壇が満ちるまで` — Lv.1 から経験値と一発を積みながら繰り返し、必要量に達するまでの踏破回数、挑戦回数、そのときの Lv の p50 と p90（`n/10` 人ぶん。100回挑戦しても満ちなければ「届かず」）
4. `## ステージの踏破率` — 4ステージ × 目安の Lv × 方針3つ
5. `## 装備が働いた割合` — 装備1種だけを付けた溜め型で地域1と対戦を行い、装力が2個以上だった攻撃の割合。仕様の想定（懐中時計 67%、鈴・サイコロ・天秤 50%、地図 道中75%・対戦42%、毛布 67%）と並べる
6. `## 対戦の長さ` — 溜め型・攻め型・守り型（shield, counter, steal, sanctuary + pot, blanket）の総当たりの勝率、ターン数の p50・p90、未決着の割合
7. `## 想定された不利を覆せる構成` — 相手の代表は上の3型。攻は守り型、溜は攻め型、守は溜め型に挑む。自分のタグのスキルを3つ以上含む全構成 × 装備の全組み合わせを40回ずつ戦わせ、上位20を400回で測り直し、勝率 50% 以上の構成の数と最上位を出す

- [ ] **Step 1: 失敗するテストを書く**

```go
func TestReport(t *testing.T) // n=20 で WriteReport。7つの見出しが順に1回ずつ現れ、"NaN" と "%!" を含まず、同じ seed で2回書いた内容が等しい
```

- [ ] **Step 2: 失敗を確かめる** — `go test ./internal/sim/ -run TestReport`。Expected: FAIL（`undefined: WriteReport`）
- [ ] **Step 3: 実装する** — 割合の表示だけ小数を使ってよい。実行は `runtime.GOMAXPROCS(0)` 個の goroutine に分ける
- [ ] **Step 4: 通ることを確かめる** — `go test ./... && go run ./cmd/simulate -runs 100 -out - | head -40`。Expected: 全部 `ok`、レポートの冒頭が出る
- [ ] **Step 5: 全体の所要時間を測る** — `time go run ./cmd/simulate -runs 5000`。3分を超えるなら `go test -bench` か `pprof` で最も重い所を1つ直してから進む
- [ ] **Step 6: コミット** — `git commit -m "feat: 数値を集計する simulate コマンドを追加"`

---

### Task 14: 測定と、企画者の承認

**Files:**
- Create: `docs/rpg/reports/stage1-data.md`（コマンドの出力）、`docs/rpg/reports/stage1.md`（手書きの「読み取れること」）

**Interfaces:**
- Consumes: Task 13 のコマンド

このタスクでは数値を変えない。数値は仕様の一部で、変えるかどうかは企画者が決める。

- [ ] **Step 1: 完了の条件をテストで確かめる** — `cd server && gofmt -l . && go vet ./... && go test ./... -count=1`。Expected: `gofmt` の出力なし、全部 `ok`
- [ ] **Step 2: レポートを作る** — `go run ./cmd/simulate -runs 5000 -seed 1`。Expected: `docs/rpg/reports/stage1-data.md` ができる
- [ ] **Step 3: `stage1.md` に「読み取れること」を書く** — 仕様 13章の段階1の完了の条件を1行ずつ並べ、「満たす / 満たさない / 判断が要る」と根拠の数字を書く。満たさない点には、変える候補（どのファイルのどの値を、いくつからいくつへ）と、その値で測り直した結果を並べる。測り直しは `content` の写しを作業用の場所に置いて `-content` で渡し、リポジトリの値は変えない
- [ ] **Step 4: コミットし、企画者に見せて止まる** — `git add docs/rpg/reports && git commit -m "docs: 段階1の測定結果を追加"`。承認か、変える値の指示を待つ
- [ ] **Step 5: 指示された値だけを直す** — `content` と `docs/rpg/spec.md` の同じ値を一緒に直し、Step 1〜2 をやり直してコミットする。承認されるまで繰り返す

## 完了の条件との対応

| 仕様 13章の条件 | 確かめる所 |
|---|---|
| 祝福・地力・装力、レベル、命中、運、行動順、再行動、上限のテスト | Task 1、2、4、6、7、10 |
| 想定タグを書き換えても結果が変わらない | Task 6 `TestTagsDoNotChangeBattle` |
| どのタグにも、不利を覆せる構成がある | Task 13 の節7、Task 14 |
| 途中計算が64ビットを超えても正しい | Task 1 |
| 一撃の分布が「数字の目標」に近い | Task 13 の節1、Task 14 |
| 踏破率が6章の目安に近い | Task 13 の節2〜4、Task 14 |
| プレイヤーと敵が同じ計算処理を通る | Task 2、4 の型（側の番号だけで区別する） |
| 企画者の承認 | Task 14 |
