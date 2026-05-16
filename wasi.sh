#!/bin/sh

outname=./emhdr2json.wasm
mainpat=./cmd/emhdr2json/main.go

GOOS=wasip1 GOARCH=wasm go \
	build \
	-o "${outname}" \
	-ldflags="-s -w" \
	"${mainpat}"
