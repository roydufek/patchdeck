package sshx

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestTimeoutPreservedWithCommandOutput(t *testing.T) {
	for _, streaming := range []bool{false, true} {
		name := "buffered"
		if streaming {
			name = "streaming"
		}
		t.Run(name, func(t *testing.T) {
			key := newSigner(t)
			f := newFakeSSH(t, key)
			f.handler = func(cmd, stdin string) (string, uint32) {
				return "Unpacking a package...\n", delayedExit
			}
			host, seal := appKeyHost(t, f, "")
			c := testClient(key)
			c.execTimeout = 100 * time.Millisecond
			var out string
			var err error
			if streaming {
				out, err = c.RunStreaming(context.Background(), host, seal, "test", nil)
			} else {
				out, err = c.runWithStdin(context.Background(), host, seal, "test", nil)
			}
			if !strings.Contains(out, "Unpacking a package") {
				t.Fatalf("missing output: %q", out)
			}
			if err == nil || !strings.Contains(err.Error(), "timed out") {
				t.Fatalf("timeout hidden by output: %v", err)
			}
			if !retryableApplyErr(err) {
				t.Fatalf("apply would not reconnect: %v", err)
			}
		})
	}
}
