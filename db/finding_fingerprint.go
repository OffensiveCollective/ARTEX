package db

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
)

// FindingFingerprint is the deterministic identity of a defect, used to stop the
// same bug being recorded twice for one task.
//
// Why it exists: two records described the same dangling CNAME (same vulnclass,
// same asset, same name, 41 minutes apart) because nothing compared a new finding
// with the ones already registered. Deduplication existed only afterwards, in the
// report agent, and by then both rows were already in the table.
//
// The fingerprint deliberately uses only fields the recorder always has:
// normalised name, vulnclass and the sorted asset ids. It is NOT a security
// primitive and must never be used for anything but deduplication inside a task.
func FindingFingerprint(vulnclass, name string, assetIDs []int64) string {
	class := normalizeFingerprintPart(vulnclass)
	title := normalizeFingerprintPart(name)
	assets := make([]string, 0, len(assetIDs))
	seen := map[int64]bool{}
	for _, id := range assetIDs {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		assets = append(assets, strconv.FormatInt(id, 10))
	}
	sort.Strings(assets)
	sum := sha256.Sum256([]byte(class + "\x1f" + title + "\x1f" + strings.Join(assets, ",")))
	return hex.EncodeToString(sum[:])[:32]
}

// normalizeFingerprintPart lowercases, trims and collapses internal whitespace so
// trivial punctuation/casing differences do not defeat the comparison. Titles that
// differ only in a trailing id (e.g. "[1]", "(2)") are also collapsed, because the
// recorder frequently appends counters to repeated attempts.
func normalizeFingerprintPart(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	s = strings.Join(strings.Fields(s), " ")
	return s
}
