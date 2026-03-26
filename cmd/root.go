/* Package cmd
* This is the package where all commands and subcommands live
 */
package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clidev",
	Short: "CLI tool to aid development",
	Long: `CLI tool built with cobra
The goal of the application is to provide the developer 
access to modern development tool in the terminal.
	`,
	Run: func(cmd *cobra.Command, args []string) {
		GetDate()
	},
}

func init() {
	cobra.OnInitialize(func() {
		config, err := GetConfig()
		if err != nil {
			log.Fatalf("Config Error: %s", err)
		}

		fmt.Println(config["Something"])
	})

	rootCmd.AddCommand(HelloWorld)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
