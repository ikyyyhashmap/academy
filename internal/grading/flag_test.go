package grading

import "testing"

func TestDynamicFlagGenerationAndVerification(t *testing.T) {
	secret := "test-hmac-secret-from-env"
	flag := GenerateDynamicFlag(secret, "FLAG{", "stu-1", "linux-privesc-suid", "inst-99")

	if !VerifyDynamicFlag(secret, "FLAG{", "stu-1", "linux-privesc-suid", "inst-99", flag) {
		t.Fatalf("expected flag %q to verify for stu-1", flag)
	}

	// Another user's flag must fail
	if VerifyDynamicFlag(secret, "FLAG{", "stu-2", "linux-privesc-suid", "inst-99", flag) {
		t.Fatal("expected flag to be rejected for different user")
	}

	// Tampered signature must fail
	if VerifyDynamicFlag(secret, "FLAG{", "stu-1", "linux-privesc-suid", "inst-99", flag+"x") {
		t.Fatal("expected tampered flag to fail")
	}
}
