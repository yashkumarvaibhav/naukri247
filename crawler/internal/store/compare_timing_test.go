package store

import (
	"slices"
	"testing"
)

type pairedTimingResult struct {
	base    []float64
	cand    []float64
	baseMed float64
	candMed float64
	limit   float64
	retried bool
	ok      bool
}

func medianFloat(xs []float64) float64 {
	s := slices.Clone(xs)
	slices.Sort(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// measureABBA runs blocks of A B B A observations (false=base, true=candidate).
func measureABBA(blocks int, sample func(candidate bool) float64) (base, cand []float64) {
	for range blocks {
		base = append(base, sample(false))
		cand = append(cand, sample(true))
		cand = append(cand, sample(true))
		base = append(base, sample(false))
	}
	return base, cand
}

func evalPaired(base, cand []float64, limit func(baseMedian float64) float64, retried bool) pairedTimingResult {
	baseMed := medianFloat(base)
	candMed := medianFloat(cand)
	lim := limit(baseMed)
	return pairedTimingResult{
		base:    base,
		cand:    cand,
		baseMed: baseMed,
		candMed: candMed,
		limit:   lim,
		retried: retried,
		ok:      candMed <= lim,
	}
}

// compareABBA measures base and candidate in A B B A blocks and compares their
// medians against limit(baseMedian). Before failing, it measures retryBlocks
// additional A B B A blocks and decides on all observations together.
func compareABBA(
	initialBlocks, retryBlocks int,
	sample func(candidate bool) float64,
	limit func(baseMedian float64) float64,
) pairedTimingResult {
	base, cand := measureABBA(initialBlocks, sample)
	res := evalPaired(base, cand, limit, false)
	if res.ok || retryBlocks <= 0 {
		return res
	}
	moreBase, moreCand := measureABBA(retryBlocks, sample)
	base = append(base, moreBase...)
	cand = append(cand, moreCand...)
	return evalPaired(base, cand, limit, true)
}

func TestCompareABBA(t *testing.T) {
	fivePercent := func(base float64) float64 { return base * 1.05 }

	t.Run("order and no retry on pass", func(t *testing.T) {
		var order []bool
		res := compareABBA(2, 4, func(cand bool) float64 {
			order = append(order, cand)
			if cand {
				return 102
			}
			return 100
		}, fivePercent)
		want := []bool{false, true, true, false, false, true, true, false}
		if !slices.Equal(order, want) {
			t.Fatalf("order=%v want=%v", order, want)
		}
		if !res.ok || res.retried || len(res.base) != 4 || len(res.cand) != 4 {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("median preserves input and handles odd and even", func(t *testing.T) {
		odd := []float64{30, 10, 20}
		if got := medianFloat(odd); got != 20 {
			t.Fatalf("odd median=%v want 20", got)
		}
		if !slices.Equal(odd, []float64{30, 10, 20}) {
			t.Fatalf("input mutated: %v", odd)
		}
		if got := medianFloat([]float64{40, 10, 30, 20}); got != 25 {
			t.Fatalf("even median=%v want 25", got)
		}
	})

	t.Run("equal sides with noise and drift pass", func(t *testing.T) {
		noise := []float64{-6, 8, -3, 7, 1, -5, 4, -8, 2, -4, 6, -2, 5, -7, 3, -1}
		baseIdx, candIdx := 0, 0
		step := 0
		res := compareABBA(3, 5, func(cand bool) float64 {
			drift := float64(step) * 2.5
			step++
			if cand {
				v := 100 + drift + noise[candIdx%len(noise)]
				candIdx++
				return v
			}
			v := 100 + drift + noise[baseIdx%len(noise)]
			baseIdx++
			return v
		}, fivePercent)
		if !res.ok {
			t.Fatalf("equal sides with noise failed: %+v", res)
		}
	})

	t.Run("transient spike retries and passes on all values", func(t *testing.T) {
		baseVals := []float64{100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100}
		candVals := []float64{110, 112, 111, 108, 101, 100, 100, 101, 99, 100, 102, 99, 101, 100, 99, 101}
		bi, ci := 0, 0
		res := compareABBA(3, 5, func(cand bool) float64 {
			if cand {
				v := candVals[ci]
				ci++
				return v
			}
			v := baseVals[bi]
			bi++
			return v
		}, fivePercent)
		if !res.ok || !res.retried || len(res.base) != 16 || len(res.cand) != 16 {
			t.Fatalf("expected pass after retry on all 16 values per side: %+v", res)
		}
	})

	t.Run("real 10 percent slowdown fails after retry", func(t *testing.T) {
		noise := []float64{-2, 2, -1, 1, 0, -2, 2, -1, 1, 0, -1, 2, -2, 1, 0, -1}
		bi, ci := 0, 0
		res := compareABBA(3, 5, func(cand bool) float64 {
			if cand {
				v := 110 + noise[ci%len(noise)]
				ci++
				return v
			}
			v := 100 + noise[bi%len(noise)]
			bi++
			return v
		}, fivePercent)
		if res.ok || !res.retried || len(res.base) != 16 || len(res.cand) != 16 {
			t.Fatalf("expected failure after retry on 10%% slowdown: %+v", res)
		}
	})
}
