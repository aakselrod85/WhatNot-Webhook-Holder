package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/SaloEater/WhatNot-Webhook-Holder/service"
)

func (a *API) BreakPriceRanges(w http.ResponseWriter, r *http.Request) (any, error) {
	request := service.BreakHitsRequest{}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("An error occurred during reading body of break price ranges: " + err.Error())
		return nil, err
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		fmt.Println("An error occurred during unmarshalling body of break price ranges: " + err.Error())
		return nil, err
	}
	return a.Service.BreakPriceRanges(&request)
}
