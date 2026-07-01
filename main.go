// @title Go Music API
// @version 1.0
// @description Unified cross-platform music search and resolving API based on music-lib.
// @host localhost:8080
// @BasePath /
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/guohuiyuan/go-music-api/router"
	"github.com/guohuiyuan/go-music-api/service"
)

func serverPort() string {
	port := strings.TrimSpace(os.Getenv("GO_MUSIC_PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("PORT"))
	}
	if port == "" {
		port = "8080"
	}
	return strings.TrimPrefix(port, ":")
}

func main() {
	service.CM.Load()
	fmt.Println("Cookies loaded")

	r := router.SetupRouter()
	port := serverPort()

	fmt.Printf("Music API Server is running on http://localhost:%s\n", port)
	fmt.Printf("Swagger API docs: http://localhost:%s/swagger/index.html\n", port)
	if err := r.Run(":" + port); err != nil {
		panic("Failed to start server: " + err.Error())
	}
}
