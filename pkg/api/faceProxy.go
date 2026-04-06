package api

import (
	"crypto/tls"
	"fmt"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func (hs *HTTPServer) FaceReverseProxy(c *models.ReqContext, res http.ResponseWriter, req *http.Request) {
	serveReverseProxy(setting.PlatformUrl, res, req, hs)
}

func serveReverseProxy(target string, res http.ResponseWriter, req *http.Request, hs *HTTPServer) {
	url, _ := url.Parse(target)

	//hs.log.Info("serveReverseProxy Input: ",fmt.Sprintf("%s",req))
	//fmt.Println("serveReverseProxy : ", req)

	proxy := httputil.NewSingleHostReverseProxy(url)

	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	req.URL.Host = url.Host
	req.URL.Scheme = url.Scheme
	req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
	req.Header.Del("Origin")
	req.Host = url.Host

	//fmt.Println("serveReverseProxy Updated: ", req)
	hs.log.Info("serveReverseProxy Output: ", fmt.Sprintf("%s", req))

	proxy.ServeHTTP(res, req)
}

// func serveReverseProxy(target string, res http.ResponseWriter, req *http.Request) {
// 	url, _ := url.Parse(target)

// 	fmt.Println("serveReverseProxy : ", req)

// 	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
// 	proxy := &httputil.ReverseProxy{
// 			Director: func(req *http.Request) {
// 					req.URL.Scheme = url.Scheme
// 					req.URL.Host = url.Host
// 					req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
// 					req.Header.Del("Origin")
// 			},
// 	}
// 	fmt.Println("proxy",proxy.Director)
// 	proxy.ServeHTTP(res, req)
// }
