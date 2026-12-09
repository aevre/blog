// Package service implements content and RSS use cases.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"blog-server/internal/authz"
	contentmodel "blog-server/internal/content/model"
	"blog-server/internal/content/repository"
	"blog-server/internal/platform/cache"
	logger "blog-server/internal/platform/logging"
	"blog-server/internal/shared/contextx"
	"blog-server/internal/shared/errx"
	"blog-server/internal/shared/txmgr"
)

// PostService defines the interface for post business logic operations.
type PostService interface {
	GetPosts(ctx context.Context, page, pageSize int) ([]*contentmodel.Post, int, error)
	GetPostsWithContent(ctx context.Context) ([]*contentmodel.Post, error)
	GetPostsMeta(ctx context.Context) []*contentmodel.Post
	GetPostByID(ctx context.Context, id uint) (*contentmodel.Post, error)
	CreatePost(ctx context.Context, user contextx.User, input *CreatePostInput) (*contentmodel.Post, error)
	FlushViewCountToDB(ctx context.Context) error

	AdminGetPosts(ctx context.Context, user contextx.User, status *contentmodel.PostStatus, keyword *string, page, pageSize int) ([]*contentmodel.Post, int, error)
	AdminGetPostByID(ctx context.Context, user contextx.User, id uint) (*contentmodel.Post, error)
	UpdatePost(ctx context.Context, user contextx.User, input *UpdatePostInput) (*contentmodel.Post, error)
	DeletePost(ctx context.Context, user contextx.User, id uint) error
}

// CreatePostInput groups all parameters for creating a post.
type CreatePostInput struct {
	Title   string
	Summary *string
	Content string
	Cover   *string
	Status  contentmodel.PostStatus

	CategoryIDs []uint
	Tags        []uint
}

// UpdatePostInput groups all parameters for updating a post.
type UpdatePostInput struct {
	ID uint

	Title       *string
	Summary     *string
	Cover       *string
	Content     *string
	Status      *contentmodel.PostStatus
	CategoryIDs *[]uint
	Tags        *[]uint
}

type viewCounter interface {
	cache.Store
	cache.AtomicStore
	cache.PatternScanner
}

// postService implements the PostService interface.
type postService struct {
	tx    txmgr.TxManager
	log   logger.Logger
	rc    viewCounter
	pr    repository.PostRepo
	authz authz.Authorizer
}

// NewPostService creates and returns a new PostService instance.
func NewPostService(
	tx txmgr.TxManager,
	log logger.Logger,
	pr repository.PostRepo,
	rc *cache.Client,
	auth authz.Authorizer,
) PostService {
	return &postService{
		log:   log,
		rc:    rc,
		tx:    tx,
		pr:    pr,
		authz: auth,
	}
}

func (s *postService) requireAdmin(user contextx.User, action authz.Action) error {
	if user.ID == 0 {
		return errx.New(errx.CodeUnauthorized, errors.New("missing actor"))
	}
	return s.authz.Require(user.Role, authz.ResourcePost, action)
}

// GetPosts retrieves all published posts with pagination.
func (s *postService) GetPosts(ctx context.Context, page, pageSize int) ([]*contentmodel.Post, int, error) {
	count, err := s.pr.CountPublished(ctx)
	if err != nil {
		return nil, 0, err
	}
	ps, err := s.pr.ListPublished(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return ps, count, nil
}

// GetPostsWithContent retrieves all posts with content.
// WARNING: The current repo does not support it yet, so reuse it for now.
func (s *postService) GetPostsWithContent(ctx context.Context) ([]*contentmodel.Post, error) {
	return nil, nil
}

// GetPostsMeta retrieves metadata for all published posts.
func (s *postService) GetPostsMeta(ctx context.Context) []*contentmodel.Post {
	posts, err := s.pr.ListPublishedForSitemap(ctx)
	if err != nil {
		s.log.Error("get posts meta failed", logger.Err(err))
		return []*contentmodel.Post{}
	}
	return posts
}

// GetPostByID retrieves a single post and asynchronously increments view count.
func (s *postService) GetPostByID(ctx context.Context, id uint) (*contentmodel.Post, error) {
	version, err := s.pr.PublishedVersion(ctx, id)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("blog:post:detail:%d:%d", id, version.UnixNano())
	var post *contentmodel.Post
	if value, err := s.rc.Get(ctx, key); err == nil {
		if err := json.Unmarshal([]byte(value), &post); err != nil {
			post = nil
		}
	}
	if post == nil || post.ID != id {
		post, err = s.pr.GetPublishedByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if value, err := json.Marshal(post); err == nil {
			if err := s.rc.Set(ctx, key, string(value), time.Minute); err != nil {
				s.log.Error("cache post detail failed", logger.Err(err))
			}
		}
	}

	go func(postID uint) {
		bgCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := s.rc.Incr(bgCtx, fmt.Sprintf("blog:post:view_count:%d", postID)); err != nil {
			s.log.Error("incr post view count failed", logger.Err(err))
		}
	}(post.ID)

	return post, nil
}

// CreatePost creates a new post with tags and categories.
func (s *postService) CreatePost(ctx context.Context, user contextx.User, input *CreatePostInput) (*contentmodel.Post, error) {
	if err := s.requireAdmin(user, authz.ActionCreate); err != nil {
		return nil, err
	}

	contentLength := utf8.RuneCountInString(input.Content)

	readTime := uint(max(1, (contentLength+199)/200))

	post := &contentmodel.Post{
		Title:           input.Title,
		Summary:         input.Summary,
		Cover:           input.Cover,
		Content:         input.Content,
		ReadTimeMinutes: readTime,
		UserID:          user.ID,
		Status:          input.Status,
	}

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		created, err := s.pr.Create(ctx, post)
		if err != nil {
			return err
		}
		post = created

		if err := s.pr.AddTags(ctx, post.ID, input.Tags); err != nil {
			return err
		}
		if err := s.pr.AddCategories(ctx, post.ID, input.CategoryIDs); err != nil {
			return err
		}

		post, err = s.pr.GetAdminListItemByID(ctx, post.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return post, nil
}

// AdminGetPosts retrieves all posts inclueing drafts for admin.
func (s *postService) AdminGetPosts(ctx context.Context, user contextx.User, status *contentmodel.PostStatus, keyword *string, page, pageSize int) ([]*contentmodel.Post, int, error) {
	if err := s.requireAdmin(user, authz.ActionRead); err != nil {
		return nil, 0, err
	}
	count, err := s.pr.CountAll(ctx, status, keyword)
	if err != nil {
		return nil, 0, err
	}
	posts, err := s.pr.ListAll(ctx, status, keyword, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	return posts, count, nil
}

// AdminGetPostByID retrieves a single post by ID for admin.
func (s *postService) AdminGetPostByID(ctx context.Context, user contextx.User, id uint) (*contentmodel.Post, error) {
	if err := s.requireAdmin(user, authz.ActionRead); err != nil {
		return nil, err
	}
	return s.pr.GetByID(ctx, id)
}

// UpdatePost updates a post with tags and categories.
func (s *postService) UpdatePost(ctx context.Context, user contextx.User, input *UpdatePostInput) (*contentmodel.Post, error) {
	if err := s.requireAdmin(user, authz.ActionUpdate); err != nil {
		return nil, err
	}

	post := &contentmodel.Post{
		ID: input.ID,
	}

	if input.Title != nil {
		post.Title = *input.Title
	}
	if input.Summary != nil {
		post.Summary = input.Summary
	}
	if input.Cover != nil {
		post.Cover = input.Cover
	}
	if input.Content != nil {
		post.Content = *input.Content
		contentLength := utf8.RuneCountInString(post.Content)
		post.ReadTimeMinutes = uint(max(1, (contentLength+199)/200))
	}
	if input.Status != nil {
		post.Status = *input.Status
	}

	version, versionErr := s.pr.PublishedVersion(ctx, input.ID)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.pr.Update(ctx, post); err != nil {
			return err
		}

		if input.Tags != nil {
			if err := s.pr.SetTags(ctx, input.ID, *input.Tags); err != nil {
				return err
			}
		}

		if input.CategoryIDs != nil {
			if err := s.pr.SetCategories(ctx, input.ID, *input.CategoryIDs); err != nil {
				return err
			}
		}

		var err error
		post, err = s.pr.GetAdminListItemByID(ctx, input.ID)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if versionErr == nil {
		s.invalidateDetail(ctx, input.ID, version)
	}
	return post, nil
}

func (s *postService) invalidateDetail(ctx context.Context, id uint, version time.Time) {
	key := fmt.Sprintf("blog:post:detail:%d:%d", id, version.UnixNano())
	if err := s.rc.Delete(ctx, key); err != nil {
		s.log.Error("invalidate post detail failed", logger.Err(err))
	}
}

// DeletePost soft-deletes a post.
func (s *postService) DeletePost(ctx context.Context, user contextx.User, id uint) error {
	if err := s.requireAdmin(user, authz.ActionDelete); err != nil {
		return err
	}
	version, err := s.pr.PublishedVersion(ctx, id)
	if err := s.pr.Delete(ctx, id); err != nil {
		return err
	}
	if err == nil {
		s.invalidateDetail(ctx, id, version)
	}
	return nil
}

// FlushViewCountToDB flushes accumulated view counts from Redis to the database.
func (s *postService) FlushViewCountToDB(ctx context.Context) error {
	var cursor uint64
	var allErrors []error

	s.log.Info("Flushing post view count to DB...")

	for {
		keys, next, err := s.rc.Scan(ctx, "blog:post:view_count:*", cursor, 100)
		if err != nil {
			return fmt.Errorf("failed to scan Redis keys for post view count: %w", err)
		}
		cursor = next

		if len(keys) > 0 {
			allErrors = append(allErrors, s.flushViewCountBatch(ctx, keys)...)
		}

		if cursor == 0 {
			break
		}
	}

	if len(allErrors) > 0 {
		return fmt.Errorf("flush completed with %d errors: %w", len(allErrors), errors.Join(allErrors...))
	}

	return nil
}

func (s *postService) flushViewCountBatch(ctx context.Context, keys []string) []error {
	data, err := s.rc.PopBatch(ctx, keys)
	if err != nil {
		return []error{fmt.Errorf("PopBatch failed: %w", err)}
	}

	updates, keysByPostID := parseViewCounts(data)
	if len(updates) == 0 {
		return nil
	}

	if err := s.pr.BatchIncrViewCounts(ctx, updates); err != nil {
		errs := []error{fmt.Errorf("db update failed: %w", err)}
		errs = append(errs, restoreViewCounts(ctx, s.rc, updates, keysByPostID)...)
		return errs
	}

	return nil
}

func parseViewCounts(data map[string]string) (updates map[uint]int64, keysByPostID map[uint]string) {
	updates = make(map[uint]int64)
	keysByPostID = make(map[uint]string)

	for key, valStr := range data {
		count, err := strconv.ParseInt(valStr, 10, 64)
		if err != nil || count == 0 {
			continue
		}

		parts := strings.Split(key, ":")
		if len(parts) < 4 {
			continue
		}

		postID, err := strconv.ParseUint(parts[len(parts)-1], 10, 64)
		if err != nil {
			continue
		}

		id := uint(postID)
		updates[id] += count
		keysByPostID[id] = key
	}

	return updates, keysByPostID
}

func restoreViewCounts(ctx context.Context, store cache.AtomicStore, updates map[uint]int64, keysByPostID map[uint]string) []error {
	var errs []error
	for postID, count := range updates {
		if _, err := store.IncrBy(ctx, keysByPostID[postID], count); err != nil {
			errs = append(errs, fmt.Errorf("restore view count for post %d: %w", postID, err))
		}
	}
	return errs
}
