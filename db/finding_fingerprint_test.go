package db

import "testing"

// TestFindingFingerprintStable pins the deduplication identity: identical defects
// must produce identical fingerprints across processes, asset order and case.
func TestFindingFingerprintStable(t *testing.T) {
	a := FindingFingerprint("subdomain_takeover", "Subdomain Takeover - mail.lowi.es", []int64{16692, 7})
	b := FindingFingerprint("Subdomain_Takeover", "  subdomain takeover - MAIL.lowi.es ", []int64{7, 16692})
	if a != b {
		t.Fatalf("fingerprint must ignore case, whitespace and asset order: %q != %q", a, b)
	}
	if len(a) != 32 {
		t.Fatalf("expected a 32 char fingerprint, got %d", len(a))
	}
}

// TestFindingFingerprintDiffers covers the cases that must remain distinct.
func TestFindingFingerprintDiffers(t *testing.T) {
	base := FindingFingerprint("xss", "Reflected XSS in search", []int64{10})
	if base == FindingFingerprint("xss", "Reflected XSS in search", []int64{11}) {
		t.Fatal("different assets must not collide")
	}
	if base == FindingFingerprint("sqli", "Reflected XSS in search", []int64{10}) {
		t.Fatal("different vulnclass must not collide")
	}
	if base == FindingFingerprint("xss", "Stored XSS in search", []int64{10}) {
		t.Fatal("different names must not collide")
	}
}

// TestFindingFingerprintIgnoresDuplicateAssets keeps the fingerprint stable when a
// caller repeats an asset id or passes an invalid one.
func TestFindingFingerprintIgnoresDuplicateAssets(t *testing.T) {
	a := FindingFingerprint("xss", "n", []int64{5, 5, 0, -1})
	b := FindingFingerprint("xss", "n", []int64{5})
	if a != b {
		t.Fatalf("duplicate/invalid asset ids must not change the fingerprint: %q != %q", a, b)
	}
}
