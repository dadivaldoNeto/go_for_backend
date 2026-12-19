package main

import (
	"net/http"
	"fmt"
//	"github.com/gin-gonic/gin"
//	"golang.org/x/oauth2/google"
)

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello, world")
	})

	http.ListenAndServe(":8081", nil)
}
