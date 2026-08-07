package backend

import (
	"net/http/httputil"
	"net/url"
)

type Backend struct {
	URL                *url.URL // this stores in map as like http, url, route, server like localhost:9000, http, "/"
	Alive              bool
	ReverseProxy       *httputil.ReverseProxy // this is like takes an incoming HTTP request, forwards it to a destination server, fetches the response, and sends that response back to the original client.
	CurrentConnections int
}

func NewBackend(url *url.URL, alive bool, reverseproxy *httputil.ReverseProxy) *Backend {
	return &Backend{
		URL:                url,
		Alive:              alive,
		ReverseProxy:       reverseproxy,
		CurrentConnections: 0,
	}
}

func (b *Backend) IsAlive() bool {
	return b.Alive
}

func (b *Backend) SetAlive(alive bool) {
	b.Alive = alive
}

func (b *Backend) IncrementConnections() {
	b.CurrentConnections++
}

func (b *Backend) DecrementConnections() {
	b.CurrentConnections--
}

func (b *Backend) Connections() int {
	return b.CurrentConnections
}
