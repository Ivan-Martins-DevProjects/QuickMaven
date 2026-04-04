package cmd

import (
	"github.com/Ivan-Martins-DevProjects/QuickMaven/internal"
	"github.com/spf13/cobra"
)

var projectName string
var javaVersion string

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Crie seu projeto com Maven com poucos comandos",
	Run: func(cmd *cobra.Command, args []string) {
		internal.Create(projectName, javaVersion)
	},
}

func init() {
	createCmd.Flags().StringVarP(&projectName, "name", "n", "", "Nome do projeto")
	createCmd.Flags().StringVarP(&javaVersion, "version", "v", "", "Versão do java que deseja utilizar")
	rootCmd.AddCommand(createCmd)
}
