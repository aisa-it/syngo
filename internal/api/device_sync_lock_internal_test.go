package api

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestLockDeviceSyncSerializes — /sync одного устройства не идут одновременно
// даже при трех конкурентах. Раньше разблокировка удаляла мьютекс, пока второй
// запрос ждал на нем, и третий создавал новый: два /sync читали одну пачку
// to-device.
func TestLockDeviceSyncSerializes(t *testing.T) {
	t.Parallel()

	s := &Server{}

	var (
		inside, peak atomic.Int32
		wg           sync.WaitGroup
	)

	for range 3 * 20 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			unlock := s.lockDeviceSync("@alice:test.local", "DEV")
			defer unlock()

			now := inside.Add(1)
			for {
				old := peak.Load()
				if now <= old || peak.CompareAndSwap(old, now) {
					break
				}
			}

			time.Sleep(time.Millisecond)
			inside.Add(-1)
		}()
	}

	wg.Wait()

	if got := peak.Load(); got != 1 {
		t.Fatalf("одновременно под замком устройства было %d /sync, ожидали 1", got)
	}

	if s.syncLocks.Len() != 0 {
		t.Fatalf("после всех /sync осталось %d замков", s.syncLocks.Len())
	}
}
