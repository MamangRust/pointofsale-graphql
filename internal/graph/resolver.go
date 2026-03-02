package graph

import (
	errorstd "errors"
	"fmt"

	"github.com/MamangRust/pointofsalegraphql/internal/service"
	"github.com/MamangRust/pointofsalegraphql/pkg/errors"
	"github.com/MamangRust/pointofsalegraphql/pkg/logger"
	"github.com/MamangRust/pointofsalegraphql/pkg/upload_image"
	"github.com/go-playground/validator/v10"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	AuthGraphql        AuthHandleGraphql
	RoleGraphql        RoleHandleGraphql
	UserGraphql        UserHandleGraphql
	MerchantGraphql    MerchantHandleGraphql
	CategoryGraphql    CategoryHandleGraphql
	CashierGraphql     CashierHandleGraphql
	ProductGraphql     ProductHandleGraphql
	OrderGraphql       OrderHandleGraphql
	OrderItemGraphql   OrderItemHandleGraphql
	TransactionGraphql TransactionHandleGraphql
	ResolverHandle     *resolverHandler
}

func NewResolver(
	service *service.Service,
	imageUpload upload_image.ImageUploads,
	logger logger.LoggerInterface,
) *Resolver {
	resolverHandle := NewResolverHandler(logger)

	return &Resolver{
		AuthGraphql: AuthHandleGraphql{
			AuthService: service.Auth,
		},
		RoleGraphql: RoleHandleGraphql{
			RoleService: service.Role,
		},
		UserGraphql: UserHandleGraphql{
			UserService: service.User,
		},
		MerchantGraphql: MerchantHandleGraphql{
			MerchantService: service.Merchant,
		},
		CategoryGraphql: CategoryHandleGraphql{
			CategoryService: service.Category,
		},
		CashierGraphql: CashierHandleGraphql{
			CashierService: service.Cashier,
		},
		ProductGraphql: ProductHandleGraphql{
			ProductService: service.Product,
			ImageUpload:    imageUpload,
		},
		OrderGraphql: OrderHandleGraphql{
			OrderService: service.Order,
		},
		OrderItemGraphql: OrderItemHandleGraphql{
			OrderItemService: service.OrderItem,
		},
		TransactionGraphql: TransactionHandleGraphql{
			TransactionService: service.Transaction,
		},
		ResolverHandle: resolverHandle,
	}
}

type AuthHandleGraphql struct {
	AuthService service.AuthService
}

type RoleHandleGraphql struct {
	RoleService service.RoleService
}

type UserHandleGraphql struct {
	UserService service.UserService
}

type MerchantHandleGraphql struct {
	MerchantService service.MerchantService
}

type CashierHandleGraphql struct {
	CashierService service.CashierService
}

type CategoryHandleGraphql struct {
	CategoryService service.CategoryService
}

type ProductHandleGraphql struct {
	ProductService service.ProductService
	ImageUpload    upload_image.ImageUploads
}

type OrderHandleGraphql struct {
	OrderService service.OrderService
}

type OrderItemHandleGraphql struct {
	OrderItemService service.OrderItemService
}

type TransactionHandleGraphql struct {
	TransactionService service.TransactionService
}

func (h *Resolver) handleGraphQLError(err error, operation string) *errors.AppError {
	if err == nil {
		return nil
	}

	var appErr *errors.AppError
	if errorstd.As(err, &appErr) {
		return appErr
	}

	return errors.NewInternalError(err).WithMessage("Failed to " + operation)
}

func (h *Resolver) parseValidationErrors(err error) []errors.ValidationError {
	var validationErrs []errors.ValidationError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			validationErrs = append(validationErrs, errors.ValidationError{
				Field:   fe.Field(),
				Message: h.getValidationMessage(fe),
			})
		}
		return validationErrs
	}

	return []errors.ValidationError{
		{
			Field:   "general",
			Message: err.Error(),
		},
	}
}

func (h *Resolver) getValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("Must be at least %s", fe.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s", fe.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", fe.Param())
	default:
		return fmt.Sprintf("Validation failed on '%s' tag", fe.Tag())
	}
}
