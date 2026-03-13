package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	target, _ := url.Parse("http://localhost:8081")
	proxy := httputil.NewSingleHostReverseProxy(target)

	http.HandleFunc("/", func(resp http.ResponseWriter, req *http.Request) {
		println("Прокси:", req.Method, req.URL.Path)

		proxy.ServeHTTP(resp, req)
	})

	http.ListenAndServe(":9090", nil)
}
