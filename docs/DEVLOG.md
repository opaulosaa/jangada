## 2026-12-02

**Done**
- TCP listener on :8080, goroutine per connection
- Printing raw requests with %q

**Learned**
- HTTP is just text over a TCP byte stream; headers end with \r\n\r\n
- make([]byte, 0, 1024) has len 0, so Read fills nothing
- Browser retries on empty reply; cookies are shared across ports on localhost

**Questions / next**
- What happens without the `go` keyword? (test with time.Sleep)
- Task 2: write the HTTP response