package main

import (
	"log"

	"github.com/arenmarsden/keyper/app/keyper-cli/cmd"
)

func main() {
	rootCmd := cmd.NewRootCmd()
	rootCmd.AddCommand(
		cmd.NewBackupCmd(),
		cmd.NewConfigureCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("an error occurred while running the command: %+v", err)
	}
}
