package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/SaloEater/WhatNot-Webhook-Holder/service"
)

func (a *API) BreakBuild(w http.ResponseWriter, r *http.Request) (any, error) {
	request := service.BreakHitsRequest{}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("An error occurred during reading body of break build: " + err.Error())
		return nil, err
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		fmt.Println("An error occurred during unmarshalling body of break build: " + err.Error())
		return nil, err
	}
	return a.Service.BreakBuild(&request)
}
