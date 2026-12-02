# Devlog

A day-by-day log of building jangada: what I did, what I learned, and what's next.

---

## 2026-12-02

**Done**
- TCP listener on `:8080`, one goroutine per connection
- Read raw request bytes and print them with `%q`
- Hand-built HTTP/1.1 response (`200 OK`, `Content-Type`, `Content-Length`, body)

**Learned**
- TCP delivers a stream of bytes, not messages. HTTP is just text with an agreed format on top of it.
- A request is: request line, headers, an empty line (`\r\n\r\n`), then an optional body. Responses follow the same structure.
- `net.Listen` returns a listener; each `Accept` returns a new connection.
- `make([]byte, 0, 1024)` has length 0, so `Read` fills nothing. Use `make([]byte, 1024)`.
- Slicing with `buf[:n]` keeps only the bytes actually read; the rest of the buffer is zeros.
- `Printf` prints, `Sprintf` builds a string, `Fprintf` writes to a destination such as a connection.
- Each `%` verb needs exactly one argument, in order. Otherwise Go prints things like `%!s(int=16)` and `%!(EXTRA ...)`.
- `len` counts bytes, not characters. `"olá, da jangada"` has 15 characters but 16 bytes, because `á` takes 2 bytes in UTF-8. `Content-Length` also counts bytes.
- Without `Content-Length`, without chunked encoding and without closing the connection, the client cannot know where the body ends and waits forever. HTTP/1.1 has three ways to mark the end of a body: `Content-Length`, `Transfer-Encoding: chunked`, or closing the connection.
- Browsers retry when they get an empty reply, and send many more headers than curl (`Connection: keep-alive`, `Accept-Encoding`, `Accept-Language`, `Sec-Fetch-*`).
- Cookies are scoped by host, not by port: my server received a cookie set by another app running on `localhost`.
- On Windows PowerShell, use `curl.exe` instead of `curl`.

**Next**
- Experiment: remove the `go` keyword, add `time.Sleep`, and send two requests at the same time
- Parse the request line (method, path, version) and headers