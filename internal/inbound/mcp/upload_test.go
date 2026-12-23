package mcp

import (
	"testing"
	"time"
)

func TestTicketsExpire(t *testing.T) {
	now := time.Now()
	u := NewUploads("https://x/", nil)
	u.now = func() time.Time { return now }
	link, err := u.create(nil)
	if err != nil {
		t.Fatal(err)
	}
	token := link.URL[len("https://x/upload/"):]
	if _, err := u.take(token); err != nil {
		t.Fatalf("fresh link: %v", err)
	}
	now = now.Add(uploadTTL + time.Second)
	if _, err := u.take(token); err != errBadLink {
		t.Errorf("expired link: %v", err)
	}
}
