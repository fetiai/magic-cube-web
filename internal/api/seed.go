package api

import (
	"bytes"
	crand "crypto/rand"
	"encoding/binary"
)

// randomSeed returns a seed for runs that did not specify one. The value is
// always recorded in the result, so a run started without a seed can still
// be reproduced afterwards by supplying the seed it reports.
func randomSeed() int64 {
	var buffer [8]byte
	if _, err := crand.Read(buffer[:]); err != nil {
		// crypto/rand only fails if the system source is unavailable, which
		// on a running server means something is badly wrong. A fixed
		// fallback keeps the API serving rather than failing the request;
		// seeds need to be unpredictable-ish, not cryptographically strong.
		return 1
	}
	return int64(binary.LittleEndian.Uint64(buffer[:]))
}

// newBytesReader avoids importing bytes at each call site in validate.go.
func newBytesReader(data []byte) *bytes.Reader {
	return bytes.NewReader(data)
}
