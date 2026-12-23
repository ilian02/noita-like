# noita-like

A small falling-sand sandbox written in Go with [Ebitengine](https://ebitengine.org/). It's a project for learning Go.

## Run it

```sh
go run .
go test ./...
```

**Controls:** left mouse paints, right mouse erases, `Space` shakes the world: stone sinks below sand, water sloshes and splashes, and gases get tossed around.
Pick a material by clicking its swatch in the left panel, or with keys `1` sand, `2` stone, `3` wood, `4` fire, `5` water.

**Materials:**

| Material | Behavior |
| --- | --- |
| Sand, stone | Powders: fall and pile up; sink through water |
| Wood | Static; catches fire from neighboring flames |
| Fire | Burns in place, spreads to wood, puffs smoke, then dies out |
| Water | Falls and levels out; fire turns it into steam |
| Steam | Gas: rises, then condenses back into water (rain) or vanishes |
| Smoke | Gas: rises and fades away |

## Layout

```
main.go              game loop: wires the layers together
internal/input/      controls: turns mouse/keyboard frames into actions
internal/sim/        the simulation: materials, movement, reactions, actions
internal/view/       rendering: draws any Board to the screen, plus the swatch palette
```

Each tick, input flows one way through the layers:

```
Ebitengine -> input.Source -> input.Controller -> []sim.Action -> World.Apply -> World.Step
 (devices)    (raw Frame)     (bindings, brush)    (plain values)
```

`sim` knows nothing about rendering or input: the only way to change a world from outside is `Apply` with an action (`Paint`, `Erase`, `Shake`). `input` never touches the world; it only produces actions. `view` only needs something that can report its size and a color per cell.

## Learning Go: what this project covers

- **Packages and `internal/`.** Code under `internal/` can only be imported from inside this module, so it's a good place for code that isn't a public API.
- **Typed constants with `iota`.** `type Material uint8` plus `const ( Empty Material = iota; Sand; Stone )` gives you a cheap enum.
- **Structs and methods.** `World` keeps its state in flat slices (`cells[y*w+x]`) and exposes behavior through methods like `Step`, `Paint` and `Shake`.
- **Pointer receivers.** `func (w *World) Step()` changes the world in place; value receivers would act on a copy.
- **Exported and unexported names.** Capitalized names (`Paint`, `At`) are public; lowercase names (`get`, `swap`) stay private to the package.
- **Interfaces are implicit.** `World` satisfies the renderer's `Board` interface just by having the right methods, with no `implements` keyword.
- **Implementing a library interface.** `Game` implements Ebitengine's `Update`, `Draw` and `Layout` methods to plug into its game loop.
- **Closed interfaces.** `sim.Action` has one unexported method, so only `sim` can define actions: clients pick from `Paint`, `Erase` and `Shake` but can't reach into the world's state.
- **Interfaces at boundaries.** `input.Source` hides Ebitengine behind a plain `Frame` struct, so `controller_test.go` checks the controls without opening a window.
- **Injecting randomness.** Each `World` owns a `*rand.Rand` (from `math/rand/v2`) built from a seed passed to `NewWorld`, instead of using the global generator. Tests fix the seed, so they play out the same way every run, and `TestSameSeedReplaysExactly` checks that a seed plus a list of actions is a perfect replay.
- **Small enums for behavior.** Each material has a `kind` (powder, liquid, gas, flame, static), and `World.update` switches on it, so a new material is mostly a new row in the `materials` table.
- **Testing.** `world_test.go` uses the standard `testing` package. Run `go test ./...` and you don't need a test framework.

## Next steps to try

- Add a new material such as oil (floats on water, burns) or lava (sets wood alight, turns water to stone).
- Write a test for it first in `world_test.go`.
- Profile `Step()` with `go test -bench` once the world gets bigger.

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Ebitengine examples](https://ebitengine.org/en/examples/)
