#!/bin/sh

wsm="./emhdr2json.wasm"

runwasi() {
	cat /dev/stdin |
		wasmtime \
			run \
			"${wsm}"
}

printf \
	'%s\n' \
	'Date: Mon, 23 Jun 2015 11:40:36 -0400' \
	'From: Example Sender <sender@example.com>' \
	'To: Example Receiver =?utf-8?q?helo=20wrld!=3f?= <recv@example.com>' \
	'Subject: Hi, i am the sender' |
	runwasi |
	dasel --in=json --out=toml |
	bat --language=toml
