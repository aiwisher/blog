package chat

import "testing"

func TestLoginAttemptGuard(t *testing.T) {
	ip := "10.0.0.1"
	account := "tester"

	for i := 0; i < 8; i++ {
		if !LoginAttemptAllowed(ip, account) {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
		MarkLoginFailure(ip, account)
	}
	if LoginAttemptAllowed(ip, account) {
		t.Fatal("after 8 failures login should be blocked")
	}
	if !LoginAttemptAllowed("10.0.0.2", account) {
		t.Fatal("other IP should not be blocked")
	}
	ClearLoginFailures(ip, account)
	if !LoginAttemptAllowed(ip, account) {
		t.Fatal("after clear login should be allowed")
	}
}
