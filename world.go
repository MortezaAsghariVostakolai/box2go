package box2go

import "github.com/MortezaAsghariVostakolai/box2go/swig"

func NewWorld(gravity Vec2) *World {
	g := gravity.ToB2()
	defer swig.DeleteB2Vec2(g)
	w := swig.NewB2World(g)
	return &World{
		b2:        w,
		listeners: map[ContactListener]swig.B2ContactListener{},
	}
}

type World struct {
	b2        swig.B2World
	listeners map[ContactListener]swig.B2ContactListener
}

func (w World) Step(dt float64, velIter, posIter int) {
	w.b2.Step(float32(dt), velIter, posIter)
}

func (w *World) SetContactListener(listener ContactListener) {
	wcl := wrapContactListener(listener)
	w.b2.SetContactListener(wcl)
	w.listeners[listener] = wcl
}

func (w *World) UnsetContactListener(listener ContactListener) {
	if wcl, ok := w.listeners[listener]; ok {
		swig.DeleteB2ContactListener(wcl)
	}
}

func (w World) RayCast(cb *RaycastCallback) {
	cb.p1.Set(float32(cb.P1.X), float32(cb.P1.Y))
	cb.p2.Set(float32(cb.P2.X), float32(cb.P2.Y))
	w.b2.RayCast(cb, cb.p1, cb.p2)
}

func (w World) CreateBody(bodyDef BodyDef) *Body {
	bds := bodyDef.ToB2()
	defer swig.DeleteB2BodyDef(bds)
	return &Body{b2: w.b2.CreateBody(bds)}
}

func (w World) CreateStaticBody(shape Shape) *Body {
	body := w.CreateBody(DefaultBodyDef())
	fxDef := DefaultFixtureDef()
	fxDef.Shape = shape
	body.CreateFixture(fxDef)
	return body
}

func (w World) CreateRevoluteJoint(jointDef RevoluteJointDef) *RevoluteJoint {
	jds := jointDef.ToB2()
	defer swig.DeleteB2JointDef(jds)
	return &RevoluteJoint{b2: swig.SwigcptrB2RevoluteJoint(w.b2.CreateJoint(jds).Swigcptr())}
}

func (w World) DestroyBody(b *Body) {
	w.b2.DestroyBody(b.b2)
}

func (w World) DestroyJoint(j Joint) {
	w.b2.DestroyJoint(j.B2())
}

func (w World) Destroy() {
	swig.DeleteB2World(w.b2)
}
