version := `git describe --tags`

dev:
    go run . -v -config dev.toml

build:
    go build -ldflags "-s -w -X main.Version={{ version }}" .
