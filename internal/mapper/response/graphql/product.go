package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type productGraphqlMapper struct {
}

func NewProductGraphqlMapper() *productGraphqlMapper {
	return &productGraphqlMapper{}
}

func (p *productGraphqlMapper) ToGraphqlResponseProduct(status, message string, product *response.ProductResponse) *model.APIResponseProduct {
	return &model.APIResponseProduct{
		Status:  status,
		Message: message,
		Data:    p.mapResponseProduct(product),
	}
}

func (p *productGraphqlMapper) ToGraphqlResponsesProduct(status, message string, products []*response.ProductResponse) *model.APIResponsesProduct {
	return &model.APIResponsesProduct{
		Status:  status,
		Message: message,
		Data:    p.mapResponsesProduct(products),
	}
}

func (p *productGraphqlMapper) ToGraphqlResponseProductDeleteAt(status, message string, product *response.ProductResponseDeleteAt) *model.APIResponseProductDeleteAt {
	return &model.APIResponseProductDeleteAt{
		Status:  status,
		Message: message,
		Data:    p.mapResponseProductDeleteAt(product),
	}
}

func (p *productGraphqlMapper) ToGraphqlResponseProductDelete(status, message string) *model.APIResponseProductDelete {
	return &model.APIResponseProductDelete{
		Status:  status,
		Message: message,
	}
}

func (p *productGraphqlMapper) ToGraphqlResponseProductAll(status, message string) *model.APIResponseProductAll {
	return &model.APIResponseProductAll{
		Status:  status,
		Message: message,
	}
}

func (p *productGraphqlMapper) ToGraphqlResponsePaginationProduct(status, message string, products []*response.ProductResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationProduct {
	return &model.APIResponsePaginationProduct{
		Status:     status,
		Message:    message,
		Data:       p.mapResponsesProduct(products),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (p *productGraphqlMapper) ToGraphqlResponsePaginationProductDeleteAt(status, message string, products []*response.ProductResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationProductDeleteAt {
	return &model.APIResponsePaginationProductDeleteAt{
		Status:     status,
		Message:    message,
		Data:       p.mapResponsesProductDeleteAt(products),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (p *productGraphqlMapper) mapResponseProduct(product *response.ProductResponse) *model.ProductResponse {
	id := int32(product.ID)
	merchantID := int32(product.MerchantID)
	categoryID := int32(product.CategoryID)
	price := int32(product.Price)
	countInStock := int32(product.CountInStock)
	weight := int32(product.Weight)

	return &model.ProductResponse{
		ID:           id,
		MerchantID:   merchantID,
		CategoryID:   categoryID,
		Name:         product.Name,
		Description:  &product.Description,
		Price:        price,
		CountInStock: countInStock,
		Brand:        &product.Brand,
		Weight:       &weight,
		SlugProduct:  &product.SlugProduct,
		ImageProduct: &product.ImageProduct,
		Barcode:      &product.Barcode,
		CreatedAt:    product.CreatedAt,
		UpdatedAt:    product.UpdatedAt,
	}
}

func (p *productGraphqlMapper) mapResponsesProduct(products []*response.ProductResponse) []*model.ProductResponse {
	var mapped []*model.ProductResponse
	for _, product := range products {
		mapped = append(mapped, p.mapResponseProduct(product))
	}
	return mapped
}

func (p *productGraphqlMapper) mapResponseProductDeleteAt(product *response.ProductResponseDeleteAt) *model.ProductResponseDeleteAt {
	id := int32(product.ID)
	merchantID := int32(product.MerchantID)
	categoryID := int32(product.CategoryID)
	price := int32(product.Price)
	countInStock := int32(product.CountInStock)
	weight := int32(product.Weight)

	var deletedAt *string
	if product.DeleteAt != nil {
		deletedAt = product.DeleteAt
	}

	return &model.ProductResponseDeleteAt{
		ID:           id,
		MerchantID:   merchantID,
		CategoryID:   categoryID,
		Name:         product.Name,
		Description:  &product.Description,
		Price:        price,
		CountInStock: countInStock,
		Brand:        &product.Brand,
		Weight:       &weight,
		SlugProduct:  &product.SlugProduct,
		ImageProduct: &product.ImageProduct,
		Barcode:      &product.Barcode,
		CreatedAt:    product.CreatedAt,
		UpdatedAt:    product.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}

func (p *productGraphqlMapper) mapResponsesProductDeleteAt(products []*response.ProductResponseDeleteAt) []*model.ProductResponseDeleteAt {
	var mapped []*model.ProductResponseDeleteAt
	for _, product := range products {
		mapped = append(mapped, p.mapResponseProductDeleteAt(product))
	}
	return mapped
}
