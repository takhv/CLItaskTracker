/*
Copyright © 2025 takhv <takhvzz1@mail.ru>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
)

func readFile() ([]byte, error) {
	_, err := os.Stat("data.json")
	if os.IsNotExist(err) {
		os.Create("data.json")

		emptyArr := []task{}
		data, err := json.MarshalIndent(emptyArr, "", "\t")
		if err != nil {
			return nil, err
		}

		os.WriteFile("data.json", data, 0644)
	}
	data, err := os.ReadFile("data.json")
	if err != nil {
		fmt.Println("err with json file")
		return nil, err
	}
	return data, nil
}

func makeJSONandWrite(tasks []task) {
	data, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		return
	}
	os.WriteFile("data.json", data, 0644)
}
