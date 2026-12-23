package broker

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

const maxSize = 1 << 20

type frame struct {
	Type       string          `json:"type"`
	Version    int             `json:"version"`
	Instance   string          `json:"instance,omitempty"`
	Publish    []string        `json:"publish,omitempty"`
	Subscribe  []string        `json:"subscribe,omitempty"`
	Publisher  string          `json:"publisher,omitempty"`
	ID         string          `json:"id,omitempty"`
	Topic      string          `json:"topic,omitempty"`
	OccurredAt string          `json:"occurred_at,omitempty"`
	Subject    string          `json:"subject,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	Code       string          `json:"code,omitempty"`
}

var invalid = errors.New("invalid message")

func unique(d *json.Decoder, depth int) error {
	if depth > 128 {
		return invalid
	}
	t, e := d.Token()
	if e != nil {
		return e
	}
	switch t {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			key, e := d.Token()
			if e != nil {
				return e
			}
			k, ok := key.(string)
			if !ok || seen[k] {
				return invalid
			}
			seen[k] = true
			if e = unique(d, depth+1); e != nil {
				return e
			}
		}
	case json.Delim('['):
		for d.More() {
			if e := unique(d, depth+1); e != nil {
				return e
			}
		}
	default:
		return nil
	}
	_, e = d.Token()
	return e
}
func valid(s string) bool {
	return len(s) <= 256 && strings.TrimSpace(s) != "" && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r")
}
func topics(a []string) bool {
	if a == nil {
		return false
	}
	seen := map[string]bool{}
	for _, s := range a {
		if !valid(s) || seen[s] {
			return false
		}
		seen[s] = true
	}
	return true
}
func parse(data []byte) (f frame, object, fields bool) {
	if !utf8.Valid(data) {
		return
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if unique(d, 0) != nil {
		return
	}
	if _, e := d.Token(); e != io.EOF {
		return
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(data, &obj) != nil || obj == nil {
		return
	}
	object = true
	if json.Unmarshal(data, &f) != nil {
		return
	}
	has := func(names ...string) bool {
		if len(obj) != len(names)+2 || obj["type"] == nil || obj["version"] == nil {
			return false
		}
		for _, k := range names {
			if obj[k] == nil || string(obj[k]) == "null" {
				return false
			}
		}
		return true
	}
	switch f.Type {
	case "register":
		fields = has("instance", "publish", "subscribe") && valid(f.Instance) && topics(f.Publish) && topics(f.Subscribe)
	case "unregister":
		fields = has("instance") && valid(f.Instance)
	case "publish":
		_, e := time.Parse(time.RFC3339Nano, f.OccurredAt)
		delivery := f
		delivery.Type = "delivery"
		encoded, err := json.Marshal(delivery)
		fields = has("publisher", "id", "topic", "occurred_at", "subject", "payload") && e == nil && err == nil && len(encoded) <= maxSize && valid(f.Publisher) && valid(f.ID) && valid(f.Topic) && valid(f.Subject) && len(f.Payload) > 0 && f.Payload[0] == '{'
	case "ack":
		fields = has("publisher", "id") && valid(f.Publisher) && valid(f.ID)
	}
	return
}
