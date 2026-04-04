package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use: "quick",
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}
