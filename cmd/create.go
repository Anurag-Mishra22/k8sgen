package cmd

import "github.com/spf13/cobra"

var createCmd = &cobra.Command{
    Use:   "create",
    Short: "Create a Kubernetes resource manifest",
}

func init() {
    rootCmd.AddCommand(createCmd)
}
