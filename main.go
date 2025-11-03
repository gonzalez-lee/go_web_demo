package main

import (
	"go_web_demo/routes"
)

func main() {
	router := routes.SetupRouter()
	router.Run(":8080")
}