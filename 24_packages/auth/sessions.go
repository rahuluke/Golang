package auth

//1
// func GetSession() string {
// 	return "loggedin"
// }

//2
func extractSession() string {
	return "loggedin"
}

func GetSession() string {
	return extractSession()
}
