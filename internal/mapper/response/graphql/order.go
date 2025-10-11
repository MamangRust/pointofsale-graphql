package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type orderGraphqlMapper struct{}

func NewOrderGraphqlMapper() *orderGraphqlMapper {
	return &orderGraphqlMapper{}
}

func (o *orderGraphqlMapper) ToGraphqlResponseOrder(status, message string, order *response.OrderResponse) *model.APIResponseOrder {
	return &model.APIResponseOrder{
		Status:  status,
		Message: message,
		Data:    o.mapResponseOrder(order),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponsesOrder(status, message string, orders []*response.OrderResponse) *model.APIResponsesOrder {
	return &model.APIResponsesOrder{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrder(orders),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseOrderDeleteAt(status, message string, order *response.OrderResponseDeleteAt) *model.APIResponseOrderDeleteAt {
	return &model.APIResponseOrderDeleteAt{
		Status:  status,
		Message: message,
		Data:    o.mapResponseOrderDeleteAt(order),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseOrderDelete(status, message string) *model.APIResponseOrderDelete {
	return &model.APIResponseOrderDelete{
		Status:  status,
		Message: message,
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseOrderAll(status, message string) *model.APIResponseOrderAll {
	return &model.APIResponseOrderAll{
		Status:  status,
		Message: message,
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponsePaginationOrder(status, message string, orders []*response.OrderResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationOrder {
	return &model.APIResponsePaginationOrder{
		Status:     status,
		Message:    message,
		Data:       o.mapResponsesOrder(orders),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponsePaginationOrderDeleteAt(status, message string, orders []*response.OrderResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderDeleteAt {
	return &model.APIResponsePaginationOrderDeleteAt{
		Status:     status,
		Message:    message,
		Data:       o.mapResponsesOrderDeleteAt(orders),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseMonthlyRevenue(status, message string, rows []*response.OrderMonthlyResponse) *model.APIResponseOrderMonthly {
	return &model.APIResponseOrderMonthly{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrderMonthlyPrice(rows),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseYearlyRevenue(status, message string, rows []*response.OrderYearlyResponse) *model.APIResponseOrderYearly {
	return &model.APIResponseOrderYearly{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrderYearlyPrice(rows),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseMonthlyTotalRevenue(status, message string, rows []*response.OrderMonthlyTotalRevenueResponse) *model.APIResponseOrderMonthlyTotalRevenue {
	return &model.APIResponseOrderMonthlyTotalRevenue{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrderMonthlyTotalRevenue(rows),
	}
}

func (o *orderGraphqlMapper) ToGraphqlResponseYearlyTotalRevenue(status, message string, rows []*response.OrderYearlyTotalRevenueResponse) *model.APIResponseOrderYearlyTotalRevenue {
	return &model.APIResponseOrderYearlyTotalRevenue{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrderYearlyTotalRevenue(rows),
	}
}

func (o *orderGraphqlMapper) mapResponseOrder(order *response.OrderResponse) *model.OrderResponse {
	return &model.OrderResponse{
		ID:         int32(order.ID),
		MerchantID: int32(order.MerchantID),
		CashierID:  int32(order.CashierID),
		TotalPrice: int32(order.TotalPrice),
		CreatedAt:  &order.CreatedAt,
		UpdatedAt:  &order.UpdatedAt,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrder(orders []*response.OrderResponse) []*model.OrderResponse {
	var responses []*model.OrderResponse

	for _, order := range orders {
		responses = append(responses, o.mapResponseOrder(order))
	}

	return responses
}

func (o *orderGraphqlMapper) mapResponseOrderDeleteAt(order *response.OrderResponseDeleteAt) *model.OrderResponseDeleteAt {
	return &model.OrderResponseDeleteAt{
		ID:         int32(order.ID),
		MerchantID: int32(order.MerchantID),
		CashierID:  int32(order.CashierID),
		TotalPrice: int32(order.TotalPrice),
		CreatedAt:  &order.CreatedAt,
		UpdatedAt:  &order.UpdatedAt,
		DeletedAt:  order.DeleteAt,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrderDeleteAt(orders []*response.OrderResponseDeleteAt) []*model.OrderResponseDeleteAt {
	var responses []*model.OrderResponseDeleteAt

	for _, order := range orders {
		responses = append(responses, o.mapResponseOrderDeleteAt(order))
	}

	return responses
}

func (o *orderGraphqlMapper) mapResponseOrderMonthlyPrice(order *response.OrderMonthlyResponse) *model.OrderMonthlyResponse {
	orderCount := int32(order.OrderCount)
	totalRevenue := int32(order.TotalRevenue)
	totalItemSold := int32(order.TotalItemsSold)

	return &model.OrderMonthlyResponse{
		Month:          &order.Month,
		OrderCount:     &orderCount,
		TotalRevenue:   &totalRevenue,
		TotalItemsSold: &totalItemSold,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrderMonthlyPrice(orders []*response.OrderMonthlyResponse) []*model.OrderMonthlyResponse {
	var responses []*model.OrderMonthlyResponse

	for _, order := range orders {
		responses = append(responses, o.mapResponseOrderMonthlyPrice(order))
	}

	return responses
}

func (o *orderGraphqlMapper) mapResponseOrderYearlyPrice(order *response.OrderYearlyResponse) *model.OrderYearlyResponse {
	orderCount := int32(order.OrderCount)
	totalRevenue := int32(order.TotalRevenue)
	totalItemSold := int32(order.TotalItemsSold)
	activeCashiers := int32(order.ActiveCashiers)
	uniqueProductsSold := int32(order.UniqueProductsSold)

	return &model.OrderYearlyResponse{
		Year:               &order.Year,
		OrderCount:         &orderCount,
		TotalRevenue:       &totalRevenue,
		TotalItemsSold:     &totalItemSold,
		ActiveCashiers:     &activeCashiers,
		UniqueProductsSold: &uniqueProductsSold,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrderYearlyPrice(orders []*response.OrderYearlyResponse) []*model.OrderYearlyResponse {
	var responses []*model.OrderYearlyResponse
	for _, order := range orders {
		responses = append(responses, o.mapResponseOrderYearlyPrice(order))
	}
	return responses
}

func (o *orderGraphqlMapper) mapResponseOrderMonthlyTotalRevenue(c *response.OrderMonthlyTotalRevenueResponse) *model.OrderMonthlyTotalRevenue {
	totalRevenue := int32(c.TotalRevenue)
	totalItemsSold := int32(c.TotalItemsSold)

	return &model.OrderMonthlyTotalRevenue{
		Year:           &c.Year,
		Month:          &c.Month,
		TotalRevenue:   &totalRevenue,
		TotalItemsSold: &totalItemsSold,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrderMonthlyTotalRevenue(c []*response.OrderMonthlyTotalRevenueResponse) []*model.OrderMonthlyTotalRevenue {
	var responses []*model.OrderMonthlyTotalRevenue
	for _, row := range c {
		responses = append(responses, o.mapResponseOrderMonthlyTotalRevenue(row))
	}
	return responses
}

func (o *orderGraphqlMapper) mapResponseOrderYearlyTotalRevenue(c *response.OrderYearlyTotalRevenueResponse) *model.OrderYearlyTotalRevenue {
	totalRevenue := int32(c.TotalRevenue)

	return &model.OrderYearlyTotalRevenue{
		Year:         &c.Year,
		TotalRevenue: &totalRevenue,
	}
}

func (o *orderGraphqlMapper) mapResponsesOrderYearlyTotalRevenue(c []*response.OrderYearlyTotalRevenueResponse) []*model.OrderYearlyTotalRevenue {
	var responses []*model.OrderYearlyTotalRevenue
	for _, row := range c {
		responses = append(responses, o.mapResponseOrderYearlyTotalRevenue(row))
	}
	return responses
}
