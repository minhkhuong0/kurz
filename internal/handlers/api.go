package handlers

import (
	"context"
	"fmt"
	"forge.nhmk.de/khuong/kurz/internal/db"
	"github.com/gin-gonic/gin"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"time"
)

type Handler struct {
	Repo           db.UrlRepository
	DefaultLength  int
	InsertAttempts int
}

type postUrlRequest struct {
	Url string `json:"url" binding:"required"`
	Ttl string `json:"ttl"`
}

const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ" +
	"0123456789"

func generateCode(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func (h *Handler) GetUrls(c *gin.Context) {
	ctx := context.Background()
	urls, err := h.Repo.ListUrls(ctx)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{
			"error": "Internal database error",
		})
		log.Printf("Error getting urls from database: %v", err)
		return
	}
	c.IndentedJSON(http.StatusOK, urls)
}

func (h *Handler) GetCode(c *gin.Context) {
	code := c.Param("code")
	url, err := h.retrieveCode(code)
	if err != nil {
		c.String(http.StatusNotFound, "404 code not found\n")
		return
	}
	c.IndentedJSON(http.StatusOK, url)
}

func validateUrl(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme == "" || u.Host == "" {
		return false
	}
	return true
}

func (h *Handler) PostUrl(c *gin.Context) {
	var rq postUrlRequest
	if err := c.BindJSON(&rq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON: " + err.Error(),
		})
		return
	}

	if !validateUrl(rq.Url) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Error parsing URL",
		})
		return
	}

	ttl := time.Hour
	if rq.Ttl != "" {
		var err error
		ttl, err = time.ParseDuration(rq.Ttl)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid time to live",
			})
			return
		}
	}

	ctx := context.Background()
	createdAt := time.Now().UTC()
	for i := 0; i < h.InsertAttempts; i++ {
		code := generateCode(h.DefaultLength)
		_, err := h.retrieveCode(code)
		if err != nil {
			arg := db.CreateUrlParams{
				Code:      code,
				Url:       rq.Url,
				CreatedAt: createdAt,
				ExpiresAt: createdAt.Add(ttl),
			}
			err := h.Repo.CreateUrl(ctx, arg)
			if err != nil {
				log.Printf("Error inserting to database: %v", err)
			} else {
				c.IndentedJSON(http.StatusCreated, arg)
				return
			}
		}
	}
	c.IndentedJSON(http.StatusServiceUnavailable, gin.H{
		"error": "Can't find free short code in database. Please try again.",
	})
}

func (h *Handler) expireCode(url db.Shorturl) bool {
	if time.Now().Compare(url.ExpiresAt) == 1 {
		ctx := context.Background()
		h.Repo.DeleteUrl(ctx, url.Code)
		return true
	}
	return false
}

func (h *Handler) retrieveCode(code string) (db.Shorturl, error) {
	ctx := context.Background()
	url, err := h.Repo.GetUrl(ctx, code)
	if err != nil {
		return db.Shorturl{}, fmt.Errorf("Code not in database: %w", err)
	} else if h.expireCode(url) {
		return db.Shorturl{}, fmt.Errorf("Code expired")
	}
	return url, nil
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	url, err := h.retrieveCode(code)
	if err != nil {
		c.String(http.StatusNotFound, "404 page not found\n")
		return
	}
	c.Redirect(http.StatusMovedPermanently, url.Url)
}
