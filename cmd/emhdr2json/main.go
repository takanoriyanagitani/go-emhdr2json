package main

import (
	"log"

	ej "github.com/takanoriyanagitani/go-emhdr2json"
)

func main() {
	err := ej.StdinToMailHdrToParsedToJSONToStdout()
	if nil != err {
		log.Printf("%v\n", err)
	}
}
