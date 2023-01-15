package monitoring

import (
	"log"
	"net/http"
	"net/url"
)

type ServiceSatatusInterface interface {
	SetLivez(val bool)
	SetReadyz(val bool)
	Handler() http.HandlerFunc
}

type ServiceSatatus struct {
	livez  bool
	readyz bool
}

func (status *ServiceSatatus) SetLivez(val bool) {
	status.livez = val
}

func (status *ServiceSatatus) SetReadyz(val bool) {
	status.readyz = val
}

func (status *ServiceSatatus) Handler() http.HandlerFunc {
	return status.handleRequest
}

func (status *ServiceSatatus) handleRequest(res http.ResponseWriter, req *http.Request) {
	res.Header().Add("content-type", "text/plain")

	url, _ := url.ParseRequestURI(req.RequestURI)
	log.Println(url.Path)

	switch url.Path {
	case "/healthz", "/livez":
		if status.livez {
			res.WriteHeader(http.StatusOK)
		} else {
			res.WriteHeader(http.StatusServiceUnavailable)
		}
	case "/readyz":
		if status.livez {
			res.WriteHeader(http.StatusOK)
		} else {
			res.WriteHeader(http.StatusServiceUnavailable)
		}
	default:
		res.WriteHeader(http.StatusNotFound)
	}
}
