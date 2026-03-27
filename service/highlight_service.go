package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	highlightErrors "github.com/KOMKZ/go-yogan-domain-highlight/errors"
	"github.com/KOMKZ/go-yogan-domain-highlight/model"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"go.uber.org/zap"
)

// HighlightRepository 高亮标注仓储接口（使用方定义）
type HighlightRepository interface {
	Create(ctx context.Context, entity *model.Highlight) error
	FindByID(ctx context.Context, id uint) (*model.Highlight, error)
	Update(ctx context.Context, entity *model.Highlight) error
	Delete(ctx context.Context, id uint) error
	ListBySource(ctx context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) ([]model.Highlight, error)
	DeleteBySource(ctx context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) error
}

// HighlightService 高亮标注服务接口
type HighlightService interface {
	Create(ctx context.Context, input *CreateInput) (*model.Highlight, error)
	GetByID(ctx context.Context, id uint) (*model.Highlight, error)
	Update(ctx context.Context, id uint, adminID uint, input *UpdateInput) error
	Delete(ctx context.Context, id uint, adminID uint) error
	ListBySource(ctx context.Context, input *ListBySourceInput) ([]model.Highlight, error)
	DeleteBySource(ctx context.Context, input *DeleteBySourceInput) error
	FormatCopyText(ctx context.Context, input *ListBySourceInput) (string, error)
}

type highlightService struct {
	repo   HighlightRepository
	logger *logger.CtxZapLogger
}

// NewHighlightService 创建高亮标注服务
func NewHighlightService(repo HighlightRepository, log *logger.CtxZapLogger) HighlightService {
	return &highlightService{repo: repo, logger: log}
}

// CreateInput 创建高亮输入
type CreateInput struct {
	SourceType      string
	SourceID        *uint
	SourceKey       string
	AdminID         uint
	Color           string
	Text            string
	Note            string
	SerializedRange string
	SortOrder       int
}

// Create 创建高亮标注
func (s *highlightService) Create(ctx context.Context, input *CreateInput) (*model.Highlight, error) {
	if !model.IsValidSourceType(input.SourceType) {
		return nil, highlightErrors.ErrInvalidSourceType
	}
	if !model.IsValidColor(input.Color) {
		return nil, highlightErrors.ErrInvalidColor
	}
	if err := validateSourceIdentifier(input.SourceType, input.SourceID, input.SourceKey); err != nil {
		return nil, err
	}

	now := time.Now()
	entity := &model.Highlight{
		SourceType:      input.SourceType,
		SourceID:        input.SourceID,
		SourceKey:       input.SourceKey,
		AdminID:         input.AdminID,
		Color:           input.Color,
		Text:            input.Text,
		Note:            input.Note,
		SerializedRange: input.SerializedRange,
		SortOrder:       input.SortOrder,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.Create(ctx, entity); err != nil {
		s.logger.ErrorCtx(ctx, "create highlight failed", zap.Error(err))
		return nil, err
	}

	s.logger.InfoCtx(ctx, "highlight created",
		zap.Uint("highlight_id", entity.ID),
		zap.String("source_type", entity.SourceType),
	)
	return entity, nil
}

// GetByID 根据 ID 获取高亮标注
func (s *highlightService) GetByID(ctx context.Context, id uint) (*model.Highlight, error) {
	entity, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if entity == nil {
		return nil, highlightErrors.ErrHighlightNotFound
	}
	return entity, nil
}

// UpdateInput 更新高亮输入
type UpdateInput struct {
	Color     *string
	Note      *string
	SortOrder *int
}

// Update 更新高亮标注
func (s *highlightService) Update(ctx context.Context, id uint, adminID uint, input *UpdateInput) error {
	entity, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if entity.AdminID != adminID {
		return highlightErrors.ErrNoPermission
	}

	if input.Color != nil {
		if !model.IsValidColor(*input.Color) {
			return highlightErrors.ErrInvalidColor
		}
		entity.Color = *input.Color
	}
	if input.Note != nil {
		entity.Note = *input.Note
	}
	if input.SortOrder != nil {
		entity.SortOrder = *input.SortOrder
	}
	entity.UpdatedAt = time.Now()

	return s.repo.Update(ctx, entity)
}

// Delete 删除高亮标注
func (s *highlightService) Delete(ctx context.Context, id uint, adminID uint) error {
	entity, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if entity.AdminID != adminID {
		return highlightErrors.ErrNoPermission
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.ErrorCtx(ctx, "delete highlight failed", zap.Uint("id", id), zap.Error(err))
		return err
	}

	s.logger.InfoCtx(ctx, "highlight deleted", zap.Uint("id", id))
	return nil
}

// ListBySourceInput 按来源查询输入
type ListBySourceInput struct {
	SourceType string
	SourceID   *uint
	SourceKey  string
	AdminID    uint
}

// ListBySource 按来源查询高亮列表
func (s *highlightService) ListBySource(ctx context.Context, input *ListBySourceInput) ([]model.Highlight, error) {
	if !model.IsValidSourceType(input.SourceType) {
		return nil, highlightErrors.ErrInvalidSourceType
	}
	if err := validateSourceIdentifier(input.SourceType, input.SourceID, input.SourceKey); err != nil {
		return nil, err
	}

	return s.repo.ListBySource(ctx, input.SourceType, input.SourceID, input.SourceKey, input.AdminID)
}

// DeleteBySourceInput 按来源批量删除输入
type DeleteBySourceInput struct {
	SourceType string
	SourceID   *uint
	SourceKey  string
	AdminID    uint
}

// DeleteBySource 按来源批量删除
func (s *highlightService) DeleteBySource(ctx context.Context, input *DeleteBySourceInput) error {
	if !model.IsValidSourceType(input.SourceType) {
		return highlightErrors.ErrInvalidSourceType
	}
	if err := validateSourceIdentifier(input.SourceType, input.SourceID, input.SourceKey); err != nil {
		return err
	}

	if err := s.repo.DeleteBySource(ctx, input.SourceType, input.SourceID, input.SourceKey, input.AdminID); err != nil {
		s.logger.ErrorCtx(ctx, "batch delete highlights failed", zap.Error(err))
		return err
	}

	s.logger.InfoCtx(ctx, "highlights batch deleted",
		zap.String("source_type", input.SourceType),
		zap.Uint("admin_id", input.AdminID),
	)
	return nil
}

// FormatCopyText 格式化高亮内容用于一键复制
func (s *highlightService) FormatCopyText(ctx context.Context, input *ListBySourceInput) (string, error) {
	highlights, err := s.ListBySource(ctx, input)
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	for i, h := range highlights {
		builder.WriteString(fmt.Sprintf("%d. %s\n", i+1, h.Text))
		if h.Note != "" {
			builder.WriteString(fmt.Sprintf("   备注：%s\n", h.Note))
		}
		if i < len(highlights)-1 {
			builder.WriteString("\n")
		}
	}

	return builder.String(), nil
}

func validateSourceIdentifier(sourceType string, sourceID *uint, sourceKey string) error {
	switch model.SourceType(sourceType) {
	case model.SourceTypeArticle:
		if sourceID == nil || *sourceID == 0 {
			return highlightErrors.ErrMissingSourceIdentifier
		}
	case model.SourceTypeDoc:
		if sourceKey == "" {
			return highlightErrors.ErrMissingSourceIdentifier
		}
	}
	return nil
}
