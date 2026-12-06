package accounthandler

import (
	"strings"

	"github.com/fengling/share-server/internal/store"
)

type publicUser struct {
	ID            int64    `json:"id"`
	Username      string   `json:"username"`
	Nickname      string   `json:"nickname"`
	Email         string   `json:"email"`
	EmailVerified int      `json:"email_verified"`
	Avatar        string   `json:"avatar"`
	Bio           string   `json:"bio"`
	Role          string   `json:"role"`
	IsActive      int      `json:"is_active"`
	CreatedAt     string   `json:"created_at"`
	Tags          []string `json:"tags"`
}

func userPublic(u *store.User) publicUser {
	return publicUser{
		ID:            u.ID,
		Username:      u.Username,
		Nickname:      u.Nickname,
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		Avatar:        u.Avatar,
		Bio:           u.Bio,
		Role:          u.Role,
		IsActive:      u.IsActive,
		CreatedAt:     u.CreatedAt,
		Tags:          userTags(u.Tags),
	}
}

// userTags mirrors user_tags_arr(): at most 5 unique tags, each <= 10 chars.
func userTags(raw string) []string {
	out := []string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		t := strings.TrimSpace(part)
		if t == "" || len([]rune(t)) > 10 {
			continue
		}
		dup := false
		for _, seen := range out {
			if seen == t {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, t)
		if len(out) >= 5 {
			break
		}
	}
	return out
}
