package core

import (
	"net/http"
)

type Request struct {
	Url string
	Method string
}

func (this *Request) Init(url string, method string) {
	this.Url = url
	this.Method = method
}

func (this *Request) Execute() (*http.Response, error) {
	return http.Get(this.Url)
}
