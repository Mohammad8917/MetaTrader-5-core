// Package authorization restricts Telegram updates to configured user IDs.
package authorization

import (
	"sync"
	"sync/atomic"
	"time"
)

const RefusalLogInterval = time.Minute

// AccessControl stores an atomically replaceable allowlist of Telegram user IDs.
type AccessControl struct {
	users atomic.Pointer[[]int64]
}

// NewAccessControl creates an allowlist from a defensive copy of user IDs.
func NewAccessControl(userIDs []int64) *AccessControl {
	access := &AccessControl{}
	access.SetUsers(userIDs)
	return access
}

// SetUsers atomically replaces the allowlist without retaining the caller's slice.
func (a *AccessControl) SetUsers(userIDs []int64) {
	copyOfUsers := append([]int64(nil), userIDs...)
	a.users.Store(&copyOfUsers)
}

// Allows reports whether a non-nil sender ID is in the current allowlist.
func (a *AccessControl) Allows(senderID *int64) bool {
	if senderID == nil {
		return false
	}
	users := a.users.Load()
	if users == nil {
		return false
	}
	for _, allowed := range *users {
		if allowed == *senderID {
			return true
		}
	}
	return false
}

// Users returns a defensive copy of the current allowlist.
func (a *AccessControl) Users() []int64 {
	users := a.users.Load()
	if users == nil {
		return nil
	}
	return append([]int64(nil), (*users)...)
}

// RefusalRecord is the privacy-minimized summary emitted for rejected updates.
type RefusalRecord struct {
	Count         int
	LastSenderID  int64
	WithoutSender bool
}

// RefusalGate rate-limits refusal records while aggregating suppressed updates.
type RefusalGate struct {
	mu     sync.Mutex
	last   time.Time
	missed int
}

// Record adds one refused update and returns a summary at most once per
// RefusalLogInterval. A nil sender is recorded without a sender ID.
func (g *RefusalGate) Record(senderID *int64, now time.Time) (RefusalRecord, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.missed++
	if !g.last.IsZero() && now.Sub(g.last) < RefusalLogInterval {
		return RefusalRecord{}, false
	}
	record := RefusalRecord{Count: g.missed, WithoutSender: senderID == nil}
	if senderID != nil {
		record.LastSenderID = *senderID
	}
	g.last, g.missed = now, 0
	return record, true
}
