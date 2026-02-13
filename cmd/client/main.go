package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"rest-api/internal/models"
)

func main() {
	req := models.CreateUserRequest{
		Name:  "John Smith",
		Email: "john@john.com",
	}

	b, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}

	resp, err := http.Post("http://localhost:8080/users", "application/json", bytes.NewBuffer(b))
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != http.StatusCreated {
		panic("failed to create user")
	}

	var responseAPI models.CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseAPI); err != nil {
		panic(err)
	}

	fmt.Println("new user created: ", responseAPI)
}
