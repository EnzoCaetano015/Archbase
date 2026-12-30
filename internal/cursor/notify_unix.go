//go:build !windows

package cursor

import (
	"context"
	"html"
	"os/exec"
	"runtime"
	"time"
)

func notify(parent context.Context, title, body string) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "linux":
		// libnotify treats the body as markup. Keep project text literal.
		_ = exec.CommandContext(ctx, "/usr/bin/notify-send", "--app-name=Archbase", "--", title, html.EscapeString(body)).Run()
	case "darwin":
		const script = "on run argv\ndisplay notification (item 2 of argv) with title (item 1 of argv)\nend run"
		_ = exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, title, body).Run()
	}
}
