package box2go

import (
	"github.com/MortezaAsghariVostakolai/box2go/swig"
)

type Shape interface {
	Type() swig.B2ShapeType
	ToB2() swig.B2Shape
}

type Circle struct {
	Radius float64
	Pos    Vec2
}

func (a Circle) Type() swig.B2ShapeType {
	return swig.B2ShapeE_circle
}

func (a Circle) ToB2() swig.B2Shape {
	shape := swig.NewB2CircleShape()
	shape.SetM_radius(float32(a.Radius))
	ps := a.Pos.ToB2()
	defer swig.DeleteB2Vec2(ps)
	shape.SetM_p(ps)
	return shape
}

// Box2D internally building a box from hx, hy will yield different values for vertices then doing it in golang
// So for box shapes we create a dedicated shape, which will deligate the vertices creation to Box2D itself
// and also do not provide a SetAsBox method to polygon shape to prevent future headaches
type Box struct {
	Hx, Hy float64
}

func (a Box) Type() swig.B2ShapeType {
	return swig.B2ShapeE_polygon
}

func (a Box) ToB2() swig.B2Shape {
	shape := swig.NewB2PolygonShape()
	shape.SetAsBox(float32(a.Hx), float32(a.Hy))
	return shape
}

type PolygonShape struct {
	Vertices Vertices
}

func (a PolygonShape) Type() swig.B2ShapeType {
	return swig.B2ShapeE_polygon
}

func (a PolygonShape) ToB2() swig.B2Shape {
	shape := swig.NewB2PolygonShape()
	sva := a.Vertices.ToB2()
	defer swig.Swig_free(sva)
	shape.Set(swig.SwigcptrB2Vec2(sva), len(a.Vertices))
	return shape
}

type EdgeShape struct {
	Ghost0  *Vec2
	Ghost1  *Vec2
	Vertex0 Vec2
	Vertex1 Vec2
}

func (a EdgeShape) Type() swig.B2ShapeType {
	return swig.B2ShapeE_edge
}

func (a EdgeShape) ToB2() swig.B2Shape {
	shape := swig.NewB2EdgeShape()
	sv0 := a.Vertex0.ToB2()
	defer swig.DeleteB2Vec2(sv0)
	sv1 := a.Vertex1.ToB2()
	defer swig.DeleteB2Vec2(sv1)
	shape.Set(sv0, sv1)
	if a.Ghost0 != nil {
		gv0 := a.Ghost0.ToB2()
		defer swig.DeleteB2Vec2(gv0)
		shape.SetM_vertex0(gv0)
	}
	if a.Ghost1 != nil {
		gv1 := a.Ghost1.ToB2()
		defer swig.DeleteB2Vec2(gv1)
		shape.SetM_vertex3(gv1)
	}
	return shape
}
