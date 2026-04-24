package box2go

import (
	"github.com/MortezaAsghariVostakolai/box2go/swig"
)

func DefaultFixtureDef() FixtureDef {
	return FixtureDef{
		Friction: 0.2,
		Filter:   DefaultFilter(),
	}
}

func DefaultFilter() Filter {
	return Filter{
		CategoryBits: 0x0001,
		MaskBits:     0xFFFF,
	}
}

type Filter struct {
	CategoryBits uint16
	MaskBits     uint16
	GroupIndex   int16
}

func (a Filter) ToB2() swig.B2Filter {
	sf := swig.NewB2Filter()
	sf.SetCategoryBits(a.CategoryBits)
	sf.SetMaskBits(a.MaskBits)
	sf.SetGroupIndex(a.GroupIndex)
	return sf
}

type FixtureDef struct {
	Shape       Shape
	Friction    float64
	Restitution float64
	Density     float64
	IsSensor    bool
	Filter      Filter
}

func (a FixtureDef) Clone() FixtureDef {
	return FixtureDef{
		Shape:       a.Shape,
		Friction:    a.Friction,
		Restitution: a.Restitution,
		Density:     a.Density,
		IsSensor:    a.IsSensor,
		Filter:      a.Filter,
	}
}

func (a FixtureDef) ToB2() swig.B2FixtureDef {
	sfd := swig.NewB2FixtureDef()
	sh := a.Shape.ToB2()
	sfd.SetShape(sh)
	sfd.SetFriction(float32(a.Friction))
	sfd.SetRestitution(float32(a.Restitution))
	sfd.SetDensity(float32(a.Density))
	sfd.SetIsSensor(a.IsSensor)
	sf := a.Filter.ToB2()
	defer swig.DeleteB2Filter(sf)
	sfd.SetFilter(sf)
	return sfd
}

type MassData struct {
	Mass   float64
	Center Vec2
	I      float64
}

type Fixture struct {
	b2 swig.B2Fixture
}

func (f Fixture) Body() Body {
	return Body{b2: f.b2.GetBody().(swig.B2Body)}
}

func (f Fixture) Mass() MassData {
	smd := swig.NewB2MassData()
	defer swig.DeleteB2MassData(smd)
	f.b2.GetMassData(smd)
	center := smd.GetCenter()
	return MassData{
		Mass:   float64(smd.GetMass()),
		Center: Vec2{X: float64(center.GetX()), Y: float64(center.GetY())},
		I:      float64(smd.GetI()),
	}
}

func (f Fixture) CategoryBits() uint16 {
	return f.b2.GetFilterData().GetCategoryBits()
}
