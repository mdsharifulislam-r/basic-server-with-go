package service

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/mdhsharifulislam-r/test/utils"
)

type UserStruct struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var users []UserStruct

func RootHanlder(w http.ResponseWriter, r *http.Request) {
	utils.SendResponse(w, utils.SendResponseStruct{
		StatusCode: 200,
		Message:    "Server choltese mama!!",
		Status:     true,
	})
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendResponse(w, utils.SendResponseStruct{
			StatusCode: 403,
			Message:    "Method not allowed",
			Status:     false,
		})
		return
	}
	var user UserStruct

	json.NewDecoder(r.Body).Decode(&user)

	users = append(users, user)

	utils.SendResponse(w, utils.SendResponseStruct{
		StatusCode: 201,
		Message:    "User Registerd Successfully",
		Status:     true,
		Data:       user,
	})
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendResponse(w, utils.SendResponseStruct{
			StatusCode: 403,
			Status:     false,
			Message:    "Method not allowed",
		})
		return
	}

	var user UserStruct

	json.NewDecoder(r.Body).Decode(&user)

	index := slices.IndexFunc(users, func(userE UserStruct) bool {
		return userE.Email == user.Email
	})

	if index == -1 {
		utils.SendResponse(w, utils.SendResponseStruct{
			StatusCode: 404,
			Status:     false,
			Message:    "User not Exist",
		})

		return
	}

	existUser := users[index]

	if existUser.Password != user.Password {
		utils.SendResponse(w, utils.SendResponseStruct{
			StatusCode: 401,
			Status:     false,
			Message:    "Invalid Credinitials",
		})
		return
	}

	utils.SendResponse(w, utils.SendResponseStruct{
		StatusCode: 200,
		Status:     true,
		Message:    "User login Successfully",
		Data: UserStruct{
			Email: user.Email,
		},
	})
}
