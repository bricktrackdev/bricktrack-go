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
	response, err := client.Request(ctx, "GET", "/account", nil)
	if apiError, ok := bricktrack.IsAPIError(err); ok {
		log.Fatalf("HTTP %d: %s", apiError.StatusCode, apiError.Message)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
