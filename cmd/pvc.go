package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var size string

var pvcCmd = &cobra.Command{
	Use:   "pvc <name>",
	Short: "Create a PersistentVolumeClaim manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("pvc")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{size}}", size)

		filename := fmt.Sprintf("pvc-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	pvcCmd.Flags().StringVar(&size, "size", "1Gi", "string flag")
	createCmd.AddCommand(pvcCmd)
}
