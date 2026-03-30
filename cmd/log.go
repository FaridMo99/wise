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
		
        logSvc := utils.LogCommand{Separator: utils.Separator}

        if all {
            return logSvc.ShowAllCommits()
        }
        if comp {
            return logSvc.ShowDiffWorkDirMostRecentCommit()
        }

        return logSvc.ShowMostRecentCommit()
    },
}

func init() {
    rootCmd.AddCommand(logCmd)
    logCmd.Flags().BoolP("all", "a", false, "Show full history")
    logCmd.Flags().BoolP("compare", "c", false, "Compare workdir to HEAD")
}