package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
    Use:   "k8sgen",
    Short: "Kubernetes manifest generator CLI (learning-focused)",
}

func Execute() {
    cobra.CheckErr(rootCmd.Execute())
}
