// simulate は、自動で大量に戦わせ、数値を集計する。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/komini532/extendweb/server/internal/content"
	"github.com/komini532/extendweb/server/internal/sim"
)

func main() {
	dir := flag.String("content", "../content", "定義ファイルの場所")
	runs := flag.Int("runs", 5000, "条件ごとのセッションの回数")
	seed := flag.Uint64("seed", 1, "乱数の種")
	out := flag.String("out", "../docs/rpg/reports/stage1-data.md", "書き出す先。- なら標準出力")
	flag.Parse()
	if err := simulate(*dir, *runs, *seed, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func simulate(dir string, runs int, seed uint64, out string) error {
	if runs < 1 {
		return fmt.Errorf("-runs は 1 以上にする: %d", runs)
	}
	c, err := content.Load(os.DirFS(dir))
	if err != nil {
		return err
	}
	if out == "-" {
		return sim.WriteReport(os.Stdout, c, runs, seed)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := sim.WriteReport(f, c, runs, seed); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
