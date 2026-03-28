package url

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
	"url_shorty.com/models"
	repos "url_shorty.com/repositories"
)

func ListUrls(repo repos.UrlRepository, hash *helpers.Hash) gin.HandlerFunc {
	return func(c *gin.Context) {
		urls, err := repo.Get(c.Request.Context())

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch URLs right now. Try again later."})
			return
		}

		var shortUrls []models.UrlWithShortCode

		for _, url := range urls {
			str, err := hash.EncodeByInt64(url.Id)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch URLs right now. Try again later."})
				return
			}

			shortUrls = append(shortUrls, models.UrlWithShortCode{
				Url:      url,
				ShortUrl: os.Getenv("APP_LINK") + "v1/" + *str,
			})
		}

		if len(shortUrls) > 0 {
			c.JSON(http.StatusOK, shortUrls)
		} else {
			c.JSON(http.StatusOK, []int8{})
		}
	}
}
