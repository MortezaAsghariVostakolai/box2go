/* swig.i - SWIG interface for Box2D C++ physics engine to Go */

%module(directors="1") swig


// Enable directors for callback/abstract classes to allow overriding in Go
%feature("director") b2DestructionListener;
%feature("director") b2ContactFilter;
%feature("director") b2ContactListener;
%feature("director") b2QueryCallback;
%feature("director") b2RayCastCallback;
%feature("director") b2Draw;

// Wrapper includes (for generated C++ shim code)
%{
// Common
#include "Box2D/Common/b2Settings.h"
#include "Box2D/Common/b2BlockAllocator.h"
#include "Box2D/Common/b2GrowableStack.h"
#include "Box2D/Common/b2Math.h"
#include "Box2D/Common/b2StackAllocator.h"
#include "Box2D/Common/b2Timer.h"
#include "Box2D/Common/b2Draw.h"

// Collision
#include "Box2D/Collision/b2Collision.h"
#include "Box2D/Collision/b2Distance.h"
#include "Box2D/Collision/b2BroadPhase.h"
#include "Box2D/Collision/b2DynamicTree.h"
#include "Box2D/Collision/b2TimeOfImpact.h"

// Shapes
#include "Box2D/Collision/Shapes/b2Shape.h"
#include "Box2D/Collision/Shapes/b2CircleShape.h"
#include "Box2D/Collision/Shapes/b2EdgeShape.h"
#include "Box2D/Collision/Shapes/b2ChainShape.h"
#include "Box2D/Collision/Shapes/b2PolygonShape.h"

// Dynamics
#include "Box2D/Dynamics/b2Island.h"
#include "Box2D/Dynamics/b2TimeStep.h"
#include "Box2D/Dynamics/b2Body.h"
#include "Box2D/Dynamics/b2Fixture.h"
#include "Box2D/Dynamics/b2WorldCallbacks.h"
#include "Box2D/Dynamics/b2ContactManager.h"
#include "Box2D/Dynamics/b2World.h"

// Contacts
#include "Box2D/Dynamics/Contacts/b2Contact.h"
#include "Box2D/Dynamics/Contacts/b2ContactSolver.h"
#include "Box2D/Dynamics/Contacts/b2CircleContact.h"
#include "Box2D/Dynamics/Contacts/b2PolygonContact.h"
#include "Box2D/Dynamics/Contacts/b2PolygonAndCircleContact.h"
#include "Box2D/Dynamics/Contacts/b2EdgeAndCircleContact.h"
#include "Box2D/Dynamics/Contacts/b2EdgeAndPolygonContact.h"
#include "Box2D/Dynamics/Contacts/b2ChainAndCircleContact.h"
#include "Box2D/Dynamics/Contacts/b2ChainAndPolygonContact.h"

// Joints
#include "Box2D/Dynamics/Joints/b2Joint.h"
#include "Box2D/Dynamics/Joints/b2DistanceJoint.h"
#include "Box2D/Dynamics/Joints/b2FrictionJoint.h"
#include "Box2D/Dynamics/Joints/b2GearJoint.h"
#include "Box2D/Dynamics/Joints/b2MotorJoint.h"
#include "Box2D/Dynamics/Joints/b2MouseJoint.h"
#include "Box2D/Dynamics/Joints/b2PrismaticJoint.h"
#include "Box2D/Dynamics/Joints/b2PulleyJoint.h"
#include "Box2D/Dynamics/Joints/b2RevoluteJoint.h"
#include "Box2D/Dynamics/Joints/b2RopeJoint.h"
#include "Box2D/Dynamics/Joints/b2WeldJoint.h"
#include "Box2D/Dynamics/Joints/b2WheelJoint.h"

#include "Box2D/Box2D.h"
%}

// Common
%include "Box2D/Common/b2Settings.h"
%include "Box2D/Common/b2BlockAllocator.h"
%include "Box2D/Common/b2GrowableStack.h"
%include "Box2D/Common/b2Math.h"
%include "Box2D/Common/b2StackAllocator.h"
%include "Box2D/Common/b2Timer.h"
%include "Box2D/Common/b2Draw.h"

// Collision
%include "Box2D/Collision/b2Collision.h"
%include "Box2D/Collision/b2Distance.h"
%include "Box2D/Collision/b2BroadPhase.h"
%include "Box2D/Collision/b2DynamicTree.h"
%include "Box2D/Collision/b2TimeOfImpact.h"

// Shapes
%include "Box2D/Collision/Shapes/b2Shape.h"
%include "Box2D/Collision/Shapes/b2CircleShape.h"
%include "Box2D/Collision/Shapes/b2EdgeShape.h"
%include "Box2D/Collision/Shapes/b2ChainShape.h"
%include "Box2D/Collision/Shapes/b2PolygonShape.h"

// Dynamics
%include "Box2D/Dynamics/b2Island.h"
%include "Box2D/Dynamics/b2TimeStep.h"
%include "Box2D/Dynamics/b2Body.h"
%include "Box2D/Dynamics/b2Fixture.h"
%include "Box2D/Dynamics/b2WorldCallbacks.h"
%include "Box2D/Dynamics/b2ContactManager.h"
%include "Box2D/Dynamics/b2World.h"

// Contacts
%include "Box2D/Dynamics/Contacts/b2Contact.h"
%include "Box2D/Dynamics/Contacts/b2ContactSolver.h"
%include "Box2D/Dynamics/Contacts/b2CircleContact.h"
%include "Box2D/Dynamics/Contacts/b2PolygonContact.h"
%include "Box2D/Dynamics/Contacts/b2PolygonAndCircleContact.h"
%include "Box2D/Dynamics/Contacts/b2EdgeAndCircleContact.h"
%include "Box2D/Dynamics/Contacts/b2EdgeAndPolygonContact.h"
%include "Box2D/Dynamics/Contacts/b2ChainAndCircleContact.h"
%include "Box2D/Dynamics/Contacts/b2ChainAndPolygonContact.h"

// Joints
%include "Box2D/Dynamics/Joints/b2Joint.h"
%include "Box2D/Dynamics/Joints/b2DistanceJoint.h"
%include "Box2D/Dynamics/Joints/b2FrictionJoint.h"
%include "Box2D/Dynamics/Joints/b2GearJoint.h"
%include "Box2D/Dynamics/Joints/b2MotorJoint.h"
%include "Box2D/Dynamics/Joints/b2MouseJoint.h"
%include "Box2D/Dynamics/Joints/b2PrismaticJoint.h"
%include "Box2D/Dynamics/Joints/b2PulleyJoint.h"
%include "Box2D/Dynamics/Joints/b2RevoluteJoint.h"
%include "Box2D/Dynamics/Joints/b2RopeJoint.h"
%include "Box2D/Dynamics/Joints/b2WeldJoint.h"
%include "Box2D/Dynamics/Joints/b2WheelJoint.h"

// Umbrella header last (optional, for any missed globals)
%include "Box2D/Box2D.h"