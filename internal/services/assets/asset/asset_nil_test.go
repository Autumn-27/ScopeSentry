package asset

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	assetRepo "github.com/Autumn-27/ScopeSentry/internal/repositories/assets/asset"
	"github.com/gin-gonic/gin"
)

// nilRepo 模拟仓库层在文档不存在时返回 (nil, nil) 的行为
type nilRepo struct {
	assetRepo.Repository
}

func (nilRepo) GetAssetByID(context.Context, string) (*models.Asset, error) { return nil, nil }

func (nilRepo) FindBodyByHash(context.Context, string) (models.HttpBody, error) {
	return models.HttpBody{}, nil
}

func TestGetAssetByIDMissingDocumentDoesNotPanic(t *testing.T) {
	s := &service{assetRepo: nilRepo{}}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/assets/asset/detail", nil)

	got, err := s.GetAssetByID(c, "64b7f0c2a1b2c3d4e5f60718")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil asset when document is missing, got %#v", got)
	}
}
