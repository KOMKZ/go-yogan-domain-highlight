package service

import (
	"context"
	"errors"
	"testing"

	highlightErrors "github.com/KOMKZ/go-yogan-domain-highlight/errors"
	"github.com/KOMKZ/go-yogan-domain-highlight/model"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

type mockRepo struct {
	highlights map[uint]*model.Highlight
	nextID     uint
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		highlights: make(map[uint]*model.Highlight),
		nextID:     1,
	}
}

func (m *mockRepo) Create(_ context.Context, entity *model.Highlight) error {
	entity.ID = m.nextID
	m.nextID++
	m.highlights[entity.ID] = entity
	return nil
}

func (m *mockRepo) FindByID(_ context.Context, id uint) (*model.Highlight, error) {
	e, ok := m.highlights[id]
	if !ok {
		return nil, nil
	}
	return e, nil
}

func (m *mockRepo) Update(_ context.Context, entity *model.Highlight) error {
	m.highlights[entity.ID] = entity
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id uint) error {
	delete(m.highlights, id)
	return nil
}

func (m *mockRepo) ListBySource(_ context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) ([]model.Highlight, error) {
	var result []model.Highlight
	for _, h := range m.highlights {
		if h.SourceType != sourceType || h.AdminID != adminID {
			continue
		}
		if sourceID != nil && (h.SourceID == nil || *h.SourceID != *sourceID) {
			continue
		}
		if sourceKey != "" && h.SourceKey != sourceKey {
			continue
		}
		result = append(result, *h)
	}
	return result, nil
}

func (m *mockRepo) DeleteBySource(_ context.Context, sourceType string, sourceID *uint, sourceKey string, adminID uint) error {
	for id, h := range m.highlights {
		if h.SourceType != sourceType || h.AdminID != adminID {
			continue
		}
		if sourceID != nil && (h.SourceID == nil || *h.SourceID != *sourceID) {
			continue
		}
		if sourceKey != "" && h.SourceKey != sourceKey {
			continue
		}
		delete(m.highlights, id)
	}
	return nil
}

func newTestService() (HighlightService, *mockRepo) {
	repo := newMockRepo()
	log := logger.NewCtxZapLogger("test.highlight")
	svc := NewHighlightService(repo, log)
	return svc, repo
}

func ptrUint(v uint) *uint       { return &v }
func ptrString(v string) *string { return &v }
func ptrInt(v int) *int          { return &v }

func TestCreate_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	result, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "hello world",
		SerializedRange: `{"startOffset":0,"endOffset":11}`,
		SortOrder:       0,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if result.Text != "hello world" {
		t.Fatalf("expected text 'hello world', got '%s'", result.Text)
	}
}

func TestCreate_InvalidSourceType(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, &CreateInput{
		SourceType:      "invalid",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "hello",
		SerializedRange: `{}`,
	})

	if !errors.Is(err, highlightErrors.ErrInvalidSourceType) {
		t.Fatalf("expected ErrInvalidSourceType, got %v", err)
	}
}

func TestCreate_InvalidColor(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "red",
		Text:            "hello",
		SerializedRange: `{}`,
	})

	if !errors.Is(err, highlightErrors.ErrInvalidColor) {
		t.Fatalf("expected ErrInvalidColor, got %v", err)
	}
}

func TestCreate_MissingSourceIdentifier_Article(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, &CreateInput{
		SourceType:      "article",
		AdminID:         1,
		Color:           "yellow",
		Text:            "hello",
		SerializedRange: `{}`,
	})

	if !errors.Is(err, highlightErrors.ErrMissingSourceIdentifier) {
		t.Fatalf("expected ErrMissingSourceIdentifier, got %v", err)
	}
}

func TestCreate_MissingSourceIdentifier_Doc(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		AdminID:         1,
		Color:           "yellow",
		Text:            "hello",
		SerializedRange: `{}`,
	})

	if !errors.Is(err, highlightErrors.ErrMissingSourceIdentifier) {
		t.Fatalf("expected ErrMissingSourceIdentifier, got %v", err)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.GetByID(ctx, 999)
	if !errors.Is(err, highlightErrors.ErrHighlightNotFound) {
		t.Fatalf("expected ErrHighlightNotFound, got %v", err)
	}
}

func TestUpdate_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	created, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "original",
		SerializedRange: `{}`,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.Update(ctx, created.ID, 1, &UpdateInput{
		Color: ptrString("blue"),
		Note:  ptrString("updated note"),
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	updated, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if updated.Color != "blue" {
		t.Fatalf("expected color 'blue', got '%s'", updated.Color)
	}
	if updated.Note != "updated note" {
		t.Fatalf("expected note 'updated note', got '%s'", updated.Note)
	}
}

func TestUpdate_NoPermission(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	created, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "original",
		SerializedRange: `{}`,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.Update(ctx, created.ID, 2, &UpdateInput{
		Color: ptrString("blue"),
	})
	if !errors.Is(err, highlightErrors.ErrNoPermission) {
		t.Fatalf("expected ErrNoPermission, got %v", err)
	}
}

func TestUpdate_InvalidColor(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	created, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "original",
		SerializedRange: `{}`,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.Update(ctx, created.ID, 1, &UpdateInput{
		Color: ptrString("red"),
	})
	if !errors.Is(err, highlightErrors.ErrInvalidColor) {
		t.Fatalf("expected ErrInvalidColor, got %v", err)
	}
}

func TestDelete_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	created, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "to delete",
		SerializedRange: `{}`,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.Delete(ctx, created.ID, 1)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = svc.GetByID(ctx, created.ID)
	if !errors.Is(err, highlightErrors.ErrHighlightNotFound) {
		t.Fatalf("expected ErrHighlightNotFound after delete, got %v", err)
	}
}

func TestDelete_NoPermission(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	created, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "not yours",
		SerializedRange: `{}`,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.Delete(ctx, created.ID, 2)
	if !errors.Is(err, highlightErrors.ErrNoPermission) {
		t.Fatalf("expected ErrNoPermission, got %v", err)
	}
}

func TestListBySource_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := svc.Create(ctx, &CreateInput{
			SourceType:      "doc",
			SourceKey:       "readme.md",
			AdminID:         1,
			Color:           "yellow",
			Text:            "highlight text",
			SerializedRange: `{}`,
			SortOrder:       i,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	highlights, err := svc.ListBySource(ctx, &ListBySourceInput{
		SourceType: "doc",
		SourceKey:  "readme.md",
		AdminID:    1,
	})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(highlights) != 3 {
		t.Fatalf("expected 3 highlights, got %d", len(highlights))
	}
}

func TestFormatCopyText_WithNotes(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "yellow",
		Text:            "first highlight",
		Note:            "important note",
		SerializedRange: `{}`,
		SortOrder:       0,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	_, err = svc.Create(ctx, &CreateInput{
		SourceType:      "doc",
		SourceKey:       "readme.md",
		AdminID:         1,
		Color:           "green",
		Text:            "second highlight",
		SerializedRange: `{}`,
		SortOrder:       1,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	text, err := svc.FormatCopyText(ctx, &ListBySourceInput{
		SourceType: "doc",
		SourceKey:  "readme.md",
		AdminID:    1,
	})
	if err != nil {
		t.Fatalf("format copy text failed: %v", err)
	}

	if text == "" {
		t.Fatal("expected non-empty copy text")
	}
}

func TestDeleteBySource_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := svc.Create(ctx, &CreateInput{
			SourceType:      "doc",
			SourceKey:       "readme.md",
			AdminID:         1,
			Color:           "yellow",
			Text:            "to be deleted",
			SerializedRange: `{}`,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	err := svc.DeleteBySource(ctx, &DeleteBySourceInput{
		SourceType: "doc",
		SourceKey:  "readme.md",
		AdminID:    1,
	})
	if err != nil {
		t.Fatalf("batch delete failed: %v", err)
	}

	highlights, err := svc.ListBySource(ctx, &ListBySourceInput{
		SourceType: "doc",
		SourceKey:  "readme.md",
		AdminID:    1,
	})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(highlights) != 0 {
		t.Fatalf("expected 0 highlights after batch delete, got %d", len(highlights))
	}
}

func TestCreate_ArticleSource_Success(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	articleID := ptrUint(42)
	result, err := svc.Create(ctx, &CreateInput{
		SourceType:      "article",
		SourceID:        articleID,
		AdminID:         1,
		Color:           "green",
		Text:            "article highlight",
		SerializedRange: `{"startOffset":5,"endOffset":22}`,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.SourceID == nil || *result.SourceID != 42 {
		t.Fatal("expected source_id to be 42")
	}
}
