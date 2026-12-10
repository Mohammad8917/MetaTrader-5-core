package security_test

import (
	"sync"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/telegram/authorization"
)

func TestAccessControlCopiesAndAtomicallyReplacesAllowlist(t *testing.T) {
	ids := []int64{11, 22}
	access := authorization.NewAccessControl(ids)
	ids[0] = 99
	one, two, stranger := int64(11), int64(22), int64(33)
	if !access.Allows(&one) || !access.Allows(&two) || access.Allows(&stranger) || access.Allows(nil) {
		t.Fatal("initial allowlist result is incorrect")
	}
	copyOfUsers := access.Users()
	copyOfUsers[0] = 100
	if !access.Allows(&one) {
		t.Fatal("Users returned the internal allowlist slice")
	}
	access.SetUsers([]int64{33})
	if access.Allows(&one) || !access.Allows(&stranger) {
		t.Fatal("replacement allowlist was not applied")
	}
}

func TestAccessControlConcurrentReadsAndReplacements(t *testing.T) {
	access := authorization.NewAccessControl([]int64{1})
	id := int64(1)
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			for j := 0; j < 200; j++ {
				access.Allows(&id)
				if index%2 == 0 {
					access.SetUsers([]int64{1, 2, 3})
				}
			}
		}(i)
	}
	group.Wait()
}

func TestRefusalGateAggregatesAndRateLimitsWithoutLeakingContent(t *testing.T) {
	gate := &authorization.RefusalGate{}
	sender := int64(666)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	record, ok := gate.Record(&sender, now)
	if !ok || record.Count != 1 || record.LastSenderID != 666 || record.WithoutSender {
		t.Fatalf("first refusal record = %#v, emitted=%v", record, ok)
	}
	for i := 0; i < 5; i++ {
		if _, emitted := gate.Record(&sender, now.Add(time.Duration(i+1)*time.Second)); emitted {
			t.Fatal("refusal record emitted inside the rate-limit interval")
		}
	}
	record, ok = gate.Record(nil, now.Add(authorization.RefusalLogInterval))
	if !ok || record.Count != 6 || !record.WithoutSender || record.LastSenderID != 0 {
		t.Fatalf("aggregated refusal record = %#v, emitted=%v", record, ok)
	}
}

func TestZeroValueAccessControlHasNoAuthorizedUsers(t *testing.T) {
	var access authorization.AccessControl
	id := int64(1)
	if access.Allows(&id) || access.Users() != nil {
		t.Fatal("zero-value access control must deny all users")
	}
}
