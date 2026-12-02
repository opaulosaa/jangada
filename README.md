jangada

An HTTP/1.1 server built from raw TCP sockets in Go. No net/http.

A jangada is the traditional wooden raft of fishermen in Ceará, Brazil: handmade, minimal, and no engine. This project follows the same idea: an HTTP server built by hand on top of a raw TCP socket, without relying on Go's net/http package.

Why

Most web projects hide the interesting parts inside a framework. Calling an API and rendering JSON doesn't show how the web actually works underneath.

The goal here is to learn by building the layers myself:

how a TCP connection delivers a stream of bytes, not messages
how HTTP/1.1 messages are framed (request line, headers, \r\n\r\n, body)
how a server handles many clients concurrently
how features like keep-alive, chunked transfer and gzip actually work
Status

🚧 Work in progress. Built step by step, and every step is documented in docs/DEVLOG.md.

Currently the server:

Currently the server:

- listens on TCP port `8080`
- accepts connections and handles each one in its own goroutine
- reads the raw request bytes and prints them
- replies with a hand-built HTTP/1.1 response (`200 OK` with `Content-Length`)
Roadmap
[x] Raw TCP listener, one goroutine per connection
[x] Read and inspect raw HTTP requests
[x] Write a hand-built HTTP response
[ ] Parse the request line and headers
[ ] Read request bodies using Content-Length
[ ] Simple router (/, /echo/{text}, /files/{name})
[ ] Proper status codes (400, 404, 405)
[ ] Keep-alive connections
[ ] Read timeouts and request size limits
[ ] Graceful shutdown
[ ] gzip compression via Accept-Encoding
[ ] Transfer-Encoding: chunked
[ ] Benchmarks against net/http
Running

Requires Go 1.22+.

bash
go run .

In another terminal:

bash
curl -v http://localhost:8080/hello

On Windows PowerShell, use curl.exe instead of curl.

References
RFC 9112: HTTP/1.1 message syntax
RFC 9110: HTTP semantics
Go net package