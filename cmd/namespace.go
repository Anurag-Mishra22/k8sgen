package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var namespaceCmd = &cobra.Command{
	Use:   "namespace <name>",
	Short: "Create a Namespace manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("namespace")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)

		filename := fmt.Sprintf("namespace-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {
	createCmd.AddCommand(namespaceCmd)
}
