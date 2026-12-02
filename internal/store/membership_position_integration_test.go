//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/store"
)

// TestProfileChangeKeepsJoinPosition — смена displayname (join -> join) не
// сдвигает позицию членства: по ней /sync и sliding sync решают, что комната
// «только что вступившая», push - с какого момента считать уведомления, device
// lists - кто вошел. Раньше смена профиля перезаливала все комнаты
// пользователя как новые. Смена членства (leave) позицию по-прежнему двигает.
func TestProfileChangeKeepsJoinPosition(t *testing.T) {
	roomStore := freshRoomStore(t)
	ctx := context.Background()
	syncStore := store.NewSyncStore(openDB(t))

	service := core.NewRoomService(roomStore, "test.local").WithClock(func() time.Time {
		return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	})

	const alice, bob = "@alice:test.local", "@bob:test.local"

	roomID, err := service.CreateRoom(ctx, core.CreateRoomRequest{Creator: alice, Preset: "public_chat"})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}

	if _, err := service.Join(ctx, bob, roomID); err != nil {
		t.Fatalf("Join bob: %v", err)
	}

	position := func() core.RoomMembership {
		t.Helper()

		memberships, err := syncStore.MembershipRooms(ctx, bob)
		if err != nil {
			t.Fatalf("MembershipRooms: %v", err)
		}

		for _, m := range memberships {
			if m.RoomID == roomID {
				return m
			}
		}

		t.Fatalf("нет членства bob в %s", roomID)

		return core.RoomMembership{}
	}

	joined := position()
	if joined.Membership != "join" || joined.LeaveStream == 0 {
		t.Fatalf("после входа: %+v", joined)
	}

	content, err := json.Marshal(map[string]string{"membership": "join", "displayname": "Новое имя"})
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := service.SendState(ctx, bob, "DEV", roomID, "m.room.member", bob, "", content); err != nil {
		t.Fatalf("смена displayname: %v", err)
	}

	if renamed := position(); renamed.LeaveStream != joined.LeaveStream || renamed.Sender != joined.Sender {
		t.Fatalf("смена профиля сдвинула членство: было %+v, стало %+v", joined, renamed)
	}

	if _, err := service.Leave(ctx, bob, roomID); err != nil {
		t.Fatalf("Leave bob: %v", err)
	}

	if left := position(); left.Membership != "leave" || left.LeaveStream <= joined.LeaveStream {
		t.Fatalf("выход не сдвинул позицию: было %+v, стало %+v", joined, left)
	}
}
