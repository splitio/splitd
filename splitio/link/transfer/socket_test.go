package transfer

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/splitio/go-toolkit/v5/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptorPreservesRestrictiveSocketPermissions(t *testing.T) {
	previousUmask := syscall.Umask(0077)
	t.Cleanup(func() { syscall.Umask(previousUmask) })

	dir, err := os.MkdirTemp("/tmp", "splitd-socket-test-")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, os.RemoveAll(dir)) })
	startTestAcceptor(t, filepath.Join(dir, "splitd.sock"))

	info, err := os.Stat(filepath.Join(dir, "splitd.sock"))
	require.NoError(t, err)
	assert.Zero(t, info.Mode().Perm()&0077)
}

func TestAcceptorAllowsSharedContainerSocketAccess(t *testing.T) {
	previousUmask := syscall.Umask(0077)
	t.Cleanup(func() { syscall.Umask(previousUmask) })

	dir, err := os.MkdirTemp("/tmp", "splitd-socket-test-")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, os.RemoveAll(dir)) })
	socket := filepath.Join(dir, "splitd.sock")
	startTestAcceptor(t, socket, true)

	info, err := os.Stat(socket)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0666), info.Mode().Perm())

	logFile := filepath.Join(dir, "splitd.log")
	require.NoError(t, os.WriteFile(logFile, nil, 0666))
	info, err = os.Stat(logFile)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestAcceptorSupportsAbstractSockets(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("abstract unix sockets are Linux-only")
	}
	startTestAcceptor(t, fmt.Sprintf("@splitd-test-%d", os.Getpid()))
}

func startTestAcceptor(t *testing.T, address string, shared ...bool) {
	t.Helper()
	opts := DefaultOpts()
	opts.Address = address
	opts.ConnType = ConnTypeUnixStream
	acceptorConfig := DefaultAcceptorConfig()
	if len(shared) > 0 {
		acceptorConfig.SharedSocketPermissions = shared[0]
	}
	acceptor, err := NewAcceptor(logging.NewLogger(nil), &opts, &acceptorConfig)
	require.NoError(t, err)

	errs, err := acceptor.Start(func(RawConn) {})
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, acceptor.Shutdown())
		assert.NoError(t, <-errs)
	})
}
