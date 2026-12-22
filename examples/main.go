package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ZepaLang-Dev/zepa-sdk-go/zepa"
)

func main() {
	client := zepa.NewClient()
	result, err := client.Check(context.Background(), ".")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ok:", result.OK, "diagnostics:", len(result.Diagnostics))

	tools := zepa.NewToolRegistry([]string{"fs.read:./data", "pure:"})
	tools.Define(zepa.Tool{Name: "read_note",
		InputSchema: map[string]string{"path": "string"}, Permission: "fs.read",
		Handler: func(i map[string]any) (any, error) { return i["path"], nil }})
	fmt.Println(tools.Call("read_note", map[string]any{"path": "./data/n.txt"}, "./data/n.txt"))
	fmt.Println(tools.Audit)
}
