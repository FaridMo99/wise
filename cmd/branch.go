package cmd

import (
	"fmt"
	"wise/utils"

	"github.com/spf13/cobra"
)

var branchCmd = &cobra.Command{
	Use:           "branch [name]",
	Short:         "Manage repository branches",
	Long:          `List, create, or delete branches. Default behavior lists all branches.`,
	SilenceUsage:  true,
	SilenceErrors: false,

	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {

		deleteName, _ := cmd.Flags().GetString("delete")
		switchName, _ := cmd.Flags().GetString("switch")
		createName, _ := cmd.Flags().GetString("create")

		ws, err := utils.NewWiseService()
		if err != nil {
			return err
		}

		if deleteName != "" {
			if err := ws.BranchHandler.DeleteBranch(deleteName); err != nil {
				return err
			}
			fmt.Printf("Successfully deleted branch: %s\n", deleteName)
			return nil
		}

		if switchName != "" {
			if err := ws.BranchHandler.SwitchBranch(switchName); err != nil {
				return err
			}
			fmt.Printf("Switched to branch: %s\n", switchName)
			return nil
		}

		nameToCreate := createName
		if nameToCreate == "" && len(args) > 0 {
			nameToCreate = args[0]
		}

		if nameToCreate != "" {
			if err := ws.BranchHandler.CreateBranch(nameToCreate); err != nil {
				return err
			}
			fmt.Printf("Created new branch: %s\n", nameToCreate)
			return nil
		}

		return ws.BranchHandler.ShowAllBranches()
	},
}

func init() {
	rootCmd.AddCommand(branchCmd)

	branchCmd.Flags().StringP("delete", "d", "", "Delete a branch by `[name]`")
	branchCmd.Flags().StringP("switch", "s", "", "Switch to a branch by `[name]`")
	branchCmd.Flags().StringP("create", "c", "", "Create a branch by `[name]`")

}
