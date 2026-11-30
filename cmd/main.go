package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Sn0wo2/go-afdian-api/v3"
)

func main() {
	sponsors, err := afdian.NewClient(os.Getenv("USER_ID"), os.Getenv("API_TOKEN")).QuerySponsor(context.Background(), 1, 100)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", sponsors)
}
