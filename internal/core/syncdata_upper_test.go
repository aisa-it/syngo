package core_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aisa-it/syngo/internal/core"
)

// TestSyncLoaderHonoursUpper — окно timeline берется до зафиксированной
// границы ответа (SyncLoadOptions.Upper), а не обрезается после чтения. Раньше
// события, записанные во время сборки ответа, занимали окно и потом
// отбрасывались: более старые события после since не доходили, а limited
// оставался false.
func TestSyncLoaderHonoursUpper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	rooms, store := newRoomService(t)
	roomID := createRoom(t, rooms)

	ids := make([]string, 0, 5)

	for i := 1; i <= 5; i++ {
		content, err := json.Marshal(map[string]string{"msgtype": "m.text", "body": fmt.Sprintf("m%d", i)})
		if err != nil {
			t.Fatal(err)
		}

		id, _, err := rooms.SendMessage(ctx, alice, "DEV", roomID, "m.room.message", fmt.Sprintf("txn-%d", i), content)
		if err != nil {
			t.Fatalf("SendMessage m%d: %v", i, err)
		}

		ids = append(ids, id)
	}

	first, err := store.EventByID(ctx, roomID, ids[0])
	if err != nil {
		t.Fatal(err)
	}

	third, err := store.EventByID(ctx, roomID, ids[2])
	if err != nil {
		t.Fatal(err)
	}

	// since - до m1, граница ответа - m3 (m4 и m5 «записаны во время сборки»),
	// окно - 2 события: ожидаются m2 и m3, а не m4 и m5.
	loader := core.NewSyncDataLoader(store)

	data, err := loader.LoadWith(ctx, alice, first.StreamOrdering-1, 2, core.SyncLoadOptions{Upper: third.StreamOrdering})
	if err != nil {
		t.Fatalf("LoadWith: %v", err)
	}

	timeline := data.Timeline[roomID]
	if len(timeline) != 2 || timeline[0].EventID != ids[1] || timeline[1].EventID != ids[2] {
		got := make([]string, 0, len(timeline))
		for i := range timeline {
			got = append(got, timeline[i].EventID)
		}

		t.Fatalf("timeline = %v, ожидали [m2 m3] = %v", got, ids[1:3])
	}
}
