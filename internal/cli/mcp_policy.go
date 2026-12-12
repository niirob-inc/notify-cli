package cli

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// The MCP server's safety policy, kept apart from the protocol so each rule
// is a plain function with plain tests.
//
//   - A test key may do everything the key's scopes allow: nothing it sends is
//     real.
//   - A live key is read-only unless the person started the server with
//     --live. Then every send must carry the confirmation a quote of that
//     exact request returned, and a quote confirms only a request whose every
//     channel it priced: an agent cannot spend money without having shown the
//     price, nor reuse a price for another message.
//   - The confirmation binds the clientRef, so one confirmation can only ever
//     become one message: retries repeat the clientRef and the API answers
//     with the original. A spent confirmation is never handed back, so
//     sends never exceed --max-live-sends, whatever failed in between.
//   - A live cancel reaches only messages this session sent.
//   - A key whose mode cannot be read is treated as live.

// confirmationTTL is how long a quote's confirmation stays valid.
const confirmationTTL = 10 * time.Minute

// mcpMode is what the server lets an agent do.
type mcpMode struct {
	Live     bool // the key sends real messages
	ReadOnly bool // no sends or cancels at all
	// ConfirmSends: a send needs a matching quote confirmation.
	ConfirmSends bool
	MaxSends     int // live sends per session; meaningful when Live
}

// decideMode reads the key's mode and the flags into what the server allows.
// keyEnv is "test", "live" or "" (unknown: treated as live).
func decideMode(keyEnv string, liveFlag, readOnlyFlag bool, maxLiveSends int) (mcpMode, error) {
	if maxLiveSends < 0 {
		return mcpMode{}, usageError{"--max-live-sends cannot be negative"}
	}
	live := keyEnv != "test"
	if !live && liveFlag {
		return mcpMode{}, usageError{"--live needs a live key; this one is a test key"}
	}
	return mcpMode{
		Live:         live,
		ReadOnly:     readOnlyFlag || (live && !liveFlag),
		ConfirmSends: live,
		MaxSends:     maxLiveSends,
	}, nil
}

// sendIntent is everything a confirmation binds: the clientRef, who, what,
// how, on which channels and from which sender (defaults resolved).
type sendIntent struct {
	ClientRef    string   `json:"cr"`
	RecipientRef string   `json:"r"`
	Phone        string   `json:"p,omitempty"`
	Email        string   `json:"e,omitempty"`
	Channels     []string `json:"c"`
	Text         string   `json:"t"`
	Subject      string   `json:"s,omitempty"`
	Category     string   `json:"k"`
	SenderID     string   `json:"i,omitempty"`
	EmailFrom    string   `json:"f,omitempty"`
}

func (s sendIntent) digest() []byte {
	b, _ := json.Marshal(s) // a struct of strings always marshals
	sum := sha256.Sum256(b)
	return sum[:]
}

// confirmer issues and checks quote confirmations with a key that lives and
// dies with one server process: a confirmation is worthless anywhere else.
// It counts live sends and remembers the messages this session sent.
type confirmer struct {
	key []byte
	now func() time.Time

	mu    sync.Mutex
	spent map[string]bool
	sends int
	sent  map[string]bool // message ids this session sent
}

func newConfirmer(key []byte, now func() time.Time) *confirmer {
	return &confirmer{key: key, now: now, spent: map[string]bool{}, sent: map[string]bool{}}
}

// issue returns a confirmation for intent, valid for confirmationTTL.
func (c *confirmer) issue(in sendIntent) (token string, expires time.Time) {
	expires = c.now().Add(confirmationTTL).Truncate(time.Second)
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(expires.Unix()))
	return base64.RawURLEncoding.EncodeToString(append(ts[:], c.mac(ts[:], in)...)), expires
}

func (c *confirmer) mac(ts []byte, in sendIntent) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write(ts)
	m.Write(in.digest())
	return m.Sum(nil)[:16]
}

var (
	errNoConfirmation      = errors.New("a live send needs the confirmation returned by quote_message for this exact request (clientRef included): quote it, show the person the recipient and the cost, then send with that confirmation")
	errBadConfirmation     = errors.New("the confirmation does not match this request: clientRef, recipient, address, channels, text, subject, category and sender must be exactly as quoted. Quote the request again")
	errExpiredConfirmation = errors.New("the confirmation expired before it was used, so nothing was sent with it: quote the request again")
)

// spend checks token against intent. A confirmation already spent in this
// session is a retry and always passes, even after it expires: it binds the
// clientRef, so the API answers a retry with the original message. A first
// spend must be in time and within budget; it is never handed back.
func (c *confirmer) spend(token string, in sendIntent, budget int) error {
	if token == "" {
		return errNoConfirmation
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 8+16 || !hmac.Equal(raw[8:], c.mac(raw[:8], in)) {
		return errBadConfirmation
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.spent[token]:
		return nil
	case c.now().Unix() > int64(binary.BigEndian.Uint64(raw[:8])):
		return errExpiredConfirmation
	case c.sends >= budget:
		return fmt.Errorf("this session has used its %d live sends (--max-live-sends), refused ones included: ask the person to restart the server to allow more", budget)
	}
	c.spent[token] = true
	c.sends++
	return nil
}

// sentMessage records a message this session sent (or was answered with).
func (c *confirmer) sentMessage(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent[id] = true
}

// sentHere reports whether this session sent the message.
func (c *confirmer) sentHere(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sent[id]
}
