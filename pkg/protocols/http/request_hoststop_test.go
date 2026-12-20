package http

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/projectdiscovery/nuclei/v3/pkg/protocols/common/hoststop"
)

const challengeRules = `
- name: cloudflare-challenge
  matchers-condition: and
  matchers:
    - type: status
      status: [403]
    - type: word
      part: header
      words: ["cf-mitigated: challenge"]
      case-insensitive: true
`

func challengeStopCache(t *testing.T) *hoststop.Cache {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rules.yaml")
	require.NoError(t, os.WriteFile(path, []byte(challengeRules), 0o600))
	rules, err := hoststop.Load(path)
	require.NoError(t, err)
	return hoststop.New(nil, rules)
}

func TestHostStopOnBlock(t *testing.T) {
	cache := challengeStopCache(t)
	run := runThreeGets(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cf-Mitigated", "challenge")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("Just a moment..."))
	}, true, cache)

	require.Equal(t, int32(1), run.hits, "nothing is sent after the block")
	require.Empty(t, run.events, "nothing is matched on the block page")
	rule, ok := cache.Stopped(run.target)
	require.True(t, ok)
	require.Equal(t, "cloudflare-challenge", rule)
	require.Len(t, run.writer.details, 1)
	require.Equal(t, "cloudflare-challenge", run.writer.details[0].Stopped)
	require.Equal(t, http.StatusForbidden, run.writer.details[0].StatusCode)
}

func TestHostStopIgnoresOrdinaryAnswers(t *testing.T) {
	cache := challengeStopCache(t)
	run := runThreeGets(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden) // a 403 without the challenge header is the app's own answer
		_, _ = w.Write([]byte("forbidden"))
	}, true, cache)

	require.Equal(t, int32(3), run.hits)
	require.Len(t, run.events, 3)
	_, ok := cache.Stopped(run.target)
	require.False(t, ok)
	for _, detail := range run.writer.details {
		require.Empty(t, detail.Stopped)
	}
}
