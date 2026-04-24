package box2go

import (
	"fmt"
	"strings"

	"github.com/MortezaAsghariVostakolai/box2go/swig"
)

func PrettyPrint(a any, depth int) (string, error) {
	indent := func(d int) string { return strings.Repeat(" ", d*4) }

	// prevent deep recursion
	if depth > 3 {
		return "...", nil
	}

	switch v := a.(type) {
	case *Body:
		b := v
		var sb strings.Builder
		sb.WriteString("b2Body(")
		sb.WriteString("\n")
		base := indent(depth + 1)
		// basic scalar/boolean fields
		sb.WriteString(fmt.Sprintf("%sactive=%v,\n", base, b.b2.IsActive()))
		sb.WriteString(fmt.Sprintf("%sangle=%v,\n", base, b.b2.GetAngle()))
		sb.WriteString(fmt.Sprintf("%sangularDamping=%v,\n", base, b.b2.GetAngularDamping()))
		sb.WriteString(fmt.Sprintf("%sangularVelocity=%v,\n", base, b.b2.GetAngularVelocity()))
		sb.WriteString(fmt.Sprintf("%sawake=%v,\n", base, b.b2.IsAwake()))
		sb.WriteString(fmt.Sprintf("%sbullet=%v,\n", base, b.b2.IsBullet()))

		// fixtures (count)
		fixtures := []string{}
		fi := b.b2.GetFixtureList()
		for fi != nil {
			// GetFixtureList returns B2Fixture (head of linked list)
			if f, ok := fi.(swig.B2Fixture); f != nil && ok {
				fixtures = append(fixtures, "b2Fixture(...)")
				// fi = f.GetNext()
				fi = nil
			}
		}
		sb.WriteString(fmt.Sprintf("%sfixtures=%v,\n", base, fixtures))

		sb.WriteString(fmt.Sprintf("%sinertia=%v,\n", base, b.b2.GetInertia()))

		// joints (count or basic info)
		joints := []string{}
		ji := b.b2.GetJointList()
		for ji != nil {
			if j, ok := ji.(swig.B2JointEdge); j != nil && ok {
				// iterate linked list via GetNext on joint edge
				joints = append(joints, "b2Joint(...)")
				// ji = j.GetNext()
				ji = nil
			}
		}
		sb.WriteString(fmt.Sprintf("%sjoints=%v,\n", base, joints))

		lv := b.b2.GetLinearVelocity()
		sb.WriteString(fmt.Sprintf("%slinearVelocity=b2Vec2(%v,%v),\n", base, lv.GetX(), lv.GetY()))
		lc := b.b2.GetLocalCenter()
		sb.WriteString(fmt.Sprintf("%slocalCenter=b2Vec2(%v,%v),\n", base, lc.GetX(), lc.GetY()))
		sb.WriteString(fmt.Sprintf("%smass=%v,\n", base, b.b2.GetMass()))
		pos := b.b2.GetPosition()
		sb.WriteString(fmt.Sprintf("%sposition=b2Vec2(%v,%v),\n", base, pos.GetX(), pos.GetY()))
		sb.WriteString(fmt.Sprintf("%ssleepingAllowed=%v,\n", base, b.b2.IsSleepingAllowed()))
		sb.WriteString(fmt.Sprintf("%stype=%v,\n", base, b.b2.GetType()))
		sb.WriteString(fmt.Sprintf("%suserData=%v,\n", base, b.b2.GetUserData()))
		wc := b.b2.GetWorldCenter()
		sb.WriteString(fmt.Sprintf("%sworldCenter=b2Vec2(%v,%v),\n", base, wc.GetX(), wc.GetY()))

		sb.WriteString(indent(depth))
		sb.WriteString(")")
		return sb.String(), nil

	case *RevoluteJoint:
		j := v
		var sb strings.Builder
		sb.WriteString("b2RevoluteJoint(")
		sb.WriteString("\n")
		base := indent(depth + 1)
		a := j.b2.GetAnchorA()
		b := j.b2.GetAnchorB()
		sb.WriteString(fmt.Sprintf("%sanchorA=b2Vec2(%v,%v),\n", base, a.GetX(), a.GetY()))
		sb.WriteString(fmt.Sprintf("%sanchorB=b2Vec2(%v,%v),\n", base, b.GetX(), b.GetY()))
		sb.WriteString(fmt.Sprintf("%sangle=%v,\n", base, j.b2.GetJointAngle()))
		// bodies: include minimal info to avoid recursion
		bodyA := j.b2.GetBodyA()
		bodyB := j.b2.GetBodyB()
		if depth < 2 {
			sA, _ := PrettyPrint(bodyA, depth+1)
			sB, _ := PrettyPrint(bodyB, depth+1)
			sb.WriteString(fmt.Sprintf("%sbodyA=%s,\n", base, sA))
			sb.WriteString(fmt.Sprintf("%sbodyB=%s,\n", base, sB))
		} else {
			sb.WriteString(fmt.Sprintf("%sbodyA=b2Body(...),\n", base))
			sb.WriteString(fmt.Sprintf("%sbodyB=b2Body(...),\n", base))
		}
		sb.WriteString(fmt.Sprintf("%slowerLimit=%v,\n", base, j.b2.GetLowerLimit()))
		sb.WriteString(fmt.Sprintf("%supperLimit=%v,\n", base, j.b2.GetUpperLimit()))
		sb.WriteString(fmt.Sprintf("%smaxMotorTorque=%v,\n", base, j.b2.GetMaxMotorTorque()))
		sb.WriteString(fmt.Sprintf("%smotorSpeed=%v,\n", base, j.b2.GetMotorSpeed()))
		sb.WriteString(fmt.Sprintf("%sspeed=%v,\n", base, j.b2.GetJointSpeed()))
		sb.WriteString(fmt.Sprintf("%stype=%v,\n", base, j.b2.GetType()))
		sb.WriteString(fmt.Sprintf("%suserData=%v,\n", base, j.b2.GetUserData()))
		sb.WriteString(indent(depth))
		sb.WriteString(")")
		return sb.String(), nil
	default:
		return "", fmt.Errorf("unknown type: %T", a)
	}
}
