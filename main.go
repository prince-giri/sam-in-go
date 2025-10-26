package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

func Handler(ctx context.Context) (string, error) {
	fmt.Println("hello world (stdout)")
	return "Hello from Go Lambda by prince", nil
}

func main() {
	lambda.Start(Handler)
}
