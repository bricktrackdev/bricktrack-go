package main

import (
	"context"
	"fmt"
	"log"

	"github.com/bricktrackdev/bricktrack-go"
)

func main() {
	client, err := bricktrack.NewClient("", nil) // reads BRICKTRACK_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.SearchSets(ctx, &bricktrack.SearchSetsParams{Query: "millennium falcon"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
