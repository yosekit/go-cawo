package api

import (
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	webui "github.com/yosekit/go-cawo/web"
)

const landingPageHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>CAWO — Carbon-Aware Workload Orchestrator</title>
  <style>
    :root { color-scheme: dark; }
    body {
      margin: 0; min-height: 100vh; display: grid; place-items: center;
      font-family: Inter, system-ui, sans-serif;
      background: #0a0a0b; color: #e8e8ea;
    }
    main { max-width: 32rem; padding: 2rem; text-align: center; }
    h1 { font-size: 1.5rem; font-weight: 600; margin: 0 0 0.75rem; }
    p { color: #9a9aa3; line-height: 1.6; margin: 0 0 1.5rem; }
    a {
      display: inline-block; padding: 0.65rem 1.25rem; border-radius: 0.5rem;
      background: #3ecf8e; color: #0a0a0b; text-decoration: none; font-weight: 600;
    }
    a:hover { filter: brightness(1.05); }
  </style>
</head>
<body>
  <main>
    <h1>CAWO</h1>
    <p>Carbon-Aware Workload Orchestrator — планирование вычислительных задач с учётом углеродной интенсивности регионов.</p>
    <a href="/dashboard/">Открыть панель</a>
  </main>
</body>
</html>`

func registerUIRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(landingPageHTML))
	})

	router.GET("/dashboard", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/dashboard/")
	})
	router.GET("/web/app", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/dashboard/")
	})
	router.GET("/web/app/*legacyPath", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/dashboard/")
	})

	distFS, err := fs.Sub(webui.Assets, "dist")
	if err != nil {
		log.Printf("web UI: dist: %v", err)
		return
	}

	router.GET("/dashboard/*filepath", func(c *gin.Context) {
		serveDashboardAsset(c, distFS, c.Param("filepath"))
	})
}

func serveDashboardAsset(c *gin.Context, distFS fs.FS, requestPath string) {
	name := strings.TrimPrefix(requestPath, "/")
	if name == "" || strings.Contains(name, "..") {
		name = "index.html"
	} else if _, err := fs.Stat(distFS, name); err != nil {
		// SPA: неизвестный путь → index.html (внутренняя навигация без History API)
		name = "index.html"
	}

	data, err := fs.ReadFile(distFS, name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	if strings.HasSuffix(name, ".html") {
		ctype = "text/html; charset=utf-8"
	}
	c.Data(http.StatusOK, ctype, data)
}
