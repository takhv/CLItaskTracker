/*
Copyright © 2025 takhv <takhvzz1@mail.ru>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"
	"taskTracker/internal/model"
	"taskTracker/internal/storage"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete task by ID",
	Args:  cobra.ExactArgs(1),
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

		idForDelete, err := strconv.Atoi(args[0])
		if err != nil {
			return
		}

		for i, elem := range tasks {
			if elem.Id == idForDelete {
				tasks = append(tasks[:i], tasks[i+1:]...)
			}
		}

		storage.MakeJSONandWrite(tasks)
		fmt.Println("deleted")
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
