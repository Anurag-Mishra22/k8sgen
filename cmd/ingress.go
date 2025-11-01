package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	host        string
	servicePort int
)

var ingressCmd = &cobra.Command{
	Use:   "ingress <name>",
	Short: "Create an Ingress manifest",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		tmpl := getTemplate("ingress")
		content := strings.ReplaceAll(tmpl, "{{name}}", name)
		content = strings.ReplaceAll(content, "{{host}}", host)
		content = strings.ReplaceAll(content, "{{servicePort}}", fmt.Sprintf("%d", servicePort))

		filename := fmt.Sprintf("ingress-%s.yaml", name)
		os.WriteFile(filename, []byte(content), 0644)
		fmt.Printf("✅ Created %s\n", filename)
	},
}

func init() {

	ingressCmd.Flags().StringVar(&host, "host", "example.com", "string flag")
	ingressCmd.Flags().IntVar(&servicePort, "servicePort", 80, "int flag")
	createCmd.AddCommand(ingressCmd)
}
