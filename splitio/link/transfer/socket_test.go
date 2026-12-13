package transfer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/splitio/go-toolkit/v5/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptorAllowsSharedSocketAccess(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "splitd-socket-test-")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, os.RemoveAll(dir)) })

	opts := DefaultOpts()
	opts.Address = filepath.Join(dir, "splitd.sock")
	opts.ConnType = ConnTypeUnixStream
	acceptorConfig := DefaultAcceptorConfig()
	acceptor, err := NewAcceptor(logging.NewLogger(nil), &opts, &acceptorConfig)
	require.NoError(t, err)

	errs, err := acceptor.Start(func(RawConn) {})
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, acceptor.Shutdown())
		assert.NoError(t, <-errs)
	})

	info, err := os.Stat(opts.Address)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0666), info.Mode().Perm())
}
