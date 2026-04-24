package box2go

import "github.com/MortezaAsghariVostakolai/box2go/swig"

type ContactListener interface {
	BeginContact(Contact)
	EndContact(Contact)
}

func wrapContactListener(cl ContactListener) swig.B2ContactListener {
	return swig.NewDirectorB2ContactListener(&contactListenerWrapper{wrapped: cl})
}

type contactListenerWrapper struct {
	wrapped ContactListener
}

func (a *contactListenerWrapper) BeginContact(contact swig.B2Contact) {
	a.wrapped.BeginContact(Contact{b2: contact})
}

func (a *contactListenerWrapper) EndContact(contact swig.B2Contact) {
	a.wrapped.EndContact(Contact{b2: contact})
}

type Contact struct {
	b2 swig.B2Contact
}

func (a Contact) FixtureA() Fixture {
	return Fixture{b2: a.b2.GetFixtureA().(swig.B2Fixture)}
}

func (a Contact) FixtureB() Fixture {
	return Fixture{b2: a.b2.GetFixtureB().(swig.B2Fixture)}
}
