# noita-like

A small falling-sand sandbox written in Go with [Ebitengine](https://ebitengine.org/). It's a project for learning Go.

## Run it

```sh
go run .
go test ./...
```

**Controls:** left mouse paints, right mouse erases, `1` picks sand, `2` picks stone, `Space` shakes the world (heavier stone sinks below sand).

## Layout

```
main.go              input + game loop (wires sim and view together)
internal/sim/        the simulation: cells, materials, gravity, shaking
internal/view/       rendering: draws any Board to the screen
```

`sim` knows nothing about rendering or input; `view` only needs something that can report its size and a color per cell.

## Learning Go: what this project covers

- **Packages and `internal/`.** Code under `internal/` can only be imported from inside this module, so it's a good place for code that isn't a public API.
- **Typed constants with `iota`.** `type Material uint8` plus `const ( Empty Material = iota; Sand; Stone )` gives you a cheap enum.
- **Structs and methods.** `World` keeps its state in flat slices (`cells[y*w+x]`) and exposes behavior through methods like `Step`, `Paint` and `Shake`.
- **Pointer receivers.** `func (w *World) Step()` changes the world in place; value receivers would act on a copy.
- **Exported and unexported names.** Capitalized names (`Paint`, `At`) are public; lowercase names (`get`, `swap`) stay private to the package.
- **Interfaces are implicit.** `World` satisfies the renderer's `Board` interface just by having the right methods, with no `implements` keyword.
- **Implementing a library interface.** `Game` implements Ebitengine's `Update`, `Draw` and `Layout` methods to plug into its game loop.
- **Testing.** `world_test.go` uses the standard `testing` package. Run `go test ./...` and you don't need a test framework.

## Next steps to try

- Add a new material such as water (spreads sideways) or wood (static and burnable).
- Write a test for it first in `world_test.go`.
- Profile `Step()` with `go test -bench` once the world gets bigger.

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Ebitengine examples](https://ebitengine.org/en/examples/)
