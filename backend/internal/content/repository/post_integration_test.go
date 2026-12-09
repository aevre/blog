package repository

import (
	"context"
	"os"
	"testing"

	contentmodel "blog-server/internal/content/model"
	"blog-server/internal/platform/config"
	"blog-server/internal/platform/database"
	logger "blog-server/internal/platform/logging"
	"blog-server/migration"

	"github.com/google/uuid"
)

func TestPostIntegration(t *testing.T) {
	ds, ctx, userID := setupPostIntegration(t)
	repo := NewPostRepo(ds)

	post := createTestPost(t, ctx, repo, userID)

	t.Run("ownership", func(t *testing.T) {
		testPostOwnership(t, ctx, repo, userID, post.ID)
	})

	t.Run("published version", func(t *testing.T) {
		testPublishedVersion(t, ctx, repo, post.ID)
	})

	t.Run("draft visibility", func(t *testing.T) {
		testDraftVisibility(t, ctx, repo, post.ID)
	})

	t.Run("transaction rollback", func(t *testing.T) {
		testPostRollback(t, ctx, ds, repo, userID)
	})
}

func setupPostIntegration(t *testing.T) (*database.DataStore, context.Context, uint) {
	t.Helper()

	name := os.Getenv("TEST_POSTGRES_DB")
	if name == "" {
		t.Skip("set TEST_POSTGRES_DB to a disposable database")
	}

	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:    "/run/postgresql",
			Port:    5432,
			User:    os.Getenv("USER"),
			Name:    name,
			SSLMode: "disable",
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
		SetUsername("test-" + uuid.NewString()).
		SetEmail(uuid.NewString() + "@integration.example.com").
		SetPassword("hash").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return ds, ctx, user.ID
}

func createTestPost(
	t *testing.T,
	ctx context.Context,
	repo PostRepo,
	userID uint,
) *contentmodel.Post {
	t.Helper()

	post, err := repo.Create(ctx, &contentmodel.Post{
		Title:           "published",
		Content:         "body",
		UserID:          userID,
		Status:          contentmodel.PostStatusPublish,
		ReadTimeMinutes: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	return post
}

func testPostOwnership(
	t *testing.T,
	ctx context.Context,
	repo PostRepo,
	userID uint,
	postID uint,
) {
	t.Helper()

	owner, err := repo.IsOwner(ctx, userID, postID)
	if err != nil {
		t.Fatal(err)
	}
	if !owner {
		t.Fatal("post owner was not recognized")
	}

	owner, err = repo.IsOwner(ctx, userID+1, postID)
	if err != nil {
		t.Fatal(err)
	}
	if owner {
		t.Fatal("non-owner was recognized as owner")
	}
}

func testPublishedVersion(
	t *testing.T,
	ctx context.Context,
	repo PostRepo,
	postID uint,
) {
	t.Helper()

	before, err := repo.PublishedVersion(ctx, postID)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, &contentmodel.Post{
		ID:    postID,
		Title: "edited",
	}); err != nil {
		t.Fatal(err)
	}

	after, err := repo.PublishedVersion(ctx, postID)
	if err != nil {
		t.Fatal(err)
	}

	if !after.After(before) {
		t.Fatalf("version did not advance: before=%v after=%v", before, after)
	}
}

func testDraftVisibility(
	t *testing.T,
	ctx context.Context,
	repo PostRepo,
	postID uint,
) {
	t.Helper()

	if err := repo.Update(ctx, &contentmodel.Post{
		ID:     postID,
		Status: contentmodel.PostStatusDraft,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.PublishedVersion(ctx, postID); err == nil {
		t.Fatal("draft remains public")
	}
}

func testPostRollback(
	t *testing.T,
	ctx context.Context,
	ds *database.DataStore,
	repo PostRepo,
	userID uint,
) {
	t.Helper()

	count := countPosts(t, ctx, ds)

	err := ds.WithTx(ctx, func(txctx context.Context) error {
		if _, err := repo.Create(txctx, &contentmodel.Post{
			Title:           "rollback",
			Content:         "body",
			UserID:          userID,
			Status:          contentmodel.PostStatusDraft,
			ReadTimeMinutes: 1,
		}); err != nil {
			return err
		}

		return context.Canceled
	})
	if err == nil {
		t.Fatal("expected transaction rollback")
	}

	if got := countPosts(t, ctx, ds); got != count {
		t.Fatalf("transaction rollback count=%d, want %d", got, count)
	}
}

func countPosts(t *testing.T, ctx context.Context, ds *database.DataStore) int {
	t.Helper()

	count, err := ds.Client(ctx).Post.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return count
}
