package main

import (
	"context"
	"os"

	bestdoriapi "github.com/libost/bestdori-api-go"
)

func main() {
	client, err := bestdoriapi.NewClientWithLogin(context.TODO(), nil, os.Getenv("BESTDORI_API_USER"), os.Getenv("BESTDORI_API_PSK")) // Login with environment variables
	if err != nil {
		panic(err)
	}
	_ = client
}
