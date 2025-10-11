package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type orderItemGraphqlMapper struct {
}

func NewOrderItemGraphqlMapper() *orderItemGraphqlMapper {
	return &orderItemGraphqlMapper{}
}

func (o *orderItemGraphqlMapper) ToGraphqlResponseOrderItem(status, message string, orderItem *response.OrderItemResponse) *model.APIResponseOrderItem {
	return &model.APIResponseOrderItem{
		Status:  status,
		Message: message,
		Data:    o.mapResponseOrderItem(orderItem),
	}
}

func (o *orderItemGraphqlMapper) ToGraphqlResponsesOrderItem(status, message string, orderItems []*response.OrderItemResponse) *model.APIResponsesOrderItem {
	return &model.APIResponsesOrderItem{
		Status:  status,
		Message: message,
		Data:    o.mapResponsesOrderItem(orderItems),
	}
}

func (o *orderItemGraphqlMapper) ToGrapqhlResponseOrderItemDelete(status, message string) *model.APIResponseOrderItemDelete {
	return &model.APIResponseOrderItemDelete{
		Status:  status,
		Message: message,
	}
}

func (o *orderItemGraphqlMapper) ToGrapqhlResponseOrderItemAll(status, message string) *model.APIResponseOrderItemAll {
	return &model.APIResponseOrderItemAll{
		Status:  status,
		Message: message,
	}
}

func (o *orderItemGraphqlMapper) ToGraphqlResponsePaginationOrderItem(status, message string, orderItems []*response.OrderItemResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderItem {
	return &model.APIResponsePaginationOrderItem{
		Status:     status,
		Message:    message,
		Data:       o.mapResponsesOrderItem(orderItems),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (o *orderItemGraphqlMapper) ToGraphqlResponsePaginationOrderItemDeleteAt(status, message string, orderItems []*response.OrderItemResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderItemDeleteAt {
	return &model.APIResponsePaginationOrderItemDeleteAt{
		Status:     status,
		Message:    message,
		Data:       o.mapResponsesOrderItemDeleteAt(orderItems),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (o *orderItemGraphqlMapper) mapResponseOrderItem(orderItem *response.OrderItemResponse) *model.OrderItemResponse {
	return &model.OrderItemResponse{
		ID:        int32(orderItem.ID),
		OrderID:   int32(orderItem.OrderID),
		ProductID: int32(orderItem.ProductID),
		Quantity:  int32(orderItem.Quantity),
		Price:     int32(orderItem.Price),
		CreatedAt: &orderItem.CreatedAt,
		UpdatedAt: &orderItem.UpdatedAt,
	}
}

func (o *orderItemGraphqlMapper) mapResponsesOrderItem(orderItems []*response.OrderItemResponse) []*model.OrderItemResponse {
	var responses []*model.OrderItemResponse

	for _, orderitem := range orderItems {
		responses = append(responses, o.mapResponseOrderItem(orderitem))
	}

	return responses
}

func (o *orderItemGraphqlMapper) mapResponseOrderItemDeleteAt(orderItem *response.OrderItemResponseDeleteAt) *model.OrderItemResponseDeleteAt {
	return &model.OrderItemResponseDeleteAt{
		ID:        int32(orderItem.ID),
		OrderID:   int32(orderItem.OrderID),
		ProductID: int32(orderItem.ProductID),
		Quantity:  int32(orderItem.Quantity),
		Price:     int32(orderItem.Price),
		CreatedAt: &orderItem.CreatedAt,
		UpdatedAt: &orderItem.UpdatedAt,
	}
}

func (o *orderItemGraphqlMapper) mapResponsesOrderItemDeleteAt(orderItems []*response.OrderItemResponseDeleteAt) []*model.OrderItemResponseDeleteAt {
	var responses []*model.OrderItemResponseDeleteAt

	for _, orderitem := range orderItems {
		responses = append(responses, o.mapResponseOrderItemDeleteAt(orderitem))
	}

	return responses
}
