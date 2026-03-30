package cmd

import (
	"main/utils"
	"github.com/spf13/cobra"
)

var logCmd = &cobra.Command{
    Use:   "log",
    Short: "Display commit history",
    RunE: func(cmd *cobra.Command, args []string) error {
        all, err := cmd.Flags().GetBool("all")
		if err != nil {
			return err
		}

        comp, err := cmd.Flags().GetBool("compare")
		if err != nil {
			return err
		}

        ws, err := utils.NewWiseService()
        if err != nil {
            return err
        }

        if all {
            return ws.LogsHandler.ShowAllCommits()
        }
        if comp {
            return ws.LogsHandler.ShowDiffWorkDirMostRecentCommit()
        }

        return ws.LogsHandler.ShowMostRecentCommit()
    },
}

func init() {
    rootCmd.AddCommand(logCmd)
    logCmd.Flags().BoolP("all", "a", false, "Show full history")
    logCmd.Flags().BoolP("compare", "c", false, "Compare workdir to HEAD")
}