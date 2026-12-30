package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCharacterizationFlagAndArgumentErrors(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{
			name:       "unknown root flag",
			args:       []string{"--bogus"},
			wantCode:   1,
			wantStderr: "unknown flag: --bogus\n",
		},
		{
			name:       "missing add arguments",
			args:       []string{"add"},
			wantCode:   1,
			wantStderr: "accepts 2 arg(s), received 0\n",
		},
		{
			name:       "doctor flag error uses diagnostic exit code",
			args:       []string{"doctor", "--bogus"},
			wantCode:   2,
			wantStderr: "unknown flag: --bogus\n",
		},
		{
			name:       "verify empty file uses diagnostic exit code",
			args:       []string{"verify", "--file", ""},
			wantCode:   2,
			wantStderr: "--file requires a path\n",
		},
		{
			name:       "verify history conflict uses diagnostic exit code",
			args:       []string{"verify", "--history", "--list"},
			wantCode:   2,
			wantStderr: "--history reads previous scans and cannot be combined with scan options\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute(tc.args, &stdout, &stderr, "dev")
			if code != tc.wantCode {
				t.Fatalf("code = %d, want %d (stdout=%q stderr=%q)", code, tc.wantCode, stdout.String(), stderr.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if stderr.String() != tc.wantStderr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tc.wantStderr)
			}
		})
	}
}

func TestCharacterizationMigrateUnreachableTarget(t *testing.T) {
	root := doctorTempDir(t)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--plain", "--project-root", root, "migrate", "plan", "--target", "missing-target"}, &stdout, &stderr, "dev")
	if code != 2 {
		t.Fatalf("code = %d, want 2 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{
		"Archbase migration · error · target missing-target\n",
		"[error] . · Could not safely open the target architecture (required-path-missing)\n",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout %q missing %q", stdout.String(), want)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
