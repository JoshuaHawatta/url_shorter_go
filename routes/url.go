package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
	repos "url_shorty.com/repositories"
	urlUC "url_shorty.com/usecases/url"
)

func urlRoutes(apiVersionGroup *gin.RouterGroup, db *sql.DB, hash *helpers.Hash) {
	var repo repos.UrlRepository = repos.NewUrlRepository(db)

	g := apiVersionGroup.Group("url")

	g.DELETE(":id", urlUC.DeleteUrl(repo))
	g.PATCH(":id", urlUC.UpdateUrl(repo))
	g.POST("", urlUC.CreateUrl(repo, hash))
	g.GET("", urlUC.ListUrls(repo, hash))
}
