// Package apitest holds black-box API tests for QuickCart.
//
// TestMain starts the demo app on a free port (or uses BASE_URL when it is set,
// for running against a deployed environment), waits until it is healthy, runs
// the tests and stops the app.
package apitest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/seifeldineadel/go-api-tests/client"
)

var (
	baseURL  string
	password = envOr("QC_PASSWORD", "Passw0rd!") // seeded demo account, not a real secret
)

const (
	alex = "alex@quickcart.test"
	sam  = "sam@quickcart.test"
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	if url := os.Getenv("BASE_URL"); url != "" {
		baseURL = url
		return m.Run()
	}

	port, err := freePort()
	if err != nil {
		fmt.Fprintln(os.Stderr, "no free port:", err)
		return 1
	}
	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)

	cmd := exec.Command("node", filepath.Join("..", "app", "server.mjs"))
	cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port), "ALLOW_RESET=1")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start app:", err)
		return 1
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()

	if err := waitHealthy(baseURL, 10*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func waitHealthy(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		res, err := http.Get(url + "/health")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("QuickCart did not become healthy at " + url)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// --- helpers shared by the tests ---

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func api() *client.Client { return client.New(baseURL) }

func signIn(t *testing.T, email string) *client.Client {
	t.Helper()
	s, err := api().Login(ctx(t), email, password)
	if err != nil {
		t.Fatalf("sign in as %s: %v", email, err)
	}
	return api().WithToken(s.Token)
}

// wantAPIError asserts err is an API error with the given status and code.
func wantAPIError(t *testing.T, err error, status int, code string) {
	t.Helper()
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want API error %d %s, got %v", status, code, err)
	}
	if apiErr.Status != status || apiErr.Code != code {
		t.Fatalf("want %d %s, got %d %s (%s)", status, code, apiErr.Status, apiErr.Code, apiErr.Message)
	}
}
