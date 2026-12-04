# Listar todas las opciones disponibles
default:
  @just --list

# Formatear código
fmt:
  gofmt -w .

# Ejecutar análisis estático Mac
vet-mac:
  GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go vet ./...

# Ejecutar análisis estático Linux
vet-linux:
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go vet ./...

# Ejecutar todos los análisis
vet-all: vet-mac vet-linux

# Compilar para Mac
build-mac: vet-mac
  GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/4k1-darwin-arm64 ./cmd/4k1

# Compilar para Linux
build-linux: vet-linux
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/4k1-linux-amd64 ./cmd/4k1

# Compilar para Mac y Linux
build-all: build-mac build-linux

# Ejecutar el programa
run:
  go run ./cmd/4k1

# Eliminar carpeta dist
clear:
  rm -rf ./dist
