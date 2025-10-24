package main

import (
	"log"
	"net/http"

	"go_blog_api/route" // import your route package
)

func main() {
	r := route.NewRouter()                     // initialize the router
	log.Fatal(http.ListenAndServe(":8080", r)) // start the server
}
