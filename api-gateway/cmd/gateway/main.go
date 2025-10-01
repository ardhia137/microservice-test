package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"microservice-test/pkg/common/config"
	jwtc "microservice-test/pkg/common/jwt"
	"net/http/httputil"
	"net/url"
)

func proxy(target string) gin.HandlerFunc {
	u, _ := url.Parse(target)
	p := httputil.NewSingleHostReverseProxy(u)
	return func(c *gin.Context) { p.ServeHTTP(c.Writer, c.Request) }
}

func main() {
	cfg := config.New()
	r := gin.Default()

	// Public auth endpoints
	r.Any("/auth/*any", proxy(cfg.AuthUpstream))

	// Protected user endpoints – simple token check before proxy
	r.Any("/users/*any", func(c *gin.Context) {
		tok := c.GetHeader("Authorization")
		if tok == "" {
			c.AbortWithStatus(401)
			return
		}
		if _, err := jwtc.Parse(cfg.JWTSecret, trimBearer(tok)); err != nil {
			c.AbortWithStatus(401)
			return
		}
		proxy(cfg.UserUpstream)(c)
	})

	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatal(err)
	}
}

func trimBearer(s string) string {
	if len(s) > 7 && s[:7] == "Bearer " {
		return s[7:]
	}
	return s
}
