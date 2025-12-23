package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func main() {
	// target, err := url.Parse("https://alpha-sepolia.starknet.io/gateway/")
	target, err := url.Parse("https://feeder.alpha-sepolia.starknet.io/feeder_gateway/")
	if err != nil {
		panic(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Director = func(req *http.Request) {
		printReq(req, "RECEIVED REQUEST")

		println("a", req.URL.String())

		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host

		req.URL.Path = singleJoiningSlash(target.Path, req.URL.Path)
		req.URL.RawPath = req.URL.Path

		println("b", req.URL.String())

		printReq(req, "FORWARDED REQUEST")
	}

	proxy.ModifyResponse = gzipResponse

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: proxy,
	}

	println("proxy listening on", server.Addr)
	println("proxy forwarding to", target.String())

	err = server.ListenAndServe()
	if err != nil {
		panic(err)
	}

	println("Finished ... Ok")
}

func gzipResponse(resp *http.Response) error {
	printResp(resp, "UPSTREAM RESPONSE")

	resp.Header.Del("Content-Length")
	resp.Header.Set("Content-Encoding", "gzip")

	originalBody := resp.Body

	pr, pw := io.Pipe()

	go func() {
		println("a0")
		gz := gzip.NewWriter(pw)

		_, err := io.Copy(gz, originalBody)
		if err != nil {
			println("err0", err)
			pw.CloseWithError(err)
			return
		}

		if err = gz.Close(); err != nil {
			println("err2", err)
			pw.CloseWithError(err)
			return
		}

		if err = pw.Close(); err != nil {
			println("err3", err)
			return
		}

		if err = originalBody.Close(); err != nil {
			println("err1", err)
			pw.CloseWithError(err)
			return
		}
		println("a1")
	}()

	resp.Body = pr
	return nil
}

func printReq(req *http.Request, message string) {
	dump, _ := httputil.DumpRequest(req, false)
	println(message + "\n" + string(dump))
}

func printResp(resp *http.Response, message string) {
	dump, _ := httputil.DumpResponse(resp, false)
	println(message + "\n" + string(dump))
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}
