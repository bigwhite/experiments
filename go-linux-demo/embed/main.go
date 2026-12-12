// Command embed runs an Alpine image that is embedded in the binary:
// golinux save writes the converted image to alpine.img, //go:embed
// puts it in the program, and oci.Read makes the image of its bytes.
//
// Generate alpine.img first:
//
//	golinux save -o alpine.img alpine:3.22
package main

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log"

	linux "github.com/goccy/go-linux"
	"github.com/goccy/go-linux/oci"
)

//go:embed alpine.img
var alpine []byte

func main() {
	image, err := oci.Read(bytes.NewReader(alpine))
	if err != nil {
		log.Fatal(err)
	}
	defer image.Close()

	vm, err := linux.New(linux.Config{
		Image: image,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer vm.Close()

	res, err := vm.Exec(
		context.Background(),
		"cat",
		"/etc/alpine-release",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(res.Stdout)
}
