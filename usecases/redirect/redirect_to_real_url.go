package redirect

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"url_shorty.com/helpers"
	repos "url_shorty.com/repositories"
)

func RedirectToRealUrl(
	repo repos.UrlRepository,
	hash *helpers.Hash,
	cache helpers.Cache[string],
) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Param("code")

		if code == "" || code == "null" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid code"})
			return
		}

		id, err := hash.DecodeToInt64(code)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "An error ocurred while fetching your URL. Please, try again later."})
			return
		}

		var originalUrlKey = "url:" + code

		if val, ok := cache.Get(originalUrlKey); ok {
			if val == "" {
				c.JSON(http.StatusNotFound, gin.H{"message": "Could not find your URL."})
				return
			}

			c.Redirect(http.StatusMovedPermanently, val)
			return
		}

		u, err := repo.GetByID(id, c.Request.Context())

		if err != nil {
			if err == sql.ErrNoRows {
				cache.Set(originalUrlKey, "", 1*time.Minute)

				c.JSON(http.StatusNotFound, gin.H{"message": "Could not find your URL. Please, try again later."})
				return
			}

			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		if u.Url == "" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Could not find your URL. Please, try again."})
			return
		}

		cache.Set(originalUrlKey, u.Url, 8*time.Minute)
		c.Redirect(http.StatusTemporaryRedirect, u.Url)
	}
}
