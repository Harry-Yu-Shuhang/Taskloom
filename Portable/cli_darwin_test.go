package main

import (
	"encoding/json"
	"testing"
)

func TestSwiftOwnershipJSON(t *testing.T) {
	// Preserve inode precision across Swift -> Go -> Swift, including values
	// beyond JavaScript's safe integer range. Swift omits nil previous.
	const swift = `{"links":{"review":{"target":"/skills/review","inode":9007199254740993,"birthSeconds":1700000000,"birthFraction":123456789}}}`
	var h linkHistory
	if err := json.Unmarshal([]byte(swift), &h); err != nil {
		t.Fatal(err)
	}
	if h.Previous != nil || h.Links["review"].Identity != "9007199254740993:1700000000:123456789" {
		t.Fatal(h)
	}
	h.Previous = map[string]string{}
	data, err := json.Marshal(h)
	if err != nil || string(data) != swift[:len(swift)-1]+`,"previous":{}}` {
		t.Fatal(string(data), err)
	}
	if json.Unmarshal([]byte(`{"links":{"review":{"target":"/skills/review","inode":1}}}`), &h) == nil {
		t.Fatal("accepted an incomplete link identity")
	}
}
