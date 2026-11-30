package main

import (
	"context"
	"encoding/json"
	"fmt"

	tele "gopkg.in/telebot.v4"
)

func main() {
	// err := SendMealDistributionEnrolmentPoll()
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// err = SendDriverEnrolmentPoll()
	// if err != nil {
	// 	fmt.Println(err)
	// }
}

func YandexCFHandler(ctx context.Context, request []byte) ([]byte, error) {
	//Checking if the payload is provided by the cloud trigger

	requestBody := CloudTriggerPayload{}
	err := json.Unmarshal(request, &requestBody)
	if err == nil {
		fmt.Println("Payload: ", requestBody)
		cloudTriggerHandler(requestBody)
	} else {
		fmt.Println("Not a cloud trigger payload")
	}

	//Checking if the payload is provided by Telegram
	var update tele.Update
	err = json.Unmarshal(request, &update)
	if err == nil {
		fmt.Println("This is a Telegram update, not logging it") //This is where Telegram upates will be processed
	} else {
		fmt.Println("Not a Telegram update")
	}

	body, err := json.Marshal(&ResponseBody{
		StatusCode: 200,
		Body:       "This response indicates that the cloud function successfully completed execution",
	})
	if err != nil {
		return nil, err
	}

	return body, nil
}

func cloudTriggerHandler(payload CloudTriggerPayload) {
	switch payload.Details.Payload {
	case "generateSKMealDistributionPolls":
		fmt.Println("Processing the meal distribution poll request")
		err := SendMealDistributionEnrolmentPoll()
		if err != nil {
			fmt.Println("An error has occurred while attempting to send the meal distribution poll: ", err)
		}
	case "generateDriversPolls":
		fmt.Println("Processing the driver's poll request")
		err := SendDriverEnrolmentPoll()
		if err != nil {
			fmt.Println("An error occurred while attempting to send the next drivers' poll: ", err)
		}
	default:
		fmt.Println("Unknown cloud trigger payload: ", payload.Details.Payload)
	}
}

type ResponseBody struct {
	StatusCode int    `json:"statusCode"`
	Body       string `json:"body"`
}
