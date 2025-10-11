package graphql

import (
	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
)

type transactionGraphqlMapper struct {
}

func NewTransactionGraphqlMapper() *transactionGraphqlMapper {
	return &transactionGraphqlMapper{}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseTransaction(status, message string, trans *response.TransactionResponse) *model.APIResponseTransaction {
	return &model.APIResponseTransaction{
		Status:  status,
		Message: message,
		Data:    t.mapResponseTransaction(trans),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponsesTransaction(status, message string, transList []*response.TransactionResponse) *model.APIResponsesTransaction {
	return &model.APIResponsesTransaction{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransaction(transList),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseTransactionDeleteAt(status, message string, trans *response.TransactionResponseDeleteAt) *model.APIResponseTransactionDeleteAt {
	return &model.APIResponseTransactionDeleteAt{
		Status:  status,
		Message: message,
		Data:    t.mapResponseTransactionDeleteAt(trans),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseTransactionDelete(status, message string) *model.APIResponseTransactionDelete {
	return &model.APIResponseTransactionDelete{
		Status:  status,
		Message: message,
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseTransactionAll(status, message string) *model.APIResponseTransactionAll {
	return &model.APIResponseTransactionAll{
		Status:  status,
		Message: message,
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponsePaginationTransaction(status, message string, transactions []*response.TransactionResponse, pagination *response.PaginationMeta) *model.APIResponsePaginationTransaction {
	return &model.APIResponsePaginationTransaction{
		Status:     status,
		Message:    message,
		Data:       t.mapResponsesTransaction(transactions),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponsePaginationTransactionDeleteAt(status, message string, transactions []*response.TransactionResponseDeleteAt, pagination *response.PaginationMeta) *model.APIResponsePaginationTransactionDeleteAt {
	return &model.APIResponsePaginationTransactionDeleteAt{
		Status:     status,
		Message:    message,
		Data:       t.mapResponsesTransactionDeleteAt(transactions),
		Pagination: mapPaginationMeta(pagination),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseMonthAmountSuccess(status, message string, rows []*response.TransactionMonthlyAmountSuccessResponse) *model.APIResponseTransactionMonthAmountSuccess {
	return &model.APIResponseTransactionMonthAmountSuccess{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionMonthlyAmountSuccess(rows),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseYearAmountSuccess(status, message string, rows []*response.TransactionYearlyAmountSuccessResponse) *model.APIResponseTransactionYearAmountSuccess {
	return &model.APIResponseTransactionYearAmountSuccess{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionYearlyAmountSuccess(rows),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseMonthAmountFailed(status, message string, rows []*response.TransactionMonthlyAmountFailedResponse) *model.APIResponseTransactionMonthAmountFailed {
	return &model.APIResponseTransactionMonthAmountFailed{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionMonthlyAmountFailed(rows),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseYearAmountFailed(status, message string, rows []*response.TransactionYearlyAmountFailedResponse) *model.APIResponseTransactionYearAmountFailed {
	return &model.APIResponseTransactionYearAmountFailed{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionYearlyAmountFailed(rows),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseMonthMethod(status, message string, rows []*response.TransactionMonthlyMethodResponse) *model.APIResponseTransactionMonthPaymentMethod {
	return &model.APIResponseTransactionMonthPaymentMethod{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionMonthlyMethod(rows),
	}
}

func (t *transactionGraphqlMapper) ToGraphqlResponseYearMethod(status, message string, rows []*response.TransactionYearlyMethodResponse) *model.APIResponseTransactionYearPaymentMethod {
	return &model.APIResponseTransactionYearPaymentMethod{
		Status:  status,
		Message: message,
		Data:    t.mapResponsesTransactionYearlyMethod(rows),
	}
}

func (t *transactionGraphqlMapper) mapResponseTransaction(transaction *response.TransactionResponse) *model.TransactionResponse {
	id := int32(transaction.ID)
	orderID := int32(transaction.OrderID)
	merchantID := int32(transaction.MerchantID)
	amount := int32(transaction.Amount)
	changeAmount := int32(transaction.ChangeAmount)

	return &model.TransactionResponse{
		ID:            id,
		OrderID:       orderID,
		MerchantID:    merchantID,
		PaymentMethod: transaction.PaymentMethod,
		Amount:        amount,
		ChangeAmount:  &changeAmount,
		PaymentStatus: transaction.PaymentStatus,
		CreatedAt:     transaction.CreatedAt,
		UpdatedAt:     transaction.UpdatedAt,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransaction(transactions []*response.TransactionResponse) []*model.TransactionResponse {
	var mapped []*model.TransactionResponse
	for _, tx := range transactions {
		mapped = append(mapped, t.mapResponseTransaction(tx))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionDeleteAt(transaction *response.TransactionResponseDeleteAt) *model.TransactionResponseDeleteAt {
	id := int32(transaction.ID)
	orderID := int32(transaction.OrderID)
	merchantID := int32(transaction.MerchantID)
	amount := int32(transaction.Amount)
	changeAmount := int32(transaction.ChangeAmount)

	var deletedAt *string
	if transaction.DeletedAt != nil {
		deletedAt = transaction.DeletedAt
	}

	return &model.TransactionResponseDeleteAt{
		ID:            id,
		OrderID:       orderID,
		MerchantID:    merchantID,
		PaymentMethod: transaction.PaymentMethod,
		Amount:        amount,
		ChangeAmount:  &changeAmount,
		PaymentStatus: transaction.PaymentStatus,
		CreatedAt:     transaction.CreatedAt,
		UpdatedAt:     transaction.UpdatedAt,
		DeletedAt:     deletedAt,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionDeleteAt(transactions []*response.TransactionResponseDeleteAt) []*model.TransactionResponseDeleteAt {
	var mapped []*model.TransactionResponseDeleteAt
	for _, tx := range transactions {
		mapped = append(mapped, t.mapResponseTransactionDeleteAt(tx))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionMonthAmountSuccess(row *response.TransactionMonthlyAmountSuccessResponse) *model.TransactionMonthlyAmountSuccess {
	totalSuccess := int32(row.TotalSuccess)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionMonthlyAmountSuccess{
		Year:         row.Year,
		Month:        row.Month,
		TotalSuccess: totalSuccess,
		TotalAmount:  totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionMonthlyAmountSuccess(rows []*response.TransactionMonthlyAmountSuccessResponse) []*model.TransactionMonthlyAmountSuccess {
	var mapped []*model.TransactionMonthlyAmountSuccess
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionMonthAmountSuccess(row))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionYearAmountSuccess(row *response.TransactionYearlyAmountSuccessResponse) *model.TransactionYearlyAmountSuccess {
	totalSuccess := int32(row.TotalSuccess)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionYearlyAmountSuccess{
		Year:         row.Year,
		TotalSuccess: totalSuccess,
		TotalAmount:  totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionYearlyAmountSuccess(rows []*response.TransactionYearlyAmountSuccessResponse) []*model.TransactionYearlyAmountSuccess {
	var mapped []*model.TransactionYearlyAmountSuccess
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionYearAmountSuccess(row))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionMonthAmountFailed(row *response.TransactionMonthlyAmountFailedResponse) *model.TransactionMonthlyAmountFailed {
	totalFailed := int32(row.TotalFailed)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionMonthlyAmountFailed{
		Year:        row.Year,
		Month:       row.Month,
		TotalFailed: totalFailed,
		TotalAmount: totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionMonthlyAmountFailed(rows []*response.TransactionMonthlyAmountFailedResponse) []*model.TransactionMonthlyAmountFailed {
	var mapped []*model.TransactionMonthlyAmountFailed
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionMonthAmountFailed(row))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionYearAmountFailed(row *response.TransactionYearlyAmountFailedResponse) *model.TransactionYearlyAmountFailed {
	totalFailed := int32(row.TotalFailed)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionYearlyAmountFailed{
		Year:        row.Year,
		TotalFailed: totalFailed,
		TotalAmount: totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionYearlyAmountFailed(rows []*response.TransactionYearlyAmountFailedResponse) []*model.TransactionYearlyAmountFailed {
	var mapped []*model.TransactionYearlyAmountFailed
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionYearAmountFailed(row))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionMonthMethod(row *response.TransactionMonthlyMethodResponse) *model.TransactionMonthlyMethod {
	totalTransactions := int32(row.TotalTransactions)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionMonthlyMethod{
		Month:             row.Month,
		PaymentMethod:     row.PaymentMethod,
		TotalTransactions: totalTransactions,
		TotalAmount:       totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionMonthlyMethod(rows []*response.TransactionMonthlyMethodResponse) []*model.TransactionMonthlyMethod {
	var mapped []*model.TransactionMonthlyMethod
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionMonthMethod(row))
	}
	return mapped
}

func (t *transactionGraphqlMapper) mapResponseTransactionYearMethod(row *response.TransactionYearlyMethodResponse) *model.TransactionYearlyMethod {
	totalTransactions := int32(row.TotalTransactions)
	totalAmount := int32(row.TotalAmount)

	return &model.TransactionYearlyMethod{
		Year:              row.Year,
		PaymentMethod:     row.PaymentMethod,
		TotalTransactions: totalTransactions,
		TotalAmount:       totalAmount,
	}
}

func (t *transactionGraphqlMapper) mapResponsesTransactionYearlyMethod(rows []*response.TransactionYearlyMethodResponse) []*model.TransactionYearlyMethod {
	var mapped []*model.TransactionYearlyMethod
	for _, row := range rows {
		mapped = append(mapped, t.mapResponseTransactionYearMethod(row))
	}
	return mapped
}
