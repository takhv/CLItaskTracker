/*
Copyright © 2025 takhv <takhvzz1@mail.ru>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"taskTracker/internal/model"
	"taskTracker/internal/storage"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		data, err := storage.ReadFile()
		if err != nil {
			fmt.Println("error with read file")
			return
		}

		var tasks []model.Task

		err = json.Unmarshal(data, &tasks)
		if err != nil {
			return
		}

		if len(args) > 0 {
			for _, elem := range tasks {
				if elem.Status == args[0] {
					fmt.Printf("Task (ID-%d): %s, Status: %s\n", elem.Id, elem.Description, elem.Status)
				}
			}
		} else {
			for _, elem := range tasks {
				fmt.Printf("Task (ID-%d): %s, Status: %s\n", elem.Id, elem.Description, elem.Status)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
