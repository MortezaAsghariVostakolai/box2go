package box2go

import "github.com/MortezaAsghariVostakolai/box2go/swig"

var (
	BodyTypeStatic    = BodyType(swig.B2_staticBody)
	BodyTypeKinematic = BodyType(swig.B2_kinematicBody)
	BodyTypeDynamic   = BodyType(swig.B2_dynamicBody)
)

type BodyType swig.B2BodyType

func DefaultBodyDef() BodyDef {
	return BodyDef{
		Type:         BodyTypeStatic,
		AllowSleep:   true,
		Awake:        true,
		Active:       true,
		GravityScale: 1.0,
	}
}

type BodyDef struct {
	Type            BodyType
	Position        Vec2
	Angle           float64
	LinearVelocity  Vec2
	AngularVelocity float64
	LinearDamping   float64
	AngularDamping  float64
	AllowSleep      bool
	Awake           bool
	FixedRotation   bool
	Bullet          bool
	Active          bool
	GravityScale    float64
}

func (a BodyDef) ToB2() swig.B2BodyDef {
	b := swig.NewB2BodyDef()
	b.SetXtype(swig.B2BodyType(a.Type))
	b.GetPosition().Set(float32(a.Position.X), float32(a.Position.Y))
	b.SetAngle(float32(a.Angle))
	b.GetLinearVelocity().Set(float32(a.LinearVelocity.X), float32(a.LinearVelocity.Y))
	b.SetAngularVelocity(float32(a.AngularVelocity))
	b.SetLinearDamping(float32(a.LinearDamping))
	b.SetAngularDamping(float32(a.AngularDamping))
	b.SetAllowSleep(a.AllowSleep)
	b.SetAwake(a.Awake)
	b.SetFixedRotation(a.FixedRotation)
	b.SetBullet(a.Bullet)
	b.SetActive(a.Active)
	b.SetGravityScale(float32(a.GravityScale))
	return b
}

type Body struct {
	b2 swig.B2Body
}

func (a Body) Is(b Body) bool {
	return a.b2.Swigcptr() == b.b2.Swigcptr()
}

func (a Body) Position() Vec2 {
	p := a.b2.GetPosition()
	return Vec2{
		X: float64(p.GetX()),
		Y: float64(p.GetY()),
	}
}

func (a Body) Angle() float64 {
	return float64(a.b2.GetAngle())
}

func (a Body) LinearVelocity() Vec2 {
	v := a.b2.GetLinearVelocity()
	return Vec2{
		X: float64(v.GetX()),
		Y: float64(v.GetY()),
	}
}

func (a Body) AngularVelocity() float64 {
	return float64(a.b2.GetAngularVelocity())
}

func (a Body) CreateFixture(fxDef FixtureDef) Fixture {
	fxds := fxDef.ToB2()
	defer swig.DeleteB2FixtureDef(fxds)
	return Fixture{b2: a.b2.CreateFixture(fxds)}
}

func (a Body) ApplyForceToCenter(force Vec2, wake bool) {
	fs := force.ToB2()
	defer swig.DeleteB2Vec2(fs)
	a.b2.ApplyForceToCenter(fs, wake)
}

func (a Body) ApplyTorque(torque float64, wake bool) {
	a.b2.ApplyTorque(float32(torque), wake)
}

func (a Body) ApplyLinearImpulse(pow, pos Vec2, wake bool) {
	powb2 := pow.ToB2()
	defer swig.DeleteB2Vec2(powb2)
	posb2 := pos.ToB2()
	defer swig.DeleteB2Vec2(posb2)
	a.b2.ApplyLinearImpulse(powb2, posb2, wake)
}

func (a Body) Awake() bool {
	return a.b2.IsAwake()
}

func (a Body) Mass() MassData {
	smd := swig.NewB2MassData()
	defer swig.DeleteB2MassData(smd)
	a.b2.GetMassData(smd)
	center := smd.GetCenter()
	return MassData{
		Mass:   float64(smd.GetMass()),
		Center: Vec2{X: float64(center.GetX()), Y: float64(center.GetY())},
		I:      float64(smd.GetI()),
	}
}
