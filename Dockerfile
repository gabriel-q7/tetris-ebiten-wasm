# syntax=docker/dockerfile:1

FROM golang:1.22 AS build
WORKDIR /src

# Cache deps
COPY go.mod go.sum ./
RUN go mod download

# Copy sources
COPY . .

# Copy wasm_exec.js from Go distribution into web/
RUN cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" ./web/wasm_exec.js

# Build WASM output (served as static asset)
RUN GOOS=js GOARCH=wasm go build -o ./web/main.wasm ./cmd/tetris

# Build server
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server
COPY --from=build /src/web /app/web
EXPOSE 8080
ENTRYPOINT ["/app/server"]
