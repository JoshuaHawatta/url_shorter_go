package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
	repos "url_shorty.com/repositories"
	redirectUC "url_shorty.com/usecases/redirect"
)

func redirectRoute(apiVersionGroup *gin.RouterGroup, db *sql.DB, hash *helpers.Hash) {
	var repo repos.UrlRepository = repos.NewUrlRepository(db)
	var urlCache = helpers.NewCacheService[string]()

	apiVersionGroup.GET(":code", redirectUC.RedirectToRealUrl(repo, hash, urlCache))
}
