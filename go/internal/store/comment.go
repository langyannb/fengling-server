package store

import (
	"context"
	"errors"
)

// ErrCommentNotFound is returned when the comment row does not exist.
var ErrCommentNotFound = errors.New("comment not found")

// Comment is one software review row, already joined with users (and apps for
// the admin list).
type Comment struct {
	ID        int64
	AppID     int64
	AppName   string
	UserID    int64
	Nickname  string
	Avatar    string
	Rating    *int64 // nil = 未评分
	Content   string
	CreatedAt string
	IsDeleted int64
}

// CommentStore is the surface of the software comments domain.
type CommentStore interface {
	// ListComments returns the not-deleted comments of one app, newest first,
	// plus the total count.
	ListComments(ctx context.Context, appID int64, page, size int) ([]Comment, int64, error)
	// AvgRating is ROUND(AVG(rating), 1) over not-deleted comments that carry a
	// rating; 0 when the app has none.
	AvgRating(ctx context.Context, appID int64) (float64, error)
	// MyComment is the caller's not-deleted comment for the app, or nil.
	MyComment(ctx context.Context, appID, userID int64) (*Comment, error)
	// UpsertComment keeps one row per (app_id, user_id): it inserts on first
	// submit, otherwise replaces content/rating, clears is_deleted and refreshes
	// created_at (which doubles as the last-submit time for rate limiting).
	UpsertComment(ctx context.Context, appID, userID int64, content string, rating *int64) (int64, error)
	// CountRecentComments counts this user's comments submitted in the last
	// seconds seconds (any app).
	CountRecentComments(ctx context.Context, userID int64, seconds int) (int, error)
	// CommentOwner returns the user_id of a comment; ErrCommentNotFound if absent.
	CommentOwner(ctx context.Context, id int64) (int64, error)
	DeleteComment(ctx context.Context, id int64) error
	// ListAdminComments returns every row including soft-deleted ones, newest
	// first; appID>0 filters one app, keyword matches content/nickname/username.
	ListAdminComments(ctx context.Context, appID int64, keyword string, page, size int) ([]Comment, int64, error)
}
