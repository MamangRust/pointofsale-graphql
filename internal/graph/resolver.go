package graph

import (
	"github.com/MamangRust/pointofsalegraphql/internal/mapper/response/graphql"
	"github.com/MamangRust/pointofsalegraphql/internal/service"
	"github.com/MamangRust/pointofsalegraphql/pkg/upload_image"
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
}

func NewResolver(
	authService service.AuthService,
	roleService service.RoleService,
	userService service.UserService,
	merchantService service.MerchantService,
	categoryService service.CategoryService,
	cashierService service.CashierService,
	productService service.ProductService,
	orderService service.OrderService,
	orderItemService service.OrderItemService,
	transactionService service.TransactionService,
	mapper *graphql.GraphqlMapper,
	imageUpload upload_image.ImageUploads,
) *Resolver {
	return &Resolver{
		AuthGraphql: AuthHandleGraphql{
			AuthService: authService,
			Mapping:     mapper.AuthGraphqlMapper,
		},
		RoleGraphql: RoleHandleGraphql{
			RoleService: roleService,
			Mapping:     mapper.RoleGraphqlMapper,
		},
		UserGraphql: UserHandleGraphql{
			UserService: userService,
			Mapping:     mapper.UserGraphqlMapper,
		},
		MerchantGraphql: MerchantHandleGraphql{
			MerchantService: merchantService,
			Mapping:         mapper.MerchantGraphqlMapper,
		},
		CategoryGraphql: CategoryHandleGraphql{
			CategoryService: categoryService,
			Mapping:         mapper.CategoryGraphqlMapper,
		},
		CashierGraphql: CashierHandleGraphql{
			CashierService: cashierService,
			Mapping:        mapper.CashierGraphqlMapper,
		},
		ProductGraphql: ProductHandleGraphql{
			ProductService: productService,
			Mapping:        mapper.ProductGraphqlMapper,
			ImageUpload:    imageUpload,
		},
		OrderGraphql: OrderHandleGraphql{
			OrderService: orderService,
			Mapping:      mapper.OrderGraphqlMapper,
		},
		OrderItemGraphql: OrderItemHandleGraphql{
			OrderItemService: orderItemService,
			Mapping:          mapper.OrderItemGraphqlMapper,
		},
		TransactionGraphql: TransactionHandleGraphql{
			TransactionService: transactionService,
			Mapping:            mapper.TransactionGraphqlMapper,
		},
	}
}

type AuthHandleGraphql struct {
	AuthService service.AuthService
	Mapping     graphql.AuthGraphqlMapper
}

type RoleHandleGraphql struct {
	RoleService service.RoleService
	Mapping     graphql.RoleGraphqlMapper
}

type UserHandleGraphql struct {
	UserService service.UserService
	Mapping     graphql.UserGraphqlMapper
}

type MerchantHandleGraphql struct {
	MerchantService service.MerchantService
	Mapping         graphql.MerchantGraphqlMapper
}

type CashierHandleGraphql struct {
	CashierService service.CashierService
	Mapping        graphql.CashierGraphqlMapper
}

type CategoryHandleGraphql struct {
	CategoryService service.CategoryService
	Mapping         graphql.CategoryGraphqlMapper
}

type ProductHandleGraphql struct {
	ProductService service.ProductService
	Mapping        graphql.ProductGraphqlMapper
	ImageUpload    upload_image.ImageUploads
}

type OrderHandleGraphql struct {
	OrderService service.OrderService
	Mapping      graphql.OrderGraphqlMapper
}

type OrderItemHandleGraphql struct {
	OrderItemService service.OrderItemService
	Mapping          graphql.OrderItemGraphqlMapper
}

type TransactionHandleGraphql struct {
	TransactionService service.TransactionService
	Mapping            graphql.TransactionGraphqlMapper
}
