package cursor

import (
	"context"
	"os"
	"slices"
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
				if len(result.Findings) == 0 || previous != nil && slices.Equal(previous.Findings, result.Findings) {
					continue
				}
				findings := result.Findings[:min(10, len(result.Findings))]
				_ = session.Log(ctx, &mcp.LoggingMessageParams{Level: "warning", Logger: "archbase", Data: map[string]any{"violations": len(result.Findings), "findings": findings, "details": "verify_architecture"}})
			}
		}
	}()
}
