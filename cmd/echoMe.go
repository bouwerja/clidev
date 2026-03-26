package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var HelloWorld = &cobra.Command{
	Use:   "hello",
	Short: "Hello World",
	Long:  "Says hello world",
	Run: func(cmd *cobra.Command, args []string) {
		Hello()
	},
}

func Hello() {
	fmt.Println("Hello World")
}
