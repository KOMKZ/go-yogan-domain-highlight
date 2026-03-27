package model

import "time"

// SourceType 高亮标注来源类型
type SourceType string

const (
	// SourceTypeArticle 文章来源
	SourceTypeArticle SourceType = "article"
	// SourceTypeDoc 文档浏览器来源
	SourceTypeDoc SourceType = "doc"
)

// IsValidSourceType 校验来源类型
func IsValidSourceType(s string) bool {
	return SourceType(s) == SourceTypeArticle || SourceType(s) == SourceTypeDoc
}

// HighlightColor 高亮颜色
type HighlightColor string

const (
	ColorYellow HighlightColor = "yellow"
	ColorGreen  HighlightColor = "green"
	ColorBlue   HighlightColor = "blue"
	ColorPink   HighlightColor = "pink"
	ColorOrange HighlightColor = "orange"
)

// IsValidColor 校验颜色
func IsValidColor(c string) bool {
	switch HighlightColor(c) {
	case ColorYellow, ColorGreen, ColorBlue, ColorPink, ColorOrange:
		return true
	default:
		return false
	}
}

// Highlight 高亮标注实体
type Highlight struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	SourceType      string    `gorm:"size:50;not null;index:idx_source" json:"source_type"`
	SourceID        *uint     `gorm:"index:idx_source" json:"source_id"`
	SourceKey       string    `gorm:"size:500;not null;default:'';index:idx_source" json:"source_key"`
	AdminID         uint      `gorm:"not null;index" json:"admin_id"`
	Color           string    `gorm:"size:20;not null" json:"color"`
	Text            string    `gorm:"type:text;not null" json:"text"`
	Note            string    `gorm:"type:text" json:"note"`
	SerializedRange string    `gorm:"type:text;not null" json:"serialized_range"`
	SortOrder       int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt       time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null" json:"updated_at"`
}

// TableName 指定表名
func (Highlight) TableName() string {
	return "highlights"
}
