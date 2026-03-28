package url

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
	"url_shorty.com/models"
	repos "url_shorty.com/repositories"
)

type CreateUrlRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func CreateUrl(repo repos.UrlRepository, hash *helpers.Hash) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateUrlRequest
		ctx := c.Request.Context()

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Invalid URL."})
			return
		}

		id, err := repo.Insert(models.Url{Url: req.URL}, ctx)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save your URL. Try again later."})
			return
		}

		str, err := hash.EncodeByInt64(*id)

		if err != nil {
			_ = repo.Delete(*id, ctx)

			c.JSON(http.StatusInternalServerError, gin.H{"message": err})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"url": *str})
	}
}
