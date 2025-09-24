package main

import (
	"fmt"
	"journeys_BE/config"
	"journeys_BE/routes"
)

func main() {
	config.ConnectDB()
	r := routes.SetupRouter()
	fmt.Println("🚀 WatchWise API berjalan di http://localhost:8080 🚀")
	r.Run(":8080")
}