package models

import "time"

type Url struct {
	Id        int64     `json:"id"`
	Url       string    `json:"url"`
	ExpiresIn time.Time `json:"expiresIn"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

type UrlWithShortCode struct {
	ShortUrl string `json:"shortUrl"`
	Url
}
