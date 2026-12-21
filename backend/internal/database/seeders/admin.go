package seeders

import (
	"errors"
	"fmt"
	"furni/internal/common/helper"
	"furni/internal/config"
	"furni/internal/constants"
	"furni/internal/domain/model"
	"uuid"

	"gorm.io/gorm"
)

func seedAdmin(tx *gorm.DB, cfg *config.Seed) error {
	var admin model.User

	err := tx.Unscoped().Where("email = ?", cfg.Email).First(&admin).Error
	switch {
	case err == nil:
		updates := make(map[string]any)
		if admin.DeletedAt.Valid {
			updates["deleted_at"] = nil
		}

		if len(updates) > 0 {
			if err := tx.Unscoped().Model(&admin).Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update admin: %w", err)
			}
		}
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		hashedPassword, err := helper.HashPassword(cfg.Password)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		admin = model.User{
			ID:           uuid.NewV7(),
			FirstName:    "Super",
			LastName:     "Admin",
			FullName:     "Super Admin",
			Email:        cfg.Email,
			PasswordHash: hashedPassword,
			RoleCode:     constants.Admin,
		}

		if err := tx.Create(&admin).Error; err != nil {
			return fmt.Errorf("failed to create admin: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("failed to find admin: %w", err)
	}
}
