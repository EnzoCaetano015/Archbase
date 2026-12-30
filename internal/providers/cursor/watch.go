package cursor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (p *Project) watch(parent context.Context, session *mcp.ServerSession) {
	if os.Getenv("ARCHBASE_WATCH") == "0" {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	go func() { defer cancel(); _ = session.Wait() }()
	go func() {
		defer cancel()
		// Keep the native notification lifetime separate from the scan
		// interval. Only one outstanding alert is needed per session.
		var dismiss func()
		defer func() {
			if dismiss != nil {
				dismiss()
			}
		}()
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		var last string
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				stamp, err := diagnostics.WatchStamp(ctx, p.root)
				if err != nil || stamp == last {
					continue
				}
				last = stamp
				result := diagnostics.Verify(ctx, p.root, p.version, diagnostics.VerifyOptions{})
				if ctx.Err() != nil {
					return
				}
				p.mu.Lock()
				previous := p.latest
				p.latest = &result
				p.mu.Unlock()
				if len(result.Findings) == 0 {
					if dismiss != nil {
						dismiss()
						dismiss = nil
					}
					continue
				}
				if previous != nil && slices.EqualFunc(previous.Findings, result.Findings, sameViolation) {
					continue
				}
				findings := result.Findings[:min(10, len(result.Findings))]
				//lint:ignore SA1019 MCP logging remains an observable protocol behavior during its deprecation window.
				_ = session.Log(ctx, &mcp.LoggingMessageParams{Level: "warning", Logger: "archbase", Data: map[string]any{"violations": len(result.Findings), "findings": findings, "details": "verify_architecture"}})
				// Outside an active chat the editor can ignore MCP log messages.
				if p.plugin && previous != nil && os.Getenv("ARCHBASE_NOTIFY") != "0" {
					first := findings[0]
					body := fmt.Sprintf("%s:%d · %s/%s (%s)\n%s", first.Evidence.Path, first.Evidence.Line, first.RuleID, first.CheckID, first.Severity, first.Message)
					title := fmt.Sprintf("Archbase · %s · %d", filepath.Base(p.root), len(result.Findings))
					if dismiss != nil {
						dismiss()
					}
					dismiss = showNotice(ctx, title, body)
				}
			}
		}
	}()
}

func showNotice(parent context.Context, title, body string) func() {
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		notify(ctx, strings.Join(strings.Fields(title), " "), body)
	}()
	return func() {
		cancel()
		<-done
	}
}

func sameViolation(a, b diagnostics.Finding) bool {
	// An unrelated edit changes the file hash even when the violation stays.
	a.Evidence.SHA256, b.Evidence.SHA256 = "", ""
	return a == b
}
