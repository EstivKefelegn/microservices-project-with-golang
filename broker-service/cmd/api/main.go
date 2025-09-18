package main

import (
	"fmt"
	"net/http"
)

var webPort = "8000"

type Config struct{}

func main() {
	app := Config{}

	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}
	
	fmt.Println("Server is runing on port 8000")
	err := srv.ListenAndServe()
	if err != nil {
		panic(err)
	}
}