package filters

import (
	"fmt"
	"testing"

	"github.com/DavidEsdrs/image-processing/logger"
)

const blurTolerance = 1

func TestBlurMatchesLegacy(t *testing.T) {
	sizes := [][2]int{{16, 16}, {37, 29}, {64, 48}, {100, 7 + 9}}
	kernels := []int{1, 3, 4, 5, 7, 8, 15}
	sigmas := []float64{0.8, 3}
	log := logger.NewLogger(false)

	worst := 0
	for _, sz := range sizes {
		for _, k := range kernels {
			for _, s := range sigmas {
				name := fmt.Sprintf("%dx%d/k=%d/s=%.1f", sz[0], sz[1], k, s)
				t.Run(name, func(t *testing.T) {
					a := randomQuad(sz[0], sz[1], 42)
					b := a.Clone()

					old, _ := newLegacyBlurFilter(log, s, k)
					cur, _ := NewBlurFilter(log, s, k)
					if err := old.Execute(a); err != nil {
						t.Fatal(err)
					}
					if err := cur.Execute(b); err != nil {
						t.Fatal(err)
					}

					pa, pb := a.GetUnderlyingSlice(), b.GetUnderlyingSlice()
					for i := range pa {
						d := int(pa[i]) - int(pb[i])
						if d < 0 {
							d = -d
						}
						if d > worst {
							worst = d
						}
						if d > blurTolerance {
							t.Fatalf("byte %d differs: legacy=%d new=%d (tolerance %d)", i, pa[i], pb[i], blurTolerance)
						}
					}
				})
			}
		}
	}
	t.Logf("max per-channel difference vs legacy: %d (tolerance %d)", worst, blurTolerance)
}
