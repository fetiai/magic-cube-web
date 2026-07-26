package jobs

import (
	crand "crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"sync/atomic"
	"time"
)

// atomic64 is a counter used to keep ids unique within a millisecond.
type atomic64 struct{ value atomic.Uint64 }

func (a *atomic64) next() uint64 { return a.value.Add(1) }

// newID returns a job identifier that sorts by creation time.
//
// A timestamp prefix makes ids naturally ordered, which is useful when
// listing jobs; the counter disambiguates submissions in the same
// millisecond, and the random tail stops ids being guessable so one client
// cannot enumerate another's jobs.
func (m *Manager) newID() string {
	var buffer [16]byte

	binary.BigEndian.PutUint64(buffer[0:8], uint64(time.Now().UnixMilli()))
	binary.BigEndian.PutUint32(buffer[8:12], uint32(m.nextID.next()))

	if _, err := crand.Read(buffer[12:16]); err != nil {
		// Falling back to the counter keeps ids unique, just predictable.
		binary.BigEndian.PutUint32(buffer[12:16], uint32(m.nextID.next()))
	}

	return hex.EncodeToString(buffer[:])
}
