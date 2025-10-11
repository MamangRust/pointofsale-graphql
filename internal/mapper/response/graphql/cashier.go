package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type cashierGraphqlMapper struct {
}

func NewCashierGraphqlMapper() *cashierGraphqlMapper {
	return &cashierGraphqlMapper{}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseCashier(status, message string, response *response.CashierResponse) *model.APIResponseCashier {
	return &model.APIResponseCashier{
		Status:  status,
		Message: message,
		Data:    c.mapResponseCashier(response),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponsesCashier(status, message string, response []*response.CashierResponse) *model.APIResponsesCashier {
	return &model.APIResponsesCashier{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCashier(response),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseCashierDeleteAt(status, message string, response *response.CashierResponseDeleteAt) *model.APIResponseCashierDeleteAt {
	return &model.APIResponseCashierDeleteAt{
		Status:  status,
		Message: message,
		Data:    c.mapResponseCashierDeleteAt(response),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseCashierDelete(status, message string) *model.APIResponseCashierDelete {
	return &model.APIResponseCashierDelete{
		Status:  status,
		Message: message,
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseCashierAll(status, message string) *model.APIResponseCashierAll {
	return &model.APIResponseCashierAll{
		Status:  status,
		Message: message,
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponsePaginationCashier(status, message string, data []*response.CashierResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationCashier {
	return &model.APIResponsePaginationCashier{
		Status:     status,
		Message:    message,
		Data:       c.mapResponsesCashier(data),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponsePaginationCashierDeleteAt(status, message string, data []*response.CashierResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationCashierDeleteAt {
	return &model.APIResponsePaginationCashierDeleteAt{
		Status:     status,
		Message:    message,
		Data:       c.mapResponsesCashierDeleteAt(data),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseMonthlySales(status, message string, data []*response.CashierResponseMonthSales) *model.APIResponseCashierMonthSales {
	return &model.APIResponseCashierMonthSales{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCashierMonthlySale(data),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseYearlySales(status, message string, data []*response.CashierResponseYearSales) *model.APIResponseCashierYearSales {
	return &model.APIResponseCashierYearSales{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCashierYearlySale(data),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseMonthlyTotalSales(status, message string, data []*response.CashierResponseMonthTotalSales) *model.APIResponseCashierMonthlyTotalSales {
	return &model.APIResponseCashierMonthlyTotalSales{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCashierMonthlyTotalSale(data),
	}
}

func (c *cashierGraphqlMapper) ToGraphqlResponseYearlyTotalSales(status, message string, data []*response.CashierResponseYearTotalSales) *model.APIResponseCashierYearlyTotalSales {
	return &model.APIResponseCashierYearlyTotalSales{
		Status:  status,
		Message: message,
		Data:    c.mapResponsesCashierYearlyTotalSale(data),
	}
}

func (c *cashierGraphqlMapper) mapResponseCashier(cashier *response.CashierResponse) *model.CashierResponse {
	return &model.CashierResponse{
		ID:         int32(cashier.ID),
		MerchantID: int32(cashier.ID),
		Name:       cashier.Name,
		CreatedAt:  &cashier.CreatedAt,
		UpdatedAt:  &cashier.UpdatedAt,
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashier(cashiers []*response.CashierResponse) []*model.CashierResponse {
	var responses []*model.CashierResponse

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashier(cashier))
	}

	return responses
}

func (c *cashierGraphqlMapper) mapResponseCashierDeleteAt(cashier *response.CashierResponseDeleteAt) *model.CashierResponseDeleteAt {
	return &model.CashierResponseDeleteAt{
		ID:         int32(cashier.ID),
		MerchantID: int32(cashier.ID),
		Name:       cashier.Name,
		CreatedAt:  &cashier.CreatedAt,
		UpdatedAt:  &cashier.UpdatedAt,
		DeletedAt:  cashier.DeletedAt,
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashierDeleteAt(cashiers []*response.CashierResponseDeleteAt) []*model.CashierResponseDeleteAt {
	var responses []*model.CashierResponseDeleteAt

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashierDeleteAt(cashier))
	}

	return responses
}

func (c *cashierGraphqlMapper) mapResponseCashierMonthlySale(cashier *response.CashierResponseMonthSales) *model.CashierResponseMonthSales {
	return &model.CashierResponseMonthSales{
		Month:       cashier.Month,
		CashierID:   int32(cashier.CashierID),
		CashierName: cashier.CashierName,
		OrderCount:  int32(cashier.OrderCount),
		TotalSales:  int32(cashier.TotalSales),
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashierMonthlySale(cashiers []*response.CashierResponseMonthSales) []*model.CashierResponseMonthSales {
	var responses []*model.CashierResponseMonthSales

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashierMonthlySale(cashier))
	}

	return responses
}

func (c *cashierGraphqlMapper) mapResponseCashierYearlySale(cashier *response.CashierResponseYearSales) *model.CashierResponseYearSales {
	return &model.CashierResponseYearSales{
		Year:        cashier.Year,
		CashierID:   int32(cashier.CashierID),
		CashierName: cashier.CashierName,
		OrderCount:  int32(cashier.OrderCount),
		TotalSales:  int32(cashier.TotalSales),
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashierYearlySale(cashiers []*response.CashierResponseYearSales) []*model.CashierResponseYearSales {
	var responses []*model.CashierResponseYearSales

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashierYearlySale(cashier))
	}

	return responses
}

func (c *cashierGraphqlMapper) mapResponseCashierMonthlyTotalSale(cashier *response.CashierResponseMonthTotalSales) *model.CashierResponseMonthTotalSales {
	return &model.CashierResponseMonthTotalSales{
		Year:       cashier.Year,
		Month:      cashier.Month,
		TotalSales: int32(cashier.TotalSales),
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashierMonthlyTotalSale(cashiers []*response.CashierResponseMonthTotalSales) []*model.CashierResponseMonthTotalSales {
	var responses []*model.CashierResponseMonthTotalSales

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashierMonthlyTotalSale(cashier))
	}

	return responses
}

func (c *cashierGraphqlMapper) mapResponseCashierYearlyTotalSale(cashier *response.CashierResponseYearTotalSales) *model.CashierResponseYearTotalSales {
	return &model.CashierResponseYearTotalSales{
		Year:       cashier.Year,
		TotalSales: int32(cashier.TotalSales),
	}
}

func (c *cashierGraphqlMapper) mapResponsesCashierYearlyTotalSale(cashiers []*response.CashierResponseYearTotalSales) []*model.CashierResponseYearTotalSales {
	var responses []*model.CashierResponseYearTotalSales

	for _, cashier := range cashiers {
		responses = append(responses, c.mapResponseCashierYearlyTotalSale(cashier))
	}

	return responses
}
