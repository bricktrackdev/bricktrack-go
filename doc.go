// Package bricktrack is the official Go SDK for the BrickTrack API (https://www.bricktrack.dev).
//
// Track LEGO set prices with a scheduled watchlist, price history and alerts.
//
// Create one client and reuse it:
//
//	client, err := bricktrack.NewClient("", nil) // reads BRICKTRACK_API_KEY
//	response, err := client.SearchSets(ctx, ...)
//
// Every documented endpoint has a typed method; Client.Request reaches any other path.
package bricktrack
