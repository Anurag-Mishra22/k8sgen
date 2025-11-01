package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	image    string
	replicas int
)

var deploymentCmd = &cobra.Command{
	Use:   "deployment <name>",
	Short: "Create a Deployment manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("deployment")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{image}}", image)
		if replicas == 0 {
			replicas = 1
		}
		content = strings.ReplaceAll(content, "{{replicas}}", fmt.Sprintf("%d", replicas))

		filename := fmt.Sprintf("deployment-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {
	deploymentCmd.Flags().StringVar(&image, "image", "nginx", "string flag")
	deploymentCmd.Flags().IntVar(&replicas, "replicas", 1, "int flag")
	createCmd.AddCommand(deploymentCmd)
}
