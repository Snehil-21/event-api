package main

import (
	"github.com/Snehil-21/events/db"
	"github.com/Snehil-21/events/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":30303")
}
