package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type categoryGraphqlMapper struct {
}

func NewCategoryGraphqlMapper() *categoryGraphqlMapper {
	return &categoryGraphqlMapper{}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategory(status, message string, category *response.CategoryResponse) *model.APIResponseCategory {
	return &model.APIResponseCategory{
		Status:  status,
		Message: message,
		Data:    c.mapResponseCategory(category),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryDeleteAt(status, message string, category *response.CategoryResponseDeleteAt) *model.APIResponseCategoryDeleteAt {
	return &model.APIResponseCategoryDeleteAt{
		Status:  status,
		Message: message,
		Data:    c.mapResponseCategoryDeleteAt(category),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponsesCategory(status, message string, category []*response.CategoryResponse) *model.APIResponsesCategory {
	return &model.APIResponsesCategory{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCategory(category),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryDelete(status, message string) *model.APIResponseCategoryDelete {
	return &model.APIResponseCategoryDelete{
		Status:  status,
		Message: message,
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryAll(status, message string) *model.APIResponseCategoryAll {
	return &model.APIResponseCategoryAll{
		Status:  status,
		Message: message,
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponsePaginationCategory(status, message string, categories []*response.CategoryResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationCategory {
	return &model.APIResponsePaginationCategory{
		Status:     status,
		Message:    message,
		Data:       c.mapResponsesCategory(categories),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponsePaginationCategoryDeleteAt(status, message string, categories []*response.CategoryResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationCategoryDeleteAt {
	return &model.APIResponsePaginationCategoryDeleteAt{
		Status:     status,
		Message:    message,
		Data:       c.mapResponsesCategoryDeleteAt(categories),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryMonthlyPrice(status, message string, categories []*response.CategoryMonthPriceResponse) *model.APIResponseCategoryMonthPrice {
	return &model.APIResponseCategoryMonthPrice{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCategoryMonthlyPrice(categories),
	}
}
func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryYearlyPrice(status, message string, categories []*response.CategoryYearPriceResponse) *model.APIResponseCategoryYearPrice {
	return &model.APIResponseCategoryYearPrice{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCategoryYearlyPrice(categories),
	}
}

func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryMonthlyTotalPrice(status, message string, categories []*response.CategoriesMonthlyTotalPriceResponse) *model.APIResponseCategoryMonthlyTotalPrice {
	return &model.APIResponseCategoryMonthlyTotalPrice{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCategoryMonthlyTotalPrice(categories),
	}
}
func (c *categoryGraphqlMapper) ToGraphqlResponseCategoryYearlyTotalPrice(status, message string, categories []*response.CategoriesYearlyTotalPriceResponse) *model.APIResponseCategoryYearlyTotalPrice {
	return &model.APIResponseCategoryYearlyTotalPrice{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCategoryYearlyTotalPrice(categories),
	}
}

func (c *categoryGraphqlMapper) mapResponseCategory(data *response.CategoryResponse) *model.CategoryResponse {
	return &model.CategoryResponse{
		ID:            int32(data.ID),
		Name:          data.Name,
		Description:   &data.Description,
		SlugCategory:  &data.SlugCategory,
		ImageCategory: &data.ImageCategory,
		CreatedAt:     &data.CreatedAt,
		UpdatedAt:     &data.UpdatedAt,
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategory(categories []*response.CategoryResponse) []*model.CategoryResponse {
	var responses []*model.CategoryResponse

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategory(category))
	}

	return responses
}

func (c *categoryGraphqlMapper) mapResponseCategoryDeleteAt(data *response.CategoryResponseDeleteAt) *model.CategoryResponseDeleteAt {
	return &model.CategoryResponseDeleteAt{
		ID:            int32(data.ID),
		Name:          data.Name,
		Description:   &data.Description,
		SlugCategory:  &data.SlugCategory,
		ImageCategory: &data.ImageCategory,
		CreatedAt:     &data.CreatedAt,
		UpdatedAt:     &data.UpdatedAt,
		DeletedAt:     data.DeletedAt,
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategoryDeleteAt(categories []*response.CategoryResponseDeleteAt) []*model.CategoryResponseDeleteAt {
	var responses []*model.CategoryResponseDeleteAt

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategoryDeleteAt(category))
	}

	return responses
}

func (c *categoryGraphqlMapper) mapResponseCategoryMonthlyPrice(category *response.CategoryMonthPriceResponse) *model.CategoryMonthPriceResponse {
	return &model.CategoryMonthPriceResponse{
		Month:        category.Month,
		CategoryID:   int32(category.CategoryID),
		CategoryName: category.CategoryName,
		OrderCount:   int32(category.OrderCount),
		ItemsSold:    int32(category.ItemsSold),
		TotalRevenue: int32(category.TotalRevenue),
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategoryMonthlyPrice(categories []*response.CategoryMonthPriceResponse) []*model.CategoryMonthPriceResponse {
	var responses []*model.CategoryMonthPriceResponse

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategoryMonthlyPrice(category))
	}

	return responses
}

func (c *categoryGraphqlMapper) mapResponseCategoryYearlyPrice(category *response.CategoryYearPriceResponse) *model.CategoryYearPriceResponse {
	return &model.CategoryYearPriceResponse{
		Year:         category.Year,
		CategoryID:   int32(category.CategoryID),
		CategoryName: category.CategoryName,
		OrderCount:   int32(category.OrderCount),
		ItemsSold:    int32(category.ItemsSold),
		TotalRevenue: int32(category.TotalRevenue),
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategoryYearlyPrice(categories []*response.CategoryYearPriceResponse) []*model.CategoryYearPriceResponse {
	var responses []*model.CategoryYearPriceResponse

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategoryYearlyPrice(category))
	}

	return responses
}

func (c *categoryGraphqlMapper) mapResponseCategoryMonthlyTotalPrice(category *response.CategoriesMonthlyTotalPriceResponse) *model.CategoriesMonthlyTotalPriceResponse {
	return &model.CategoriesMonthlyTotalPriceResponse{
		Month:        category.Month,
		Year:         category.Year,
		TotalRevenue: int32(category.TotalRevenue),
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategoryMonthlyTotalPrice(categories []*response.CategoriesMonthlyTotalPriceResponse) []*model.CategoriesMonthlyTotalPriceResponse {
	var responses []*model.CategoriesMonthlyTotalPriceResponse

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategoryMonthlyTotalPrice(category))
	}

	return responses
}

func (c *categoryGraphqlMapper) mapResponseCategoryYearlyTotalPrice(category *response.CategoriesYearlyTotalPriceResponse) *model.CategoriesYearlyTotalPriceResponse {
	return &model.CategoriesYearlyTotalPriceResponse{
		Year:         category.Year,
		TotalRevenue: int32(category.TotalRevenue),
	}
}

func (c *categoryGraphqlMapper) mapResponsesCategoryYearlyTotalPrice(categories []*response.CategoriesYearlyTotalPriceResponse) []*model.CategoriesYearlyTotalPriceResponse {
	var responses []*model.CategoriesYearlyTotalPriceResponse

	for _, category := range categories {
		responses = append(responses, c.mapResponseCategoryYearlyTotalPrice(category))
	}

	return responses
}
