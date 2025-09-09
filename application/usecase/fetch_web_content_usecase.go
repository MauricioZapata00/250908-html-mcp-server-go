package usecase

import (
	"context"
	"html-mcp-server-go/application/service"
	"html-mcp-server-go/domain/model"
)

type FetchWebContentUseCase struct {
	fetchService *service.ContentFetchService
}

func NewFetchWebContentUseCase(fetchService *service.ContentFetchService) *FetchWebContentUseCase {
	return &FetchWebContentUseCase{
		fetchService: fetchService,
	}
}

func (uc *FetchWebContentUseCase) Execute(ctx context.Context, request model.FetchRequest) (*model.WebContent, error) {
	return uc.fetchService.FetchWebContent(ctx, request)
}