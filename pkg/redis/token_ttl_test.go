package redis

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	rd "github.com/go-redis/redis"
	"github.com/stretchr/testify/require"
)

func TestSecurityTokenUpdatePreservesExpiry(t *testing.T) {
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server is required for the isolated TTL integration test")
	}
	// macOS Unix socket paths are limited; t.TempDir() can already exceed that limit.
	dir, err := os.MkdirTemp("/tmp", "tsdd-redis-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "redis.sock")
	cmd := exec.Command(binary, "--port", "0", "--unixsocket", socket, "--save", "", "--appendonly", "no")
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	client := rd.NewClient(&rd.Options{Network: "unix", Addr: socket, MaxRetries: 0})
	t.Cleanup(func() { _ = client.Close() })
	deadline := time.Now().Add(3 * time.Second)
	for client.Ping().Err() != nil {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("isolated Redis did not start: %s", output.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	conn := &Conn{client: client}
	require.NoError(t, client.Set("session", "before", 2*time.Second).Err())
	before := client.PTTL("session").Val()
	ok, err := conn.CompareAndSetPreservingTTL("session", "before", "renamed", time.Hour)
	require.NoError(t, err)
	require.True(t, ok)
	after := client.PTTL("session").Val()
	require.Greater(t, after, time.Duration(0))
	require.LessOrEqual(t, after, before)

	// A concurrent revocation or credential replacement cannot be undone by renaming.
	ok, err = conn.CompareAndSetPreservingTTL("session", "before", "stale", time.Hour)
	require.NoError(t, err)
	require.False(t, ok)
	require.Equal(t, "renamed", client.Get("session").Val())
	require.NoError(t, client.Del("session").Err())
	ok, err = conn.CompareAndSetPreservingTTL("session", "renamed", "revived", time.Hour)
	require.NoError(t, err)
	require.False(t, ok)
	require.EqualValues(t, 0, client.Exists("session").Val())

	// Bound previously immortal sessions instead of perpetuating them.
	require.NoError(t, client.Set("legacy", "before", 0).Err())
	ok, err = conn.CompareAndSetPreservingTTL("legacy", "before", "renamed", time.Second)
	require.NoError(t, err)
	require.True(t, ok)
	require.Greater(t, client.PTTL("legacy").Val(), time.Duration(0))
	require.LessOrEqual(t, client.PTTL("legacy").Val(), time.Second)
}
