package router

import (
	"embed"
	"io/fs"
	"net/http"
	"github.com/gin-gonic/gin"
	"fmt"

	"forge.nhmk.de/khuong/kurz/internal/handlers"
)

//go:embed frontend
var frontend embed.FS

func SetupRouter(h *handlers.Handler) (*gin.Engine, error) {
	router := gin.Default()
	router.GET("/api/url", h.GetUrls)
	router.GET("/api/url/:code", h.GetCode)
	router.POST("/api/url", h.PostUrl)

	frontendFS, err := fs.Sub(frontend, "frontend")
	if err != nil {
		return nil, fmt.Errorf("Embedded frontend error: %v", err)
	}
	httpFS := http.FS(frontendFS)
	router.GET("/", func(c *gin.Context) {
		c.FileFromFS("", httpFS)
	})
	router.GET("/favicon.ico", func(c *gin.Context) {
		c.FileFromFS("favicon.ico", httpFS)
	})
	router.GET("/assets/:name", func(c *gin.Context) {
		c.FileFromFS("assets/"+c.Param("name"), httpFS)
	})

	router.GET(":code", h.Redirect)

	return router, nil
}
