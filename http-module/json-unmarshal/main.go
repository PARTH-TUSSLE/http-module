package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CatFactResponse struct {
	Fact string `json:"fact"`
	Length int `json:"length"`
}

func main() {

	url := "https://catfact.ninja/fact"

	res, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
		return
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		fmt.Println(res.StatusCode)
		return 
	}

	bodyBytes, err := io.ReadAll(res.Body)

	if err != nil {
		fmt.Println("Read Body failed",err)
		return
	}

	var data CatFactResponse 

	if err := json.Unmarshal(bodyBytes, &data); err != nil {
		fmt.Println("json unmarshal failed !")
	}

	fmt.Println(data.Fact)
	fmt.Println(data.Length)

}