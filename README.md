# z7z8 Go Basics

This directory is a minimal Go module for trying basic syntax locally.

Useful commands:

```sh
go run .
go test ./...
```

If your environment cannot write to the default Go build cache, use a local cache:

```sh
mkdir -p .gocache
GOCACHE="$PWD/.gocache" go test ./...
```
