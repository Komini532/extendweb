package run

import (
	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/number"
)

// HP は基礎値の何倍か。
const hpPerBase = 100

// Base は、そのレベルの基礎値。そのまま攻撃力になる。
func Base(l content.Level, level int) int64 {
	return l.Base + number.Portion(l.Base, l.GrowthBP*int64(level-1))
}

// MaxHP は、そのレベルの最大 HP。
func MaxHP(l content.Level, level int) int64 { return Base(l, level) * hpPerBase }

// LevelFor は、累計の経験値で届くレベル。上限で止まる。
func LevelFor(l content.Level, exp int) int {
	level := 1
	for _, need := range l.Need {
		if exp < need {
			break
		}
		exp -= need
		level++
	}
	return level
}
