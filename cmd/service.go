package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var port int

var serviceCmd = &cobra.Command{
	Use:   "service <name>",
	Short: "Create a Service manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("service")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{port}}", fmt.Sprintf("%d", port))

		filename := fmt.Sprintf("service-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	serviceCmd.Flags().IntVar(&port, "port", 80, "int flag")
	createCmd.AddCommand(serviceCmd)
}
