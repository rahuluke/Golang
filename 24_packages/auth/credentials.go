// we can access these function here and inside same folder but not outside the auth folders in packages.go file

// to asses these in packages.go file we need to uppcase the funcitons names first character only    example - loginWithCredentials to LoginWithCredentials

package auth

import "fmt"

// func loginWithCredentials(username string, password string) {
// 	fmt.Println("login user using", username, password)
// }

func LoginWithCredentials(username string, password string) {
	fmt.Println("login user using", username, password)
}
