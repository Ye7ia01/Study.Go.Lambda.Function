package main

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/lambda"
)

type MyEvent struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type successResponse struct {
	Success bool   `json:"success"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
}

func myFunction(event json.RawMessage) (json.RawMessage, error) {

	var myEvent MyEvent
	err := json.Unmarshal(event, &myEvent)
	if err != nil {
		// _, err := strings(err.Error())
		return nil, err
	}
	successResponse := &successResponse{true, myEvent.Name, myEvent.Age}
	res, _ := json.Marshal(successResponse)
	return res, nil
}

func main() {
	lambda.Start(myFunction)
}

/*
	Buidling on AWS Prcedure :

	$env:GOOS = "linux"
	$env:GOARCH = "amd64"
	$env:CGO_ENABLED = "0"
	go build -tags lambda.norpc -o bootstrap main.go
	~\Go\Bin\build-lambda-zip.exe -o myFunction.zip bootstrap

*/

/* Publishing on AWS Lambda :
aws lambda create-function --function-name myFunction2 --runtime provided.al2023 --handler bootstrap --role arn:aws:iam::111122223333:role/service-role/my-lambda-role --zip-file fileb://myFunction.zip
*/
