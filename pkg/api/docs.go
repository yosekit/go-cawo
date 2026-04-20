package api

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	apidocs "github.com/yosekit/go-cawo/api"
	webui "github.com/yosekit/go-cawo/web"
)

func registerUIDocsRoutes(router *gin.Engine) {
	router.GET("/api/v1/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", apidocs.OpenAPISpec)
	})

	router.GET("/swagger/*path", swaggerUI)

	distFS, err := fs.Sub(webui.Assets, "dist")
	if err != nil {
		log.Printf("web UI: dist: %v", err)
	} else {
		router.StaticFS("/web/app", http.FS(distFS))
	}

	router.GET("/dashboard", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/web/app/")
	})
}

const swaggerUIPage = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>CAWO API — Swagger UI</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.min.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-standalone-preset.min.js"></script>
<script>
window.onload = () => {
  window.ui = SwaggerUIBundle({
    url: "/api/v1/docs",
    dom_id: '#swagger-ui',
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    layout: "StandaloneLayout"
  });
};
</script>
</body>
</html>`

func swaggerUI(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, swaggerUIPage)
}
