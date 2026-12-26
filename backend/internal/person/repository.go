package person

import (
	"context"
	"gorm.io/gorm"
)

type Repository struct{ DB *gorm.DB }

func (r Repository) Insert(ctx context.Context, p *Person) error {
	return r.DB.WithContext(ctx).Create(p).Error
}
