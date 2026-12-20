package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ZapLang-Dev/zap-sdk-go/zap"
)

func main() {
	client := zap.NewClient()
	result, err := client.Check(context.Background(), ".")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ok:", result.OK, "diagnostics:", len(result.Diagnostics))

	tools := zap.NewToolRegistry([]string{"fs.read:./data", "pure:"})
	tools.Define(zap.Tool{Name: "read_note",
		InputSchema: map[string]string{"path": "string"}, Permission: "fs.read",
		Handler: func(i map[string]any) (any, error) { return i["path"], nil }})
	fmt.Println(tools.Call("read_note", map[string]any{"path": "./data/n.txt"}, "./data/n.txt"))
	fmt.Println(tools.Audit)
}
