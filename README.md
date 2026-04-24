# box2go

Go wrapper for the [Box2D](https://box2d.org/) v2.3.0 C++ physics engine,
via SWIG. Provides idiomatic Go types that wrap the underlying Box2D
simulation: worlds, bodies, fixtures, joints, collision detection,
contact callbacks, and raycasting.

Built as the physics backend for [gomnasium](https://github.com/MortezaAsghariVostakolai/gomnasium),
a pure-Go port of the Gymnasium reinforcement learning API.

## Installation

```
go get github.com/MortezaAsghariVostakolai/box2go
```

## Building

box2go wraps Box2D v2.3.0 via SWIG and CGo. Users must compile Box2D locally.

**Prerequisites:** g++ (SWIG is optional — pre-generated bindings are included)

```bash
# Build Box2D and compile the Go package
make setup
make build
```

If you modify `swig/swig.i`, regenerate the bindings:

```bash
# Requires SWIG
make swig/swig.go
```

## Quick start

```go
package main

import "github.com/MortezaAsghariVostakolai/box2go"

func main() {
    // Create a world with gravity
    world := box2go.NewWorld(box2go.Vec2{X: 0, Y: -10})
    defer world.Destroy()

    // Create a dynamic body
    body := world.CreateBody(box2go.BodyDef{
        Type:     box2go.BodyTypeDynamic,
        Position: box2go.Vec2{X: 0, Y: 4},
    })

    // Add a box shape
    body.CreateFixture(box2go.FixtureDef{
        Shape:    box2go.Box{Hx: 0.5, Hy: 0.5},
        Density:  1.0,
        Friction: 0.3,
    })

    // Simulate
    world.Step(1.0/60, 8, 3)

    // Read back position
    pos := body.Position()
    println(pos.X, pos.Y)
}
```

## Features

| Feature | Status |
|---|---|
| World creation and stepping | ✅ |
| Dynamic, static, kinematic bodies | ✅ |
| Box, circle, polygon, and edge shapes | ✅ |
| Fixtures with density, friction, restitution | ✅ |
| Collision filtering (category/mask bits) | ✅ |
| Revolute joints with motor control | ✅ |
| Contact listener callbacks | ✅ |
| Raycasting | ✅ |
| Body mass, velocity, position queries | ✅ |


## Scope

box2go wraps only the Box2D API surface needed by [gomnasium](https://github.com/MortezaAsghariVostakolai/gomnasium). It is not
an exhaustive 1:1 binding — idiomatic Go types and methods were added
as required by the BipedalWalker and LunarLander environments.

However, the underlying SWIG-generated bindings in the `swig/` package
expose the full Box2D C++ API. If you need a type or method not yet
wrapped, you can access it directly via the `swig` package while using
box2go's higher-level types alongside it. See the source for examples
of how the existing wrappers bridge between the two layers.

Contributions to expand the idiomatic API surface are welcome.

## Architecture

```
┌─────────────────────────┐
│  Your Go application    │
├─────────────────────────┤
│  box2go (Go API)        │  ← idiomatic Go types
├─────────────────────────┤
│  swig/ (SWIG bindings)  │  ← auto-generated CGo glue
├─────────────────────────┤
│  libBox2D.a (C++)       │  ← Box2D v2.3.0, built locally
└─────────────────────────┘
```

## Makefile targets

| Target | Description |
|---|---|
| `make setup` | Build Box2D static library (requires g++) |
| `make build` | Compile the Go package |
| `make test` | Run tests |
| `make clean` | Remove build artifacts |

## License

MIT — see [LICENSE](LICENSE) file.

## Related

- [gomnasium](https://github.com/MortezaAsghariVostakolai/gomnasium) — Pure-Go Gymnasium RL environments using box2go for physics
- [Box2D](https://box2d.org/) — The original C++ physics engine