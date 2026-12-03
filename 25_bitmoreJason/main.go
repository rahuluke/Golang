package main

import (
	"encoding/json"
	"fmt"
)

// TOPIC -- HOW TO CREATE JSON DATA IN GO LANG
// Marshal = Go object → JSON.
// Unmarshal = JSON → Go object.

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Platform string   `json:"website"`
	Password string   `json:"-"`
	Tage     []string `json: "tags,omitempty"`
}

func main() {
	fmt.Println("WelCome to Json Video")
	// EncodeJson()
	DecodeJson()
}

func EncodeJson() {

	lcoCourses := []course{
		{"ReactJS Bootcamp", 299, "LearnCodeOnline.in", "abc123", []string{"CODING", "JS"}},
		{"NExtJS Bootcamp", 300, "LearnCodeOnline.in", "abc344", []string{"Decoding", "JS"}},
		{"PYthone Bootcamp", 299, "LearnCodeOnline.in", "abc169", nil},
	}

	//package this data as Json Data
	// json.MarshalIndent(value, prefix, indent)
	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}

func DecodeJson() {
	jsonDataFromWeb := []byte(`

		{
                "coursename": "NExtJS Bootcamp",
                "Price": 300,
                "website": "LearnCodeOnline.in",
                "Tage": ["Decoding","JS"]
        }
	`)

	var lcoCourses course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("Json was valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourses) // loccourses memory addreass
		fmt.Printf("%#v\n", lcoCourses)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}

	// some cases where you just want to add data to key value

	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", lcoCourses)

	for k, v := range myOnlineData {
		fmt.Printf("key is %v and value is %v and Type is: %T\n", k, v, v)
	}

}
