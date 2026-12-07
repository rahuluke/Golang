package main

<<<<<<< HEAD
import (
	"fmt"
	"log"
	"net/http"

	"github.com/rahuluke/mongo/router"
)

func main() {
	fmt.Println("MongoDB API")
	r := router.Router()
	fmt.Println("Server is getting started....")
	log.Fatal(http.ListenAndServe(":4000", r))
	fmt.Println("Listening at port 4000.... ")
=======
import "fmt"

func main() {
	fmt.Println("MongoDB API")
>>>>>>> e8d9e470aa949dcb76d2fc62797ba1be145dae41
}
