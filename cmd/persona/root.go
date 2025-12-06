package persona

import (
	"github.com/Print-and-Panic/panic-cli/cmd"
	"github.com/spf13/cobra"
)

var PersonaCmd = &cobra.Command{
	Use:   "persona",
	Short: "Persona management",
}

func init() {
	cmd.RootCmd.AddCommand(PersonaCmd)
}
