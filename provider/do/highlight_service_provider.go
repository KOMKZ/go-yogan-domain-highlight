package do

import (
	"github.com/KOMKZ/go-yogan-domain-highlight/repository"
	"github.com/KOMKZ/go-yogan-domain-highlight/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

// ProvideHighlightService 注册高亮标注服务到 DI 容器
func ProvideHighlightService(i do.Injector) (service.HighlightService, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}

	log, err := do.InvokeNamed[*logger.CtxZapLogger](i, "rong-admin.highlight")
	if err != nil {
		return nil, err
	}

	repo := repository.NewHighlightRepository(db)
	return service.NewHighlightService(repo, log), nil
}
