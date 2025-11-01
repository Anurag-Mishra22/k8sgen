package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var podCmd = &cobra.Command{
	Use:   "pod <name>",
	Short: "Create a Pod manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("pod")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{image}}", image)

		filename := fmt.Sprintf("pod-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	podCmd.Flags().StringVar(&image, "image", "nginx", "string flag")
	createCmd.AddCommand(podCmd)
}
