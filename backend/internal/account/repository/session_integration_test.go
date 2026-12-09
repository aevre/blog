package repository

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"blog-server/internal/platform/config"
	"blog-server/internal/platform/database"
	logger "blog-server/internal/platform/logging"
	"blog-server/migration"

	"github.com/google/uuid"
)

func TestSessionsIntegration(t *testing.T) {
	ds, ctx, userID := setupSessionIntegration(t)
	repo := NewSessionRepo(ds)

	t.Run("concurrent rotation and reuse revocation", func(t *testing.T) {
		testConcurrentRotation(t, ctx, repo, ds, userID)
	})

	t.Run("session isolation and logout", func(t *testing.T) {
		testSessionIsolationAndLogout(t, ctx, repo, userID)
	})

	t.Run("expired token cleanup", func(t *testing.T) {
		testExpiredTokenCleanup(t, ctx, repo, ds, userID)
	})
}

func setupSessionIntegration(t *testing.T) (*database.DataStore, context.Context, uint) {
	t.Helper()

	name := os.Getenv("TEST_POSTGRES_DB")
	if name == "" {
		t.Skip("set TEST_POSTGRES_DB to a disposable database")
	}

	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host: "/run/postgresql",
			Port: 5432,
			User: os.Getenv("USER"),
			Name: name,
		},
	}

	ds, err := database.NewDataStore(cfg, logger.NewLogger(cfg))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := ds.Close(); err != nil {
			t.Errorf("close datastore: %v", err)
		}
	})

	ctx := context.Background()

	if err := migration.Up(ctx, ds.DB()); err != nil {
		t.Fatal(err)
	}

	user, err := ds.Client(ctx).User.Create().
		SetUsername("session-test").
		SetEmail(uuid.NewString() + "@test.local").
		SetPassword("hash").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return ds, ctx, user.ID
}

func testConcurrentRotation(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	ds *database.DataStore,
	userID uint,
) {
	t.Helper()

	sessionID := uuid.New()
	expires := time.Now().Add(time.Hour)

	requireSessionCreate(t, ctx, repo, sessionID, userID, "old", expires)

	var wg sync.WaitGroup
	var winners atomic.Int64

	for range 16 {
		wg.Go(func() {
			_, _, ok, err := repo.Rotate(ctx, "old", uuid.NewString(), expires)
			if err != nil {
				t.Error(err)
				return
			}

			if ok {
				winners.Add(1)
			}
		})
	}

	wg.Wait()

	if got := winners.Load(); got != 1 {
		t.Fatalf("successful rotations = %d, want 1", got)
	}

	var revoked bool
	err := ds.DB().QueryRowContext(
		ctx,
		"SELECT revoked_at IS NOT NULL FROM account_sessions WHERE id=$1",
		sessionID,
	).Scan(&revoked)
	if err != nil {
		t.Fatal(err)
	}

	if !revoked {
		t.Fatal("reuse did not revoke session")
	}
}

func testSessionIsolationAndLogout(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	userID uint,
) {
	t.Helper()

	expires := time.Now().Add(time.Hour)

	requireSessionCreate(t, ctx, repo, uuid.New(), userID, "other", expires)

	_, _, ok, err := repo.Rotate(ctx, "other", "next", expires)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("other session was affected")
	}

	if err := repo.Revoke(ctx, "next"); err != nil {
		t.Fatal(err)
	}

	_, _, ok, err = repo.Rotate(ctx, "next", "last", expires)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("revoked session was rotated")
	}
}

func testExpiredTokenCleanup(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	ds *database.DataStore,
	userID uint,
) {
	t.Helper()

	expires := time.Now().Add(time.Hour)
	liveID := uuid.New()

	requireSessionCreate(t, ctx, repo, liveID, userID, "live-token", expires)

	_, err := ds.DB().ExecContext(ctx, `
		INSERT INTO account_refresh_tokens(hash, session_id, expires_at, used_at)
		SELECT 'expired-' || n, $1, now() - interval '1 hour',
		       now() - interval '2 hours'
		FROM generate_series(1, 501) n
	`, liveID)
	if err != nil {
		t.Fatal(err)
	}

	expiredID := uuid.New()
	requireSessionCreate(t, ctx, repo, expiredID, userID, "expired-session", time.Now().Add(-time.Hour))

	requireRotationRejected(t, ctx, repo, "expired-1", "must-not-exist", expires)

	if err := repo.CleanupExpired(ctx); err != nil {
		t.Fatal(err)
	}
	requireExpiredTokenCount(t, ds, 2)

	if err := repo.CleanupExpired(ctx); err != nil {
		t.Fatal(err)
	}

	requireSessionAbsent(t, ds, expiredID)
	requireSessionTokenCount(t, ds, liveID, 1)

	requireRotationAccepted(t, ctx, repo, "live-token", "live-next", expires)
	requireRotationRejected(t, ctx, repo, "live-token", "reuse", expires)
}

func requireRotationAccepted(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	oldToken, newToken string,
	expires time.Time,
) {
	t.Helper()

	_, _, ok, err := repo.Rotate(ctx, oldToken, newToken, expires)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("rotation rejected: token=%q", oldToken)
	}
}

func requireRotationRejected(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	oldToken, newToken string,
	expires time.Time,
) {
	t.Helper()

	_, _, ok, err := repo.Rotate(ctx, oldToken, newToken, expires)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatalf("rotation accepted: token=%q", oldToken)
	}
}

func requireExpiredTokenCount(t *testing.T, ds *database.DataStore, want int) {
	t.Helper()

	var got int
	err := ds.DB().QueryRowContext(
		context.Background(),
		"SELECT count(*) FROM account_refresh_tokens WHERE expires_at <= now()",
	).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf("expired token count = %d, want %d", got, want)
	}
}

func requireSessionAbsent(t *testing.T, ds *database.DataStore, id uuid.UUID) {
	t.Helper()

	var exists bool
	err := ds.DB().QueryRowContext(
		context.Background(),
		"SELECT EXISTS(SELECT 1 FROM account_sessions WHERE id=$1)",
		id,
	).Scan(&exists)
	if err != nil {
		t.Fatal(err)
	}

	if exists {
		t.Fatalf("session %s still exists", id)
	}
}

func requireSessionTokenCount(
	t *testing.T,
	ds *database.DataStore,
	sessionID uuid.UUID,
	want int,
) {
	t.Helper()

	var got int
	err := ds.DB().QueryRowContext(
		context.Background(),
		"SELECT count(*) FROM account_refresh_tokens WHERE session_id=$1",
		sessionID,
	).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf("session token count = %d, want %d", got, want)
	}
}

func requireSessionCreate(
	t *testing.T,
	ctx context.Context,
	repo *SessionRepo,
	sessionID uuid.UUID,
	userID uint,
	token string,
	expires time.Time,
) {
	t.Helper()

	if err := repo.Create(ctx, sessionID, userID, token, expires); err != nil {
		t.Fatalf("create session %q: %v", token, err)
	}
}
