package seeders

import (
	"context"
	"furni/internal/config"

	"gorm.io/gorm"
)

func Run(ctx context.Context, db *gorm.DB, cfg *config.Seed) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := seedAdmin(tx, cfg)
		if err != nil {
			return err
		}
		return nil
	})
}
