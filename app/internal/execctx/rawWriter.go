package execctx

import (
	"bytes"
	"io"
)

// RawWriter wraps any writer and translates \n to \r\n.
// Needed because in raw terminal mode \n only moves down,
// not back to column 0. All command output must go through this.
type RawWriter struct {
	W io.Writer
}

func (rw *RawWriter) Write(p []byte) (int, error) {
	normalized := bytes.ReplaceAll(p, []byte("\r\n"), []byte("\n")) // Normalize existing \r\n to \n first, so we don't end up with \r\r\n.
	translated := bytes.ReplaceAll(normalized, []byte("\n"), []byte("\r\n"))
	_, err := rw.W.Write(translated)
	return len(p), err
}

func (rw *RawWriter) Unwrap() io.Writer {
	return rw.W
}
