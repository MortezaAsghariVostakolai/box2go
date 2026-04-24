package box2go

import "github.com/MortezaAsghariVostakolai/box2go/swig"

type JointDef interface {
	ToB2() swig.B2JointDef
}

var (
	JointTypeRevolute  JointType = JointType(swig.E_revoluteJoint)
	JointTypePrismatic JointType = JointType(swig.E_prismaticJoint)
	JointTypeDistance  JointType = JointType(swig.E_distanceJoint)
	JointTypePully     JointType = JointType(swig.E_pulleyJoint)
	JointTypeMouse     JointType = JointType(swig.E_mouseJoint)
	JointTypeGrear     JointType = JointType(swig.E_gearJoint)
	JointTypeWheel     JointType = JointType(swig.E_wheelJoint)
	JointTypeWeld      JointType = JointType(swig.E_weldJoint)
	JointTypeFriction  JointType = JointType(swig.E_frictionJoint)
	JointTypeRope      JointType = JointType(swig.E_ropeJoint)
	JointTypeMotor     JointType = JointType(swig.E_motorJoint)
)

type JointType swig.B2JointType

type RevoluteJointDef struct {
	BodyA            *Body
	BodyB            *Body
	CollideConnected bool
	LocalAnchorA     Vec2
	LocalAnchorB     Vec2
	ReferenceAngle   float64
	EnableLimit      bool
	LowerAngle       float64
	UpperAngle       float64
	EnableMotor      bool
	MotorSpeed       float64
	MaxMotorTorque   float64
}

func (a RevoluteJointDef) ToB2() swig.B2JointDef {
	rjs := swig.NewB2RevoluteJointDef()
	rjs.SetXtype(swig.B2JointType(JointTypeRevolute))
	rjs.SetBodyA(a.BodyA.b2)
	rjs.SetBodyB(a.BodyB.b2)
	rjs.SetCollideConnected(a.CollideConnected)
	vsa := a.LocalAnchorA.ToB2()
	defer swig.DeleteB2Vec2(vsa)
	rjs.SetLocalAnchorA(vsa)
	vsb := a.LocalAnchorB.ToB2()
	defer swig.DeleteB2Vec2(vsb)
	rjs.SetLocalAnchorB(vsb)
	rjs.SetReferenceAngle(float32(a.ReferenceAngle))
	rjs.SetEnableLimit(a.EnableLimit)
	rjs.SetLowerAngle(float32(a.LowerAngle))
	rjs.SetUpperAngle(float32(a.UpperAngle))
	rjs.SetEnableMotor(a.EnableMotor)
	rjs.SetMotorSpeed(float32(a.MotorSpeed))
	rjs.SetMaxMotorTorque(float32(a.MaxMotorTorque))
	return rjs
}

type Joint interface {
	Type() JointType
	B2() swig.B2Joint
}

type RevoluteJoint struct {
	b2 swig.B2RevoluteJoint
}

func (a RevoluteJoint) Type() JointType {
	return JointTypeRevolute
}

func (a RevoluteJoint) B2() swig.B2Joint {
	return a.b2
}

func (a RevoluteJoint) SetMotorSpeed(b float64) {
	a.b2.SetMotorSpeed(float32(b))
}

func (a RevoluteJoint) SetMaxMotorTorque(b float64) {
	a.b2.SetMaxMotorTorque(float32(b))
}

func (a RevoluteJoint) JointAngle() float64 {
	return float64(a.b2.GetJointAngle())
}

func (a RevoluteJoint) JointSpeed() float64 {
	return float64(a.b2.GetJointSpeed())
}
