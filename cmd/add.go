/*
Copyright © 2025 takhv <takhvzz1@mail.ru>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"taskTracker/internal/model"
	"taskTracker/internal/storage"
	"time"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "add task",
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

		newTask := model.Task{
			Id:          idCalc(tasks),
			Description: args[0],
			Status:      "todo",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		tasks = append(tasks, newTask)

		storage.MakeJSONandWrite(tasks)
		fmt.Println("added")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func idCalc(tasks []model.Task) int {
	var maxId int
	for _, obj := range tasks {
		if obj.Id >= maxId {
			maxId = obj.Id
		}
	}
	return maxId + 1
}
