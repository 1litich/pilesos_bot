package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type State struct {
	Code  string `json:"code"`
	Value any    `json:"value"`
}

type Resp struct {
	Result struct {
		Properties []State `json:"properties"`
	} `json:"result"`
}

func pars(resp map[string]any) (float64, string) {
	jsonObr, err := json.MarshalIndent(resp, "", "")
	if err != nil {
		log.Fatal(err)
	}

	var st Resp
	json.Unmarshal(jsonObr, &st)
	mapSave := make(map[string]any)
	mapFault := make(map[string]any)

	for _, code := range st.Result.Properties {
		if code.Code == "status" {
			mapSave[code.Code] = code.Value
		} else if code.Code == "fault" {
			if val, ok := code.Value.(float64); ok && val != 0 {
				mapFault[code.Code] = val
			}
		}
	}

	fal, _ := mapFault["fault"].(float64)
	if fal > 0 {
		fmt.Println("ОШИБОЧКА ВЫШЛА")
	}

	stat, _ := mapSave["status"].(string)

	return fal, stat

}
