/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"main/utils"
	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
    Use:   "init",
    Short: "Initializes your wise repo",
    Long: `Creates the .wise hidden directory inside the current directory
           as well as the HEAD file to point to the active branch.`,
    
    RunE: func(cmd *cobra.Command, args []string) error {
		ws, err := utils.NewUncheckedWiseService()
        if err != nil {
            return err
        }
        if err := ws.Init(); err != nil {
            return err
        }
        
        fmt.Println("Successfully initialized wise Repository")
        return nil
    },
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// initCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
