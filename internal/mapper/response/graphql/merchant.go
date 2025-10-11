package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type merchantGraphqlMapper struct {
}

func NewMerchantGraphqlMapper() *merchantGraphqlMapper {
	return &merchantGraphqlMapper{}
}

func (m *merchantGraphqlMapper) ToGraphqlResponseMerchant(status, message string, merchant *response.MerchantResponse) *model.APIResponseMerchant {
	return &model.APIResponseMerchant{
		Status:  status,
		Message: message,
		Data:    m.mapResponseMerchant(merchant),
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponsesMerchant(status, message string, merchant []*response.MerchantResponse) *model.APIResponsesMerchant {
	return &model.APIResponsesMerchant{
		Status:  status,
		Message: message,
		Data:    m.mapResponsesMerchant(merchant),
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponseMerchantDeleteAt(status, message string, merchant *response.MerchantResponseDeleteAt) *model.APIResponseMerchantDeleteAt {
	return &model.APIResponseMerchantDeleteAt{
		Status:  status,
		Message: message,
		Data:    m.mapResponseMerchantDeleteAt(merchant),
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponseMerchantAll(status, message string) *model.APIResponseMerchantAll {
	return &model.APIResponseMerchantAll{
		Status:  status,
		Message: message,
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponseMerchantDelete(status, message string) *model.APIResponseMerchantDelete {
	return &model.APIResponseMerchantDelete{
		Status:  status,
		Message: message,
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponsePaginationMerchantDeleteAt(status, message string, merchants []*response.MerchantResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationMerchantDeleteAt {
	return &model.APIResponsePaginationMerchantDeleteAt{
		Status:     status,
		Message:    message,
		Data:       m.mapResponsesMerchantDeleteAt(merchants),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (m *merchantGraphqlMapper) ToGraphqlResponsePaginationMerchant(status, message string, merchants []*response.MerchantResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationMerchant {
	return &model.APIResponsePaginationMerchant{
		Status:     status,
		Message:    message,
		Data:       m.mapResponsesMerchant(merchants),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (m *merchantGraphqlMapper) mapResponseMerchant(merchant *response.MerchantResponse) *model.MerchantResponse {
	return &model.MerchantResponse{
		ID:           int32(merchant.ID),
		UserID:       int32(merchant.UserID),
		Name:         merchant.Name,
		Description:  &merchant.Description,
		Address:      &merchant.Address,
		ContactEmail: &merchant.ContactEmail,
		ContactPhone: &merchant.ContactPhone,
		Status:       &merchant.Status,
		CreatedAt:    &merchant.CreatedAt,
		UpdatedAt:    &merchant.UpdatedAt,
	}
}

func (m *merchantGraphqlMapper) mapResponsesMerchant(merchants []*response.MerchantResponse) []*model.MerchantResponse {
	var responses []*model.MerchantResponse

	for _, merchant := range merchants {
		responses = append(responses, m.mapResponseMerchant(merchant))
	}

	return responses
}

func (m *merchantGraphqlMapper) mapResponseMerchantDeleteAt(merchant *response.MerchantResponseDeleteAt) *model.MerchantResponseDeleteAt {
	return &model.MerchantResponseDeleteAt{
		ID:           int32(merchant.ID),
		UserID:       int32(merchant.UserID),
		Name:         merchant.Name,
		Description:  &merchant.Description,
		Address:      &merchant.Address,
		ContactEmail: &merchant.ContactEmail,
		ContactPhone: &merchant.ContactPhone,
		Status:       &merchant.Status,
		CreatedAt:    &merchant.CreatedAt,
		UpdatedAt:    &merchant.UpdatedAt,
		DeletedAt:    &merchant.DeletedAt,
	}
}

func (m *merchantGraphqlMapper) mapResponsesMerchantDeleteAt(merchants []*response.MerchantResponseDeleteAt) []*model.MerchantResponseDeleteAt {
	var responses []*model.MerchantResponseDeleteAt

	for _, merchant := range merchants {
		responses = append(responses, m.mapResponseMerchantDeleteAt(merchant))
	}

	return responses
}
