package api

import (
	"context"
	"testing"
	"time"
)

// TestSyncWaiterKeepsEarlyNotify — уведомление между подпиской и ожиданием не
// теряется: Wait возвращается сразу, а не по таймауту. Раньше long-poll
// регистрировал ожидание после проверки позиции, и событие в этом окне ждало
// весь таймаут.
func TestSyncWaiterKeepsEarlyNotify(t *testing.T) {
	t.Parallel()

	n := newSyncNotifier()

	waiter := n.Subscribe("@alice:test.local")
	n.NotifyUser("@alice:test.local")

	started := time.Now()
	if !waiter.Wait(context.Background(), 30*time.Second) {
		t.Fatal("уведомление до Wait потеряно")
	}

	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("Wait после раннего уведомления ждал %s", elapsed)
	}

	if n.Waiters() != 0 {
		t.Fatalf("после Wait осталось %d подписок", n.Waiters())
	}

	// Чужое уведомление не будит, Cancel снимает подписку и безопасен повторно.
	other := n.Subscribe("@alice:test.local")
	n.NotifyUser("@bob:test.local")

	if other.Wait(context.Background(), 20*time.Millisecond) {
		t.Fatal("уведомление другого пользователя разбудило подписку")
	}

	cancelled := n.Subscribe("")
	cancelled.Cancel()
	cancelled.Cancel()

	if n.Waiters() != 0 {
		t.Fatalf("после Cancel осталось %d подписок", n.Waiters())
	}
}
