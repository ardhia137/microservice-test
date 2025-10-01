package http

import (
	"fmt"
	"net/http"
)

func Listen(hostport string, handler http.Handler) error {
	return http.ListenAndServe(fmt.Sprintf(":%s", hostport), handler)
}
