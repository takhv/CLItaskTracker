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

// markInProgressCmd represents the markInProgress command
var markInProgressCmd = &cobra.Command{
	Use:  "mark-in-progress",
	Args: cobra.ExactArgs(1),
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

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return
		}

		for i, elem := range tasks {
			if elem.Id == id {
				tasks[i].Status = "in progress"
			}
		}

		storage.MakeJSONandWrite(tasks)
		fmt.Println("ok")
	},
}

func init() {
	rootCmd.AddCommand(markInProgressCmd)
}
