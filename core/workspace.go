package core

import (
	"encoding/json"
	"fmt"
	"os"
)

type Workspace struct {
	Id string
	Description string
	Requests []Request
}

func (this *Workspace) Init(Id string) error {
	data, e := os.ReadFile("/home/alucherdi/.local/share/rem/" + Id + ".json")
	if e != nil {
		fmt.Println(e)
		return e
	}

	var o map[string]any
	e = json.Unmarshal([]byte(data), &o)
	if (e != nil) {
		fmt.Println(e)
		return e
	}

	this.Id = Id
	this.Description = ""
	if v, ok := o["description"].(string); ok {
		this.Description = v
	}


	for _, raw := range o["requests"].([]any) {
		url := raw.(map[string]any)["url"].(string)
		method := raw.(map[string]any)["method"].(string)

		this.Requests = append(this.Requests, Request{
			Url: url,
			Method: method,
		})
	}

	return nil
}
