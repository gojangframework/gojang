package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gojangframework/gojang/app/access"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/config"
	"github.com/gojangframework/gojang/app/gojang/models/db"
)

func main() {
	access.Register()
	if len(os.Args) != 2 {
		log.Fatal("expected list, sync, or check")
	}
	op := os.Args[1]
	if op == "list" {
		for _, k := range authz.Keys() {
			fmt.Println(k)
		}
		return
	}
	if op != "sync" && op != "check" {
		log.Fatal("expected list, sync, or check")
	}
	url, err := config.LoadDatabaseURL()
	if err != nil {
		log.Fatal(err)
	}
	c, err := db.NewClient(url)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	changes, err := authz.Sync(context.Background(), c, op == "check")
	if err != nil {
		log.Fatal(err)
	}
	for _, change := range changes {
		fmt.Println(change)
	}
	if op == "check" && len(changes) > 0 {
		os.Exit(1)
	}
}
