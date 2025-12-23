# Copilot Instructions for Tetris Ebiten WASM Project

## Architecture Overview
This project implements a Tetris game using Ebiten (Go 2D game library) compiled to WebAssembly (WASM) for browser execution, with a native Go HTTP server for serving static web assets. The game can run natively on desktop or in browsers via WASM.

- **Game Logic**: `cmd/tetris/main.go` - Ebiten game loop with Update/Draw/Layout methods
- **Server**: `cmd/server/main.go` - Simple HTTP file server with WASM MIME type handling
- **Web Frontend**: `web/` - HTML, JS, CSS; `app.js` bootstraps WASM using Go's `wasm_exec.js`
- **Build System**: Makefile orchestrates WASM compilation (`GOOS=js GOARCH=wasm go build`) and asset copying

## Key Workflows
- **Local Development**: `make run` (builds WASM, server, and starts on :8080)
- **WASM Build**: `make wasm` compiles `cmd/tetris` to `./web/main.wasm`
- **Server Build**: `make server` builds HTTP server binary
- **Docker**: `docker build -t tetris-ebiten-wasm .` && `docker run -p 8080:8080`

## Code Patterns
- **Game Structure**: Implement `ebiten.Game` interface; handle input in `Update()`, rendering in `Draw()`
- **WASM Compatibility**: Use Ebiten APIs only; avoid platform-specific code
- **Server Setup**: Static file serving from `./web`; no-cache headers for dev on .wasm/.js/.html/.css
- **Asset Management**: Copy `wasm_exec.js` from `$(go env GOROOT)/misc/wasm/` to `./web/`

## Conventions
- Screen dimensions: 480x640 (defined in `cmd/tetris/main.go`)
- Color scheme: Dark background (#121216), blue accents (#50AAFF)
- Input: Arrow keys for movement (example in skeleton code)
- Future Structure: Plan for `internal/game` (pure logic) and `internal/ui` (Ebiten rendering)

## Dependencies
- Ebiten v2.7.8 (only external dep)
- Go 1.22+ required for WASM builds

## Debugging Tips
- Native run: `go run cmd/tetris/main.go` for desktop testing
- Browser: Check console for WASM instantiation errors
- Build Issues: Ensure `wasm_exec.js` is copied before WASM build</content>
<parameter name="filePath">/home/big4tech/Documentos/personal/tetris-ebiten-wasm/.github/copilot-instructions.md