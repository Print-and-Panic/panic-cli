package main

import (
	"github.com/Print-and-Panic/panic-cli/cmd"
	_ "github.com/Print-and-Panic/panic-cli/cmd/persona"
)

func main() {
	cmd.Execute()
}
