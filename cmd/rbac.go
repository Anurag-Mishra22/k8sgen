package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var rbacCmd = &cobra.Command{
	Use:   "rbac <name>",
	Short: "Create ServiceAccount + Role + RoleBinding manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("rbac")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)

		filename := fmt.Sprintf("rbac-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {
	createCmd.AddCommand(rbacCmd)
}
