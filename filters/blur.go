package filters

import (
	"github.com/DavidEsdrs/image-processing/logger"
	"github.com/DavidEsdrs/image-processing/quad"
	"github.com/DavidEsdrs/image-processing/utils"
)

type BlurFilter struct {
	l          logger.Logger
	sigma      float64
	kernelSize int // this will define how blurry the image is
	kernel     utils.Kernel
}

func NewBlurFilter(l logger.Logger, sigma float64, kernelSize int) (BlurFilter, error) {
	kernel := utils.GaussianKernel(kernelSize, sigma)
	if sigma == 1 {
		sigma = float64(kernelSize) / 2
	}
	bf := BlurFilter{l: l, sigma: sigma, kernelSize: kernelSize, kernel: kernel}
	return bf, nil
}

func (bf BlurFilter) Execute(img *quad.Quad) error {
	height := img.Rows
	width := img.Cols
	if width == 0 || height == 0 {
		return nil
	}

	p := bf.kernelSize / 2
	K := bf.kernel.Size
	kdata := bf.kernel.Data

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

	parallelRows(height, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			sy := fixed(y - p)
			ey := y + p
			if ey > height-1 {
				ey = height - 1
			}
			for x := 0; x < width; x++ {
				sx := fixed(x - p)
				ex := x + p
				if ex > width-1 {
					ex = width - 1
				}

				var rn, gn, bn, an uint32
				for yy := sy; yy <= ey; yy++ {
					krow := kdata[(yy-sy)*K : (yy-sy)*K+K]
					srow := src[rowMap[yy]*width*4:]
					for xx := sx; xx <= ex; xx++ {
						w := krow[xx-sx]
						px := srow[colMap[xx]*4 : colMap[xx]*4+4 : colMap[xx]*4+4]
						rn += uint32(float64(uint32(px[0])*257) * w)
						gn += uint32(float64(uint32(px[1])*257) * w)
						bn += uint32(float64(uint32(px[2])*257) * w)
						an += uint32(float64(uint32(px[3])*257) * w)
					}
				}

				o := (y*width + x) * 4
				dst[o] = uint8(rn >> 8)
				dst[o+1] = uint8(gn >> 8)
				dst[o+2] = uint8(bn >> 8)
				dst[o+3] = uint8(an >> 8)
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
