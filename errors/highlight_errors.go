package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

// ModuleHighlight 高亮标注模块号
const ModuleHighlight = 69

var (
	// ErrHighlightNotFound 高亮标注不存在
	ErrHighlightNotFound = errcode.Register(errcode.New(
		ModuleHighlight, 1001, "highlight",
		"error.highlight.not_found", "高亮标注不存在",
		http.StatusNotFound,
	))
	// ErrInvalidSourceType 无效的来源类型
	ErrInvalidSourceType = errcode.Register(errcode.New(
		ModuleHighlight, 1002, "highlight",
		"error.highlight.invalid_source_type", "无效的来源类型",
		http.StatusBadRequest,
	))
	// ErrInvalidColor 无效的高亮颜色
	ErrInvalidColor = errcode.Register(errcode.New(
		ModuleHighlight, 1003, "highlight",
		"error.highlight.invalid_color", "无效的高亮颜色",
		http.StatusBadRequest,
	))
	// ErrMissingSourceIdentifier 缺少来源标识
	ErrMissingSourceIdentifier = errcode.Register(errcode.New(
		ModuleHighlight, 1004, "highlight",
		"error.highlight.missing_source_identifier", "缺少来源标识（source_id 或 source_key）",
		http.StatusBadRequest,
	))
	// ErrNoPermission 无权操作该高亮标注
	ErrNoPermission = errcode.Register(errcode.New(
		ModuleHighlight, 1005, "highlight",
		"error.highlight.no_permission", "无权操作该高亮标注",
		http.StatusForbidden,
	))
)
