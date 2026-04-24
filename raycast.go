package box2go

import "github.com/MortezaAsghariVostakolai/box2go/swig"

type ReportFixture func(fx Fixture, point Vec2, normal Vec2, fraction float64) float64

func NewRaycastCallback(rf ReportFixture) *RaycastCallback {
	l := &RaycastCallback{
		rf: rf,
		p1: swig.NewB2Vec2(float32(0), float32(0)),
		p2: swig.NewB2Vec2(float32(0), float32(0)),
	}
	dir := swig.NewDirectorB2RayCastCallback(l)
	l.SwigcptrB2RayCastCallback = swig.SwigcptrB2RayCastCallback(dir.Swigcptr())
	return l
}

type RaycastCallback struct {
	swig.SwigcptrB2RayCastCallback
	P1, P2 Vec2
	rf     ReportFixture
	p1, p2 swig.B2Vec2
}

func (a *RaycastCallback) ReportFixture(fx swig.B2Fixture, point swig.B2Vec2, normal swig.B2Vec2, fraction float32) float32 {
	return float32(a.rf(
		Fixture{b2: fx},
		Vec2{X: float64(point.GetX()), Y: float64(point.GetY())},
		Vec2{X: float64(normal.GetX()), Y: float64(normal.GetY())},
		float64(fraction),
	))
}

func (a *RaycastCallback) Destroy() {
	if a.p1 != nil {
		swig.DeleteB2Vec2(a.p1)
		a.p1 = nil
	}
	if a.p2 != nil {
		swig.DeleteB2Vec2(a.p2)
		a.p2 = nil
	}
	if a.SwigcptrB2RayCastCallback != 0 {
		swig.DeleteB2RayCastCallback(a.SwigcptrB2RayCastCallback)
		a.SwigcptrB2RayCastCallback = 0
	}
}
