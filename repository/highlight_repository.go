package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-highlight/model"
	"gorm.io/gorm"
)

type highlightRepository struct {
	db *gorm.DB
}

// NewHighlightRepository 创建高亮标注仓储
func NewHighlightRepository(db *gorm.DB) *highlightRepository {
	return &highlightRepository{db: db}
}

// Create 创建高亮标注
func (r *highlightRepository) Create(ctx context.Context, entity *model.Highlight) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// FindByID 根据 ID 查找
func (r *highlightRepository) FindByID(ctx context.Context, id uint) (*model.Highlight, error) {
	var entity model.Highlight
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&entity).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

// Update 更新高亮标注
func (r *highlightRepository) Update(ctx context.Context, entity *model.Highlight) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

// Delete 删除高亮标注
func (r *highlightRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Highlight{}, id).Error
}

// ListBySource 按来源查询高亮列表（按 sort_order 排序）
func (r *highlightRepository) ListBySource(ctx context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) ([]model.Highlight, error) {
	query := r.db.WithContext(ctx).
		Where("source_type = ? AND admin_id = ?", sourceType, adminID)

	if sourceID != nil {
		query = query.Where("source_id = ?", *sourceID)
	}
	if sourceKey != "" {
		query = query.Where("source_key = ?", sourceKey)
	}

	var highlights []model.Highlight
	err := query.Order("sort_order ASC, id ASC").Find(&highlights).Error
	return highlights, err
}

// DeleteBySource 按来源批量删除
func (r *highlightRepository) DeleteBySource(ctx context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) error {
	query := r.db.WithContext(ctx).
		Where("source_type = ? AND admin_id = ?", sourceType, adminID)

	if sourceID != nil {
		query = query.Where("source_id = ?", *sourceID)
	}
	if sourceKey != "" {
		query = query.Where("source_key = ?", sourceKey)
	}

	return query.Delete(&model.Highlight{}).Error
}
