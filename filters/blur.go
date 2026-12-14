package filters

import (
	"math"

	"github.com/DavidEsdrs/image-processing/logger"
	"github.com/DavidEsdrs/image-processing/quad"
	"github.com/DavidEsdrs/image-processing/utils"
)

type BlurFilter struct {
	l          logger.Logger
	sigma      float64
	kernelSize int // this will define how blurry the image is
	kernel     utils.Kernel
	k1         []float32 // normalized 1-D Gaussian (the 2-D kernel is k1 x k1)
}

func NewBlurFilter(l logger.Logger, sigma float64, kernelSize int) (BlurFilter, error) {
	kernel := utils.GaussianKernel(kernelSize, sigma)
	if sigma == 1 {
		sigma = float64(kernelSize) / 2
	}
	bf := BlurFilter{l: l, sigma: sigma, kernelSize: kernelSize, kernel: kernel, k1: separate(kernel)}
	return bf, nil
}

func separate(k utils.Kernel) []float32 {
	c := k.Size / 2
	d := math.Sqrt(k.Data[c*k.Size+c])
	g := make([]float32, k.Size)
	for j := range g {
		g[j] = float32(k.Data[c*k.Size+j] / d)
	}
	return g
}

func (bf BlurFilter) Execute(img *quad.Quad) error {
	height := img.Rows
	width := img.Cols
	if width == 0 || height == 0 {
		return nil
	}

	p := bf.kernelSize / 2

	dst := img.GetUnderlyingSlice()
	src := make([]uint8, len(dst))
	copy(src, dst)

	colMap := make([]int, width)
	for x := range colMap {
		colMap[x] = padSource(x, p, width)
	}
	rowMap := make([]int, height)
	for y := range rowMap {
		rowMap[y] = padSource(y, p, height)
	}

	k1 := bf.k1
	stride := width * 4
	tmp := make([]float32, height*stride)

	parallelRows(height, func(y0, y1 int) {
		for r := y0; r < y1; r++ {
			srow := src[r*stride : (r+1)*stride]
			trow := tmp[r*stride : (r+1)*stride]
			for x := 0; x < width; x++ {
				sx := fixed(x - p)
				ex := x + p
				if ex > width-1 {
					ex = width - 1
				}

				var f0, f1, f2, f3 float32
				for xx := sx; xx <= ex; xx++ {
					w := k1[xx-sx]
					px := srow[colMap[xx]*4 : colMap[xx]*4+4 : colMap[xx]*4+4]
					f0 += w * float32(px[0])
					f1 += w * float32(px[1])
					f2 += w * float32(px[2])
					f3 += w * float32(px[3])
				}
				o := x * 4
				trow[o], trow[o+1], trow[o+2], trow[o+3] = f0, f1, f2, f3
			}
		}
	})

	kv := make([]float32, len(k1))
	for i, w := range k1 {
		kv[i] = w * 257
	}

	parallelRows(height, func(y0, y1 int) {
		acc := make([]float32, stride)
		for y := y0; y < y1; y++ {
			sy := fixed(y - p)
			ey := y + p
			if ey > height-1 {
				ey = height - 1
			}
			for i := range acc {
				acc[i] = 0
			}
			for yy := sy; yy <= ey; yy++ {
				w := kv[yy-sy]
				h := tmp[rowMap[yy]*stride : rowMap[yy]*stride+stride]
				h = h[:len(acc)]
				for i, v := range h {
					acc[i] += w * v
				}
			}
			out := dst[y*stride : (y+1)*stride]
			for i, v := range acc {
				out[i] = uint8(uint32(v) >> 8)
			}
		}
	})

	return nil
}

func padSource(i, p, n int) int {
	switch {
	case i < p:
		return 0
	case i == p:
		return n - 1
	default:
		return i - p
	}
}

func fixed(x int) int {
	if x < 0 {
		return 0
	}
	return x
}
