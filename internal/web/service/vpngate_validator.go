package service

import (
	"bytes"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

// VPNGateValidator performs connectivity and latency checks on a list of servers.
type VPNGateValidator struct{}

type vpnGateCheckResult struct {
	index       int
	localPing   int64
	httpLatency int64
	isAlive     bool
}

var vpnGateMSRegex = regexp.MustCompile(`[=<]\s*(\d+)ms|time[=<]\s*(\d+)\.?(\d*)\s*ms`)

// Validate runs parallel latency checks and annotates each server with ping/HTTP latency.
func (VPNGateValidator) Validate(servers []VPNGateServer) []VPNGateServer {
	tasks := make(chan int, len(servers))
	results := make(chan vpnGateCheckResult, len(servers))
	workers := 30
	if len(servers) < workers {
		workers = len(servers)
	}
	for i := 0; i < workers; i++ {
		go func() {
			for index := range tasks {
				server := servers[index]
				ping := server.LocalPing
				alive := server.OpenVPNConfig != ""
				if server.Proto == "tcp" && server.Port != "" {
					alive = testVPNGateTCP(server.IP, server.Port)
				}
				if ping < 0 {
					ping = pingVPNGateIP(server.IP)
				}
				if alive && ping < 0 {
					ping = 999999
				}
				httpLat := measureVPNGateHTTPLatency(server.IP)
				results <- vpnGateCheckResult{
					index:       index,
					localPing:   ping,
					httpLatency: httpLat,
					isAlive:     alive,
				}
			}
		}()
	}
	for i := range servers {
		tasks <- i
	}
	close(tasks)

	checked := make([]vpnGateCheckResult, len(servers))
	for range servers {
		res := <-results
		checked[res.index] = res
	}
	for i, res := range checked {
		servers[i].LocalPing = -1
		servers[i].HttpLatency = -1
		if res.isAlive {
			servers[i].LocalPing = res.localPing
			servers[i].HttpLatency = res.httpLatency
		}
	}
	return servers
}

// warpDial connects through the local WARP SOCKS5 proxy (127.0.0.1:40000),
// falling back to a direct connection if the proxy is unavailable.
func warpDial(network, addr string, timeout time.Duration) (net.Conn, error) {
	dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:40000", nil, proxy.Direct)
	if err != nil {
		return net.DialTimeout(network, addr, timeout)
	}
	type res struct {
		conn net.Conn
		err  error
	}
	ch := make(chan res, 1)
	go func() { c, e := dialer.Dial(network, addr); ch <- res{c, e} }()
	select {
	case r := <-ch:
		if r.err != nil {
			// proxy failed — fall back to direct
			return net.DialTimeout(network, addr, timeout)
		}
		return r.conn, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("warp dial timeout: %s", addr)
	}
}

func testVPNGateTCP(ip, port string) bool {
	conn, err := warpDial("tcp", net.JoinHostPort(ip, port), 4*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func measureVPNGateHTTPLatency(ip string) int64 {
	for _, port := range []string{"80", "443", "8080"} {
		start := time.Now()
		conn, err := warpDial("tcp", net.JoinHostPort(ip, port), 5*time.Second)
		if err == nil {
			conn.Close()
			return time.Since(start).Milliseconds()
		}
	}
	return -1
}

func pingVPNGateIP(ip string) int64 {
	args := []string{"-c", "1", "-W", "1", ip}
	if runtime.GOOS == "windows" {
		args = []string{"-n", "1", "-w", "1000", ip}
	}
	cmd := exec.Command("ping", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return -1
	}
	matches := vpnGateMSRegex.FindStringSubmatch(out.String())
	for _, match := range matches[1:] {
		if match == "" {
			continue
		}
		n, err := strconv.ParseInt(match, 10, 64)
		if err == nil {
			return n
		}
	}
	return -1
}

// commandExists checks whether a binary is available on PATH.
func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// openVPNLogWriter is a thread-safe writer that buffers OpenVPN output for success detection.
type openVPNLogWriter struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (w *openVPNLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

func (w *openVPNLogWriter) contains(s string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return strings.Contains(w.buf.String(), s)
}
