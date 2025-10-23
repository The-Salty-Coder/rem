package main

import (
	"rem/core"
	"fmt"
)

func main() {
	t := core.Workspace{}
	t.Init("sandbox")

	fmt.Println(t.Description)

	for _, el := range t.Requests {
		fmt.Println(el.Url, el.Method)
	}
}
