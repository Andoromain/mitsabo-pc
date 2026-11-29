#!/bin/sh
# Compile mitsabo.exe et prépare le dossier usb/ à copier sur la clé.
set -e
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o usb/mitsabo.exe ./cmd/mitsabo
rm -rf usb/skills && cp -r skills usb/skills
echo "OK : dossier usb/ prêt"
