package main

import (
	"fmt"
	"log"
	"os"

	"url_shorty.com/db"
	"url_shorty.com/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const envVarFile = ".env"

func main() {
	if _, err := os.Stat(".env"); err == nil {
		err := godotenv.Load(envVarFile)

		if err != nil {
			fmt.Println("WARNING: " + envVarFile + " was not loaded successfuly. The app might not work as excpected")
		}
	}

	conn, err := db.Conn()

	if err != nil {
		panic(err)
	}

	defer conn.Close()

	server := gin.Default()

	server.Use(corsMiddleware())
	routes.RegisterRoutes(server, conn)

	err = server.Run(":" + os.Getenv("APP_PORT"))

	if err != nil {
		log.Fatalf("Fail to run server: %v", err)
	} else {
		fmt.Printf("server started")
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// Preflight request
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
