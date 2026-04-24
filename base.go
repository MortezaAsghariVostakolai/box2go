package box2go

import (
	"unsafe"

	"github.com/MortezaAsghariVostakolai/box2go/swig"
)

type Vec2 struct {
	X, Y float64
}

func (a Vec2) Mul(v float64) Vec2 {
	a.X *= v
	a.Y *= v
	return a
}

func (a Vec2) Div(v float64) Vec2 {
	return a.Mul(1.0 / v)
}

func (a Vec2) ToB2() swig.B2Vec2 {
	return swig.NewB2Vec2(float32(a.X), float32(a.Y))
}

type Vertices []Vec2

func (a Vertices) Mul(v float64) Vertices {
	b := make(Vertices, len(a))
	for i := range b {
		b[i] = a[i].Mul(v)
	}
	return b
}

func (a Vertices) Div(v float64) Vertices {
	return a.Mul(1.0 / v)
}

func (a Vertices) ToB2() uintptr {
	type f32V2 struct{ X, Y float32 }
	size := len(a) * int(unsafe.Sizeof(f32V2{}))
	cptr := swig.Swig_malloc(size)
	float32Slice := unsafe.Slice((*f32V2)(unsafe.Pointer(cptr)), len(a))
	for i, v := range a {
		float32Slice[i].X = float32(v.X)
		float32Slice[i].Y = float32(v.Y)
	}
	return cptr
}

type Transform struct{}
