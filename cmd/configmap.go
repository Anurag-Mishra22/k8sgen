package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var configmapCmd = &cobra.Command{
	Use:   "configmap <name>",
	Short: "Create a ConfigMap manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("configmap")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)

		filename := fmt.Sprintf("configmap-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {
	createCmd.AddCommand(configmapCmd)
}
