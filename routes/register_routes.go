package routes

import (
	"database/sql"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
)

const apiVersionGroup = "/v1"

func RegisterRoutes(c *gin.Engine, db *sql.DB) {
	v1 := c.Group(apiVersionGroup)
	hash, err := helpers.NewHashService(os.Getenv("HASH_ID_SECRET"))

	if err != nil {
		log.Fatal(err)
	}

	health(v1)
	redirectRoute(v1, db, hash)
	urlRoutes(v1, db, hash)
}
