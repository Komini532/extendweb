// Package number は、上限つきの整数と倍率の計算を扱う。
// 途中で割らず、最後に一度だけ割って切り捨てる。
package number

import (
	"math/big"
	"math/bits"
)

// Max は、ブラウザの通常の数値で正確に扱える最大の整数。
const Max int64 = 9007199254740991

// BP は倍率の分母。1.5倍は 15000。
const BP int64 = 10000

// Product は、まだ割っていない積。
type Product struct {
	num, den big.Int
}

// New は base から始まる積を作る。
func New(base int64) *Product {
	p := &Product{}
	p.num.SetInt64(base)
	p.den.SetInt64(1)
	return p
}

// Mul は num/den を掛ける。den は正でなければならない。
func (p *Product) Mul(num, den int64) *Product {
	var v big.Int
	p.num.Mul(&p.num, v.SetInt64(num))
	p.den.Mul(&p.den, v.SetInt64(den))
	return p
}

// Floor は割って切り捨て、0〜Max に収める。
func (p *Product) Floor() int64 {
	if p.num.Sign() <= 0 {
		return 0
	}
	var q big.Int
	q.Quo(&p.num, &p.den)
	if !q.IsInt64() || q.Int64() > Max {
		return Max
	}
	return q.Int64()
}

// Add は足した結果を 0〜Max に収める。a と b は絶対値が Max 以下であること。
func Add(a, b int64) int64 {
	return min(max(a+b, 0), Max)
}

// Portion は v の bp/10000 を切り捨てて返す。
func Portion(v, bp int64) int64 {
	return New(v).Mul(bp, BP).Floor()
}

// CompareRatio は a/aMax と b/bMax を比べ、小さければ -1、等しければ 0、大きければ 1 を返す。
// 引数はすべて 0 以上であること。
func CompareRatio(a, aMax, b, bMax int64) int {
	lh, ll := bits.Mul64(uint64(a), uint64(bMax))
	rh, rl := bits.Mul64(uint64(b), uint64(aMax))
	switch {
	case lh < rh || lh == rh && ll < rl:
		return -1
	case lh == rh && ll == rl:
		return 0
	}
	return 1
}
