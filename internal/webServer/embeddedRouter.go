package webServer

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func registerEmbeddedRoutes(r *gin.Engine, content fs.FS) {
	// Generic web application dist paths
	r.GET("/assets/*filepath", func(c *gin.Context) {
		serveEmbeddedFile(c.Writer, c.Request, content, "assets", c.Param("filepath"))
	})
	r.GET("/favicon.ico", func(c *gin.Context) {
		serveEmbeddedFile(c.Writer, c.Request, content, "", "favicon.svg")
	})
	r.GET("/", func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.String(), "/assets/") {
			http.NotFound(c.Writer, c.Request)
			return
		}
		serveEmbeddedFile(c.Writer, c.Request, content, "", "index.html")
	})
}

func serveEmbeddedFile(w http.ResponseWriter, r *http.Request, content fs.FS, prefix string, filepath string) {
	if filepath == "" || strings.HasSuffix(filepath, "/") {
		filepath = path.Join(filepath, "index.html")
	}

	fullPath := path.Join(prefix, filepath)

	data, err := fs.ReadFile(content, fullPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.ServeContent(
		w,
		r,
		path.Base(fullPath),
		time.Time{},
		bytes.NewReader(data),
	)
}
