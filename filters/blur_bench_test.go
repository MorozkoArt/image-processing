package filters

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/DavidEsdrs/image-processing/logger"
	"github.com/DavidEsdrs/image-processing/quad"
)

func randomQuad(w, h int, seed int64) *quad.Quad {
	q := quad.NewQuad(w, h)
	rng := rand.New(rand.NewSource(seed))
	pix := q.GetUnderlyingSlice()
	for i := range pix {
		pix[i] = uint8(rng.Intn(256))
	}
	return q
}

func BenchmarkBlur(b *testing.B) {
	cases := []struct{ n, k int }{
		{512, 5}, {512, 15},
		{1024, 5}, {1024, 15},
	}
	runBlurCases(b, cases)
}

func BenchmarkBlurLarge(b *testing.B) {
	runBlurCases(b, []struct{ n, k int }{{2048, 5}, {2048, 15}})
}

func runBlurCases(b *testing.B, cases []struct{ n, k int }) {
	for _, c := range cases {
		c := c
		b.Run(fmt.Sprintf("n=%d/k=%d", c.n, c.k), func(b *testing.B) {
			img := randomQuad(c.n, c.n, 1)
			bf, _ := NewBlurFilter(logger.NewLogger(false), 3, c.k)
			b.SetBytes(int64(c.n * c.n * 4))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := bf.Execute(img); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
