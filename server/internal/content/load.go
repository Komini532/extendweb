package content

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/komini532/extendweb/server/internal/battle"
	"github.com/pelletier/go-toml/v2"
)

// Load は定義ファイルをすべて読み、検査する。見つけた誤りは、場所を添えてまとめて返す。
func Load(fsys fs.FS) (*Catalog, error) {
	l := &loader{fsys: fsys}
	c := &Catalog{}
	var (
		buffs struct {
			Buff []Buff `toml:"buff"`
		}
		skills struct {
			Skill []Skill `toml:"skill"`
		}
		equipment struct {
			Equipment []Equipment `toml:"equipment"`
		}
		auras struct {
			Aura []Aura `toml:"aura"`
		}
		enemies struct {
			Enemy []Enemy `toml:"enemy"`
		}
		venues struct {
			Tables map[string]map[string]int `toml:"tables"`
			Venue  []Venue                   `toml:"venue"`
		}
	)
	l.read("rules.toml", &c.Rules)
	l.read("buffs.toml", &buffs)
	l.read("skills.toml", &skills)
	l.read("equipment.toml", &equipment)
	l.read("auras.toml", &auras)
	l.read("enemies.toml", &enemies)
	l.read("venues.toml", &venues)
	if len(l.errs) > 0 { // 読めないファイルがあれば、参照の検査は意味を持たない
		return nil, errors.Join(l.errs...)
	}

	c.Buffs = index(l, "buffs.toml", "バフ", buffs.Buff, func(b Buff) battle.Kind { return b.ID })
	c.Skills = index(l, "skills.toml", "スキル", skills.Skill, func(s Skill) string { return s.ID })
	c.Equipment = index(l, "equipment.toml", "装備", equipment.Equipment, func(e Equipment) string { return e.ID })
	c.Auras = index(l, "auras.toml", "オーラ", auras.Aura, func(a Aura) string { return a.ID })
	c.Enemies = index(l, "enemies.toml", "敵", enemies.Enemy, func(e Enemy) string { return e.ID })
	c.Venues = index(l, "venues.toml", "舞台", venues.Venue, func(v Venue) string { return v.ID })
	c.Tables = venues.Tables

	c.Rules.Battle.Favorable = map[battle.Kind]bool{}
	for k, b := range c.Buffs {
		c.Rules.Battle.Favorable[k] = b.Favorable
	}

	l.checkRules(c.Rules)
	l.checkBuffs(buffs.Buff)
	l.checkSkills(skills.Skill)
	l.checkEquipment(equipment.Equipment)
	l.checkAuras(auras.Aura)
	l.checkEnemies(c, enemies.Enemy)
	l.checkTables(c.Tables)
	l.checkVenues(c, venues.Venue)
	if len(l.errs) > 0 {
		return nil, errors.Join(l.errs...)
	}
	return c, nil
}

type loader struct {
	fsys fs.FS
	errs []error
}

func (l *loader) fail(file, kind, id, format string, args ...any) {
	l.errs = append(l.errs, fmt.Errorf("%s: %s %q: %s", file, kind, id, fmt.Sprintf(format, args...)))
}

func (l *loader) read(file string, into any) {
	f, err := l.fsys.Open(file)
	if err != nil {
		l.errs = append(l.errs, err)
		return
	}
	defer f.Close()
	d := toml.NewDecoder(f)
	d.DisallowUnknownFields()
	err = d.Decode(into)
	var unknown *toml.StrictMissingError
	var bad *toml.DecodeError
	switch {
	case err == nil:
	case errors.As(err, &unknown):
		l.errs = append(l.errs, fmt.Errorf("%s: 知らない欄がある\n%s", file, unknown.String()))
	case errors.As(err, &bad):
		row, col := bad.Position()
		l.errs = append(l.errs, fmt.Errorf("%s: %d 行目 %d 文字目: %w", file, row, col, bad))
	default:
		l.errs = append(l.errs, fmt.Errorf("%s: %w", file, err))
	}
}

// index は ID で引ける表を作り、空の ID と重複を記録する。
func index[K ~string, T any](l *loader, file, kind string, items []T, id func(T) K) map[K]T {
	m := make(map[K]T, len(items))
	for i, it := range items {
		k := id(it)
		if k == "" {
			l.fail(file, kind, "", "%d 番目の ID が空", i+1)
			continue
		}
		if _, dup := m[k]; dup {
			l.fail(file, kind, string(k), "ID が重複している")
		}
		m[k] = it
	}
	return m
}
