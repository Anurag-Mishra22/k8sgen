package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	min int
	max int
)

var hpaCmd = &cobra.Command{
	Use:   "hpa <name>",
	Short: "Create a HorizontalPodAutoscaler manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("hpa")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{min}}", fmt.Sprintf("%d", min))
		content = strings.ReplaceAll(content, "{{max}}", fmt.Sprintf("%d", max))

		filename := fmt.Sprintf("hpa-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	hpaCmd.Flags().IntVar(&min, "min", 1, "int flag")
	hpaCmd.Flags().IntVar(&max, "max", 5, "int flag")
	createCmd.AddCommand(hpaCmd)
}
