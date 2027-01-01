package content

import (
	"bytes"
	"crypto/sha256"
	"sort"

	"github.com/divijg19/Praxis/internal/challenge"
)

// All is the immutable catalog in practice order.
func All() []challenge.Challenge { return exercises }

func ParFor(id string) int { return byID[id].Par }

// allIDs and byID are derived once from the compiled-in catalog so lookups do
// not rebuild the challenge literals on every call.
var (
	allIDs = func() []string {
		all := All()
		ids := make([]string, 0, len(all))
		for _, c := range all {
			ids = append(ids, c.ID)
		}
		return ids
	}()
	byID = func() map[string]challenge.Challenge {
		m := make(map[string]challenge.Challenge, len(allIDs))
		for _, c := range All() {
			m[c.ID] = c
		}
		return m
	}()
)

func IDs() []string {
	return append([]string(nil), allIDs...)
}

// RoundIDs returns a deterministic, seeded ordering of existing challenge IDs.
// A round is a view over the catalog: it reads no progress, writes no state,
// and depends on neither time nor a mutable random source. Ordering by a digest
// of (seed, id) makes the result stable across Go versions and platforms.
func RoundIDs(seed string, count int) []string {
	ids := IDs()
	if count < 1 {
		return []string{}
	}
	if count > len(ids) {
		count = len(ids)
	}
	digests := make(map[string][sha256.Size]byte, len(ids))
	for _, id := range ids {
		digests[id] = sha256.Sum256([]byte(seed + "\x00" + id))
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := digests[ids[i]], digests[ids[j]]
		if c := bytes.Compare(a[:], b[:]); c != 0 {
			return c < 0
		}
		return ids[i] < ids[j]
	})
	return ids[:count]
}

func Exists(id string) bool {
	_, ok := byID[id]
	return ok
}

// LayerFor returns the layer of a registered challenge, or "" if unknown.
func LayerFor(id string) string {
	c, ok := byID[id]
	if !ok {
		return ""
	}
	return c.Layer
}
