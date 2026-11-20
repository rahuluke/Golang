package main

import (
	"fmt"

	"github.com/codersgyan/podcast/auth"
	"github.com/codersgyan/podcast/user"
)

func main() {
	auth.LoginWithCredentials("CodersGyan", "Secr")
	session := auth.GetSession()
	fmt.Println("USER:", session)

	user := user.User{
		Email: "email@123@gmail.c",
		Name:  "Jone DOe",
	}

	fmt.Println(user.Email, user.Name)

}
