/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"main/utils"
	"github.com/spf13/cobra"
)

// restoreCmd represents the restore command
var restoreCmd = &cobra.Command{
    Use:   "restore [hash]",
    Short: "Restores a saved commit into the current working directory",
    Long: `Takes a target commit's hash as an argument and 
restores its saved files into the current directory. 
If no hash is provided, it restores the most recent commit.`,

    Args: cobra.MaximumNArgs(1), 

    RunE: func(cmd *cobra.Command, args []string) error {
        ws, err := utils.NewWiseService()
        if err != nil {
            return err
        }

        var target string
        if len(args) > 0 {
            target = args[0]
        }

        err = ws.Restore(target)
        if err != nil {
            return err
        }

        fmt.Printf("Successfully restored to: %s\n", target)
        return nil
    },
}

func init() {
	rootCmd.AddCommand(restoreCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// restoreCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// restoreCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
