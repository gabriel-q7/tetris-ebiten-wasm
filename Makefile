\
APP_NAME=server

.PHONY: wasm wasm_exec server run clean docker-build docker-run

# Copy wasm_exec.js from your local Go install into ./web
wasm_exec:
	cp "$(shell go env GOROOT)/misc/wasm/wasm_exec.js" ./web/wasm_exec.js

# Build the WASM bundle into ./web/main.wasm
wasm:
	GOOS=js GOARCH=wasm go build -o ./web/main.wasm ./cmd/tetris

# Build the local server binary
server:
	go build -o ./${APP_NAME} ./cmd/server

run: wasm_exec wasm server
	./${APP_NAME}

clean:
	rm -f ./${APP_NAME}
	rm -f ./web/main.wasm

docker-build:
	docker build -t tetris-ebiten-wasm .

docker-run:
	docker run --rm -p 8080:8080 tetris-ebiten-wasm
