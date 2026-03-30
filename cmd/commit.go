/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"main/utils"
	"github.com/spf13/cobra"
)

var commitCmd = &cobra.Command{
    Use:   "commit",
    Short: "Saves your current changes",
    Long: `Creates a commit File and saves all your changes 
           inside the .wise/objects directory`,
    Args: cobra.NoArgs, 
    RunE: func(cmd *cobra.Command, args []string) error {
        message, _ := cmd.Flags().GetString("message")
        
        if message == "" {
            return fmt.Errorf("please provide a commit message using -m")
        }

        ws, err := utils.NewWiseService()
        if err != nil {
            return err
        }

        hash, err := ws.Commit(message)
        if err != nil {
            return err
        }

        fmt.Printf("Commit created: %s\n", hash)
        return nil
    },
}

func init() {
	rootCmd.AddCommand(commitCmd)

rootCmd.AddCommand(commitCmd)
    commitCmd.Flags().StringP("message", "m", "", "Commit comment is required")
    commitCmd.MarkFlagRequired("message")
}
