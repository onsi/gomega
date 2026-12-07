//go:build ignore

// supported-go.go prints the Go releases that Go itself supports, newest first, one "1.N" per line:
// the stable releases listed at https://go.dev/dl/?mode=json, collapsed to their minor versions.
// scripts/deps.sh runs it with `go run`; it needs only the standard library.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://go.dev/dl/?mode=json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "supported-go:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	var releases []struct {
		Version string
		Stable  bool
	}
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		fmt.Fprintln(os.Stderr, "supported-go:", err)
		os.Exit(1)
	}
	seen := map[string]bool{}
	for _, r := range releases { // newest first
		if !r.Stable {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(r.Version, "go"), ".")
		if len(parts) < 2 {
			continue
		}
		minor := parts[0] + "." + parts[1]
		if !seen[minor] {
			seen[minor] = true
			fmt.Println(minor)
		}
	}
	if len(seen) == 0 {
		fmt.Fprintln(os.Stderr, "supported-go: no stable releases found")
		os.Exit(1)
	}
}
