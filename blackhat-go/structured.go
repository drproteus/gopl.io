package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
)

type Foo struct {
	Bar string `xml:"id,attr" json:"bar"`
	Baz string `xml:"parent>child" json:"baz"`
}

func main() {
	f := Foo{"Joe Junior", "Hello Shabado"}
	b, _ := json.Marshal(f)
	fmt.Println(string(b))
	json.Unmarshal(b, &f)
	b, _ = xml.Marshal(f)
	fmt.Println(string(b))
	xml.Unmarshal(b, &f)
}
