package realtime

import "testing"

func TestHubPublishesOnlyToMatchingUsers(t *testing.T) {
	hub := New()
	first := &Client{UserID: "user-1", Events: make(chan []byte, 1)}
	second := &Client{UserID: "user-2", Events: make(chan []byte, 1)}
	hub.Add(first)
	hub.Add(second)
	t.Cleanup(func() {
		hub.Remove(first)
		hub.Remove(second)
	})

	hub.Publish("user-1", []byte("event"))

	select {
	case event := <-first.Events:
		if string(event) != "event" {
			t.Fatalf("event = %q, want %q", event, "event")
		}
	default:
		t.Fatal("event was not delivered to its user")
	}

	select {
	case event := <-second.Events:
		t.Fatalf("event %q was delivered to another user", event)
	default:
	}
}

func TestHubDisconnectsClientWhenEventQueueIsFull(t *testing.T) {
	hub := New()
	client := &Client{UserID: "user-1", Events: make(chan []byte, 32)}
	hub.Add(client)

	for index := 0; index < cap(client.Events); index++ {
		hub.Publish(client.UserID, []byte("event"))
	}
	hub.Publish(client.UserID, []byte("overflow"))
	hub.Remove(client)

	for index := 0; index < cap(client.Events); index++ {
		if _, open := <-client.Events; !open {
			t.Fatalf("event channel closed after %d queued events, want %d", index, cap(client.Events))
		}
	}
	if _, open := <-client.Events; open {
		t.Fatal("event channel remains open after overflow")
	}

	hub.Publish(client.UserID, []byte("after disconnect"))
}
