# Ebiten + WebAssembly (Go)

This is a minimal, working project skeleton that runs an Ebiten game:
- on desktop (native Go)
- in the browser via WebAssembly (WASM)
- served by a tiny Go HTTP server
- packaged with Docker

## Prereqs
- Go 1.22+
- (Optional) Docker

## Run locally (recommended first)

```bash
make wasm_exec
make wasm
make server
./server
# open http://localhost:8080
```

Or the one-liner:

```bash
make run
```

## Run with Docker

```bash
docker build -t tetris-ebiten-wasm .
docker run --rm -p 8080:8080 tetris-ebiten-wasm
# open http://localhost:8080
```

## Next steps
Replace `cmd/tetris/main.go` with your Tetris implementation and keep:
- `internal/game` for pure logic
- `internal/ui` for Ebiten rendering + input

