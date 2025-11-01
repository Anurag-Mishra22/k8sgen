package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	username string
	password string
)

var secretCmd = &cobra.Command{
	Use:   "secret <name>",
	Short: "Create a Secret manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("secret")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{username}}", username)
		content = strings.ReplaceAll(content, "{{password}}", password)

		filename := fmt.Sprintf("secret-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	secretCmd.Flags().StringVar(&username, "username", "admin", "string flag")
	secretCmd.Flags().StringVar(&password, "password", "admin123", "string flag")
	createCmd.AddCommand(secretCmd)
}
