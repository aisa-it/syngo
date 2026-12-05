package media_test

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/media"
)

// deletingRepo - memRepo с удалением (как store.MediaStore).
type deletingRepo struct {
	*memRepo
}

func (r deletingRepo) DeleteMedia(_ context.Context, serverName, mediaID string) (string, error) {
	for uri := range r.byURI {
		if r.byURI[uri].ServerName == serverName && r.byURI[uri].MediaID == mediaID {
			key := r.byURI[uri].StorageKey
			delete(r.byURI, uri)

			return key, nil
		}
	}

	return "", media.ErrNotFound
}

func (r deletingRepo) RemoteMediaIdleSince(_ context.Context, before time.Time, limit int) ([]media.Meta, error) {
	var out []media.Meta

	for uri := range r.byURI {
		meta := r.byURI[uri]

		seen := meta.CreatedAt
		if meta.LastAccessedAt != nil {
			seen = *meta.LastAccessedAt
		}

		if meta.IsRemote && seen.Before(before) && len(out) < limit {
			out = append(out, meta)
		}
	}

	return out, nil
}

// TestDeleteMedia — удаление медиа убирает метаданные и файл; повтор - ErrNotFound;
// хранилище без удаления - ErrDeleteUnsupported.
func TestDeleteMedia(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	objects, err := media.NewLocalStore(filepath.Join(t.TempDir(), "media"))
	if err != nil {
		t.Fatal(err)
	}

	repo := deletingRepo{newMemRepo()}
	svc := media.NewService(repo, objects, "test.local", 1<<20)

	uri, err := svc.Upload(ctx, "@alice:test.local", "text/plain", "a.txt", bytes.NewReader([]byte("данные")))
	if err != nil {
		t.Fatalf("upload: %v", err)
	}

	mediaID := uri[len("mxc://test.local/"):]

	meta, err := repo.ByID(ctx, "test.local", mediaID)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.Delete(ctx, "test.local", mediaID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := objects.Get(ctx, meta.StorageKey); !errors.Is(err, media.ErrNotFound) {
		t.Fatalf("файл после удаления: %v", err)
	}

	if err := svc.Delete(ctx, "test.local", mediaID); !errors.Is(err, media.ErrNotFound) {
		t.Fatalf("повторное удаление: %v", err)
	}

	plain, _ := newService(t, 1<<20)
	if err := plain.Delete(ctx, "test.local", mediaID); !errors.Is(err, media.ErrDeleteUnsupported) {
		t.Fatalf("без удаления в хранилище: %v", err)
	}

	if _, err := plain.PurgeRemoteCache(ctx, time.Now()); !errors.Is(err, media.ErrDeleteUnsupported) {
		t.Fatalf("очистка без удаления в хранилище: %v", err)
	}
}

// TestPurgeRemoteCache — удаляется только кеш чужих медиа без обращений с
// before; свои медиа и свежий кеш остаются.
func TestPurgeRemoteCache(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	objects, err := media.NewLocalStore(filepath.Join(t.TempDir(), "media"))
	if err != nil {
		t.Fatal(err)
	}

	repo := deletingRepo{newMemRepo()}
	svc := media.NewService(repo, objects, "test.local", 1<<20)

	now := time.Now()
	old := now.Add(-48 * time.Hour)

	for _, meta := range []media.Meta{
		{ContentURI: "mxc://remote.example/old", MediaID: "old", ServerName: "remote.example", IsRemote: true, CreatedAt: old},
		{ContentURI: "mxc://remote.example/fresh", MediaID: "fresh", ServerName: "remote.example", IsRemote: true, CreatedAt: old, LastAccessedAt: &now},
		{ContentURI: "mxc://test.local/own", MediaID: "own", ServerName: "test.local", CreatedAt: old},
	} {
		if err := repo.Insert(ctx, meta); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := svc.PurgeRemoteCache(ctx, now.Add(-time.Hour))
	if err != nil || deleted != 1 {
		t.Fatalf("очистка: %d %v", deleted, err)
	}

	for id, want := range map[string]bool{"old": false, "fresh": true} {
		if _, err := repo.ByID(ctx, "remote.example", id); (err == nil) != want {
			t.Fatalf("%s после очистки: %v", id, err)
		}
	}

	if _, err := repo.ByID(ctx, "test.local", "own"); err != nil {
		t.Fatalf("свое медиа удалено: %v", err)
	}
}
