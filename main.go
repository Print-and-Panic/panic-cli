package main

import (
	"github.com/Print-and-Panic/panic-cli/cmd"
	_ "github.com/Print-and-Panic/panic-cli/cmd/persona"
	_ "github.com/Print-and-Panic/panic-cli/cmd/software"
)

func main() {
	cmd.Execute()
}
