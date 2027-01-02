package auth

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (User, error) {
	var user User

	err := r.db.WithContext(ctx).
		Where("username = ?", username).
		Take(&user).Error
	if err != nil {
		return User{}, fmt.Errorf("find user by username: %w", err)
	}

	return user, nil
}

func (r *Repository) CreateSession(ctx context.Context, session *Session) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").
			Take(&user, "id = ?", session.UserID).Error
		if err != nil {
			return fmt.Errorf("lock user for session creation: %w", err)
		}

		now := time.Now()
		var sessionIDs []string
		err = tx.Model(&Session{}).
			Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", user.ID, now).
			Order("created_at DESC, id DESC").
			Offset(4). // 5
			Pluck("id", &sessionIDs).Error
		if err != nil {
			return fmt.Errorf("find sessions to revoke: %w", err)
		}

		if len(sessionIDs) > 0 {
			err = tx.Model(&Session{}).
				Where("id IN ? AND revoked_at IS NULL", sessionIDs).
				Updates(map[string]any{
					"revoked_at":        now,
					"revocation_reason": RevocationLimit,
				}).Error
			if err != nil {
				return fmt.Errorf("revoke oldest sessions: %w", err)
			}
		}

		if err := tx.Create(session).Error; err != nil {
			return fmt.Errorf("create session: %w", err)
		}
		return nil
	})
}
