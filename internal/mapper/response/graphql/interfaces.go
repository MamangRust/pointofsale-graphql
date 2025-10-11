package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type AuthGraphqlMapper interface {
	ToGraphqlResponseLogin(status, message string, response *response.TokenResponse) *model.APIResponseLogin
	ToGraphqlResponseRegister(status, message string, response *response.UserResponse) *model.APIResponseRegister
	ToGraphqlResponseRefreshToken(status, message string, response *response.TokenResponse) *model.APIResponseRefreshToken
	ToGraphqlResponseGetMe(status, message string, response *response.UserResponse) *model.APIResponseGetMe
}

type UserGraphqlMapper interface {
	ToGraphqlResponseUser(status, message string, user *response.UserResponse) *model.APIResponseUserResponse
	ToGraphqlResponseUserDeleteAt(status, message string, user *response.UserResponseDeleteAt) *model.APIResponseUserResponseDeleteAt
	ToGraphqlResponseUsers(status, message string, user []*response.UserResponse) *model.APIResponsesUser
	ToGraphqlResponseUserDelete(status, message string) *model.APIResponseUserDelete
	ToGraphqlResponseUserAll(status, message string) *model.APIResponseUserAll
	ToGraphqlResponsePaginationUser(status, message string, user []*response.UserResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationUser
	ToGraphqlResponsePaginationUserDeleteAt(status, message string, user []*response.UserResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationUserDeleteAt
}

type RoleGraphqlMapper interface {
	ToGraphqlResponseRole(status, message string, role *response.RoleResponse) *model.APIResponseRole
	ToGraphqlResponseRoleDeleteAt(status, message string, role *response.RoleResponseDeleteAt) *model.APIResponseRoleDeleteAt
	ToGraphqlResponsesRole(status, message string, role []*response.RoleResponse) *model.APIResponsesRole
	ToGraphqlResponseDelete(status, message string) *model.APIResponseRoleDelete
	ToGraphqlResponseAll(status, message string) *model.APIResponseRoleAll
	ToGraphqlResponsePaginationRole(status, message string, role []*response.RoleResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationRole
	ToGraphqlResponsePaginationRoleDeleteAt(status, message string, role []*response.RoleResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationRoleDeleteAt
}

type CashierGraphqlMapper interface {
	ToGraphqlResponseCashier(status, message string, response *response.CashierResponse) *model.APIResponseCashier
	ToGraphqlResponsesCashier(status, message string, response []*response.CashierResponse) *model.APIResponsesCashier
	ToGraphqlResponseCashierDeleteAt(status, message string, response *response.CashierResponseDeleteAt) *model.APIResponseCashierDeleteAt
	ToGraphqlResponseCashierDelete(status, message string) *model.APIResponseCashierDelete
	ToGraphqlResponseCashierAll(status, message string) *model.APIResponseCashierAll
	ToGraphqlResponsePaginationCashier(status, message string, data []*response.CashierResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationCashier
	ToGraphqlResponsePaginationCashierDeleteAt(status, message string, data []*response.CashierResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationCashierDeleteAt
	ToGraphqlResponseMonthlySales(status, message string, data []*response.CashierResponseMonthSales) *model.APIResponseCashierMonthSales
	ToGraphqlResponseYearlySales(status, message string, data []*response.CashierResponseYearSales) *model.APIResponseCashierYearSales
	ToGraphqlResponseMonthlyTotalSales(status, message string, data []*response.CashierResponseMonthTotalSales) *model.APIResponseCashierMonthlyTotalSales
	ToGraphqlResponseYearlyTotalSales(status, message string, data []*response.CashierResponseYearTotalSales) *model.APIResponseCashierYearlyTotalSales
}

type CategoryGraphqlMapper interface {
	ToGraphqlResponseCategory(status, message string, category *response.CategoryResponse) *model.APIResponseCategory
	ToGraphqlResponseCategoryDeleteAt(status, message string, category *response.CategoryResponseDeleteAt) *model.APIResponseCategoryDeleteAt
	ToGraphqlResponsesCategory(status, message string, category []*response.CategoryResponse) *model.APIResponsesCategory
	ToGraphqlResponseCategoryDelete(status, message string) *model.APIResponseCategoryDelete
	ToGraphqlResponseCategoryAll(status, message string) *model.APIResponseCategoryAll
	ToGraphqlResponsePaginationCategory(status, message string, categories []*response.CategoryResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationCategory
	ToGraphqlResponsePaginationCategoryDeleteAt(status, message string, categories []*response.CategoryResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationCategoryDeleteAt
	ToGraphqlResponseCategoryMonthlyPrice(status, message string, categories []*response.CategoryMonthPriceResponse) *model.APIResponseCategoryMonthPrice
	ToGraphqlResponseCategoryYearlyPrice(status, message string, categories []*response.CategoryYearPriceResponse) *model.APIResponseCategoryYearPrice
	ToGraphqlResponseCategoryMonthlyTotalPrice(status, message string, categories []*response.CategoriesMonthlyTotalPriceResponse) *model.APIResponseCategoryMonthlyTotalPrice
	ToGraphqlResponseCategoryYearlyTotalPrice(status, message string, categories []*response.CategoriesYearlyTotalPriceResponse) *model.APIResponseCategoryYearlyTotalPrice
}

type MerchantGraphqlMapper interface {
	ToGraphqlResponseMerchant(status, message string, merchant *response.MerchantResponse) *model.APIResponseMerchant
	ToGraphqlResponsesMerchant(status, message string, merchant []*response.MerchantResponse) *model.APIResponsesMerchant
	ToGraphqlResponseMerchantDeleteAt(status, message string, merchant *response.MerchantResponseDeleteAt) *model.APIResponseMerchantDeleteAt
	ToGraphqlResponseMerchantAll(status, message string) *model.APIResponseMerchantAll
	ToGraphqlResponseMerchantDelete(status, message string) *model.APIResponseMerchantDelete
	ToGraphqlResponsePaginationMerchantDeleteAt(status, message string, merchants []*response.MerchantResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationMerchantDeleteAt
	ToGraphqlResponsePaginationMerchant(status, message string, merchants []*response.MerchantResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationMerchant
}

type OrderItemGraphqlMapper interface {
	ToGraphqlResponseOrderItem(status, message string, orderItem *response.OrderItemResponse) *model.APIResponseOrderItem
	ToGraphqlResponsesOrderItem(status, message string, orderItems []*response.OrderItemResponse) *model.APIResponsesOrderItem
	ToGrapqhlResponseOrderItemDelete(status, message string) *model.APIResponseOrderItemDelete
	ToGrapqhlResponseOrderItemAll(status, message string) *model.APIResponseOrderItemAll
	ToGraphqlResponsePaginationOrderItem(status, message string, orderItems []*response.OrderItemResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderItem
	ToGraphqlResponsePaginationOrderItemDeleteAt(status, message string, orderItems []*response.OrderItemResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderItemDeleteAt
}

type OrderGraphqlMapper interface {
	ToGraphqlResponseOrder(status, message string, order *response.OrderResponse) *model.APIResponseOrder
	ToGraphqlResponsesOrder(status, message string, orders []*response.OrderResponse) *model.APIResponsesOrder
	ToGraphqlResponseOrderDeleteAt(status, message string, order *response.OrderResponseDeleteAt) *model.APIResponseOrderDeleteAt
	ToGraphqlResponseOrderDelete(status, message string) *model.APIResponseOrderDelete
	ToGraphqlResponseOrderAll(status, message string) *model.APIResponseOrderAll
	ToGraphqlResponsePaginationOrder(status, message string, orders []*response.OrderResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationOrder
	ToGraphqlResponsePaginationOrderDeleteAt(status, message string, orders []*response.OrderResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationOrderDeleteAt
	ToGraphqlResponseMonthlyRevenue(status, message string, rows []*response.OrderMonthlyResponse) *model.APIResponseOrderMonthly
	ToGraphqlResponseYearlyRevenue(status, message string, rows []*response.OrderYearlyResponse) *model.APIResponseOrderYearly
	ToGraphqlResponseMonthlyTotalRevenue(status, message string, rows []*response.OrderMonthlyTotalRevenueResponse) *model.APIResponseOrderMonthlyTotalRevenue
	ToGraphqlResponseYearlyTotalRevenue(status, message string, rows []*response.OrderYearlyTotalRevenueResponse) *model.APIResponseOrderYearlyTotalRevenue
}

type ProductGraphqlMapper interface {
	ToGraphqlResponseProduct(status, message string, product *response.ProductResponse) *model.APIResponseProduct
	ToGraphqlResponsesProduct(status, message string, products []*response.ProductResponse) *model.APIResponsesProduct
	ToGraphqlResponseProductDeleteAt(status, message string, product *response.ProductResponseDeleteAt) *model.APIResponseProductDeleteAt
	ToGraphqlResponseProductDelete(status, message string) *model.APIResponseProductDelete
	ToGraphqlResponseProductAll(status, message string) *model.APIResponseProductAll
	ToGraphqlResponsePaginationProduct(status, message string, products []*response.ProductResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationProduct
	ToGraphqlResponsePaginationProductDeleteAt(status, message string, products []*response.ProductResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationProductDeleteAt
}

type TransactionGraphqlMapper interface {
	ToGraphqlResponseTransaction(status, message string, trans *response.TransactionResponse) *model.APIResponseTransaction
	ToGraphqlResponsesTransaction(status, message string, transList []*response.TransactionResponse) *model.APIResponsesTransaction
	ToGraphqlResponseTransactionDeleteAt(status, message string, trans *response.TransactionResponseDeleteAt) *model.APIResponseTransactionDeleteAt
	ToGraphqlResponseTransactionDelete(status, message string) *model.APIResponseTransactionDelete
	ToGraphqlResponseTransactionAll(status, message string) *model.APIResponseTransactionAll
	ToGraphqlResponsePaginationTransaction(status, message string, transactions []*response.TransactionResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationTransaction
	ToGraphqlResponsePaginationTransactionDeleteAt(status, message string, transactions []*response.TransactionResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationTransactionDeleteAt
	ToGraphqlResponseMonthAmountSuccess(status, message string, rows []*response.TransactionMonthlyAmountSuccessResponse) *model.APIResponseTransactionMonthAmountSuccess
	ToGraphqlResponseYearAmountSuccess(status, message string, rows []*response.TransactionYearlyAmountSuccessResponse) *model.APIResponseTransactionYearAmountSuccess
	ToGraphqlResponseMonthAmountFailed(status, message string, rows []*response.TransactionMonthlyAmountFailedResponse) *model.APIResponseTransactionMonthAmountFailed
	ToGraphqlResponseYearAmountFailed(status, message string, rows []*response.TransactionYearlyAmountFailedResponse) *model.APIResponseTransactionYearAmountFailed
	ToGraphqlResponseMonthMethod(status, message string, rows []*response.TransactionMonthlyMethodResponse) *model.APIResponseTransactionMonthPaymentMethod
	ToGraphqlResponseYearMethod(status, message string, rows []*response.TransactionYearlyMethodResponse) *model.APIResponseTransactionYearPaymentMethod
}
