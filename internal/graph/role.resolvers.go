package graph

import (
	"context"
	"math"

	"github.com/MamangRust/pointofsalegraphql/internal/domain/requests"
	"github.com/MamangRust/pointofsalegraphql/internal/graph/model"
	"github.com/MamangRust/pointofsalegraphql/pkg/errors"
)

// CreateRole is the resolver for the createRole field.
func (r *mutationResolver) CreateRole(ctx context.Context, input model.CreateRoleInput) (*model.APIResponseRole, error) {
	return ResolverHandle(r.ResolverHandle, "CreateRole", ctx, func(ctx context.Context) (*model.APIResponseRole, error) {
		req := &requests.CreateRoleRequest{
			Name: input.Name,
		}
		if err := req.Validate(); err != nil {
			validations := r.parseValidationErrors(err)
			return nil, errors.NewValidationError(validations)
		}

		role, err := r.RoleGraphql.RoleService.CreateRole(ctx, req)
		if err != nil {
			return nil, r.handleGraphQLError(err, "CreateRole")
		}

		roleData := &model.RoleResponse{
			ID:        int32(role.RoleID),
			Name:      role.RoleName,
			CreatedAt: role.CreatedAt.Time.String(),
			UpdatedAt: role.UpdatedAt.Time.String(),
		}

		res := &model.APIResponseRole{
			Status:  "success",
			Message: "Successfully created role",
			Data:    roleData,
		}

		return res, nil
	})
}

// UpdateRole is the resolver for the updateRole field.
func (r *mutationResolver) UpdateRole(ctx context.Context, input model.UpdateRoleInput) (*model.APIResponseRole, error) {
	return ResolverHandle(r.ResolverHandle, "UpdateRole", ctx, func(ctx context.Context) (*model.APIResponseRole, error) {
		roleID := int(input.ID)
		if roleID == 0 {
			return nil, errors.NewBadRequestError("valid Role ID is required")
		}

		req := &requests.UpdateRoleRequest{
			ID:   &roleID,
			Name: input.Name,
		}
		if err := req.Validate(); err != nil {
			validations := r.parseValidationErrors(err)
			return nil, errors.NewValidationError(validations)
		}

		role, err := r.RoleGraphql.RoleService.UpdateRole(ctx, req)
		if err != nil {
			return nil, r.handleGraphQLError(err, "UpdateRole")
		}

		roleData := &model.RoleResponse{
			ID:        int32(role.RoleID),
			Name:      role.RoleName,
			CreatedAt: role.CreatedAt.Time.String(),
			UpdatedAt: role.UpdatedAt.Time.String(),
		}

		res := &model.APIResponseRole{
			Status:  "success",
			Message: "Successfully updated role",
			Data:    roleData,
		}

		return res, nil
	})
}

// TrashedRole is the resolver for the trashedRole field.
func (r *mutationResolver) TrashedRole(ctx context.Context, input model.FindByIDRoleInput) (*model.APIResponseRoleDeleteAt, error) {
	return ResolverHandle(r.ResolverHandle, "TrashedRole", ctx, func(ctx context.Context) (*model.APIResponseRoleDeleteAt, error) {
		roleID := int(input.RoleID)
		if roleID == 0 {
			return nil, errors.NewBadRequestError("valid Role ID is required")
		}

		role, err := r.RoleGraphql.RoleService.TrashedRole(ctx, roleID)
		if err != nil {
			return nil, r.handleGraphQLError(err, "TrashedRole")
		}

		deletedAt := role.DeletedAt.Time.String()

		roleData := &model.RoleResponseDeleteAt{
			ID:        int32(role.RoleID),
			Name:      role.RoleName,
			CreatedAt: role.CreatedAt.Time.String(),
			UpdatedAt: role.UpdatedAt.Time.String(),
			DeletedAt: &deletedAt,
		}

		res := &model.APIResponseRoleDeleteAt{
			Status:  "success",
			Message: "Successfully trashed role",
			Data:    roleData,
		}

		return res, nil
	})
}

// RestoreRole is the resolver for the restoreRole field.
func (r *mutationResolver) RestoreRole(ctx context.Context, input model.FindByIDRoleInput) (*model.APIResponseRoleDeleteAt, error) {
	return ResolverHandle(r.ResolverHandle, "RestoreRole", ctx, func(ctx context.Context) (*model.APIResponseRoleDeleteAt, error) {
		roleID := int(input.RoleID)
		if roleID == 0 {
			return nil, errors.NewBadRequestError("valid Role ID is required")
		}

		role, err := r.RoleGraphql.RoleService.RestoreRole(ctx, roleID)
		if err != nil {
			return nil, r.handleGraphQLError(err, "RestoreRole")
		}

		deletedAt := role.DeletedAt.Time.String()

		roleData := &model.RoleResponseDeleteAt{
			ID:        int32(role.RoleID),
			Name:      role.RoleName,
			CreatedAt: role.CreatedAt.Time.String(),
			UpdatedAt: role.UpdatedAt.Time.String(),
			DeletedAt: &deletedAt,
		}

		res := &model.APIResponseRoleDeleteAt{
			Status:  "success",
			Message: "Successfully restored role",
			Data:    roleData,
		}

		return res, nil
	})
}

// DeleteRolePermanent is the resolver for the deleteRolePermanent field.
func (r *mutationResolver) DeleteRolePermanent(ctx context.Context, input model.FindByIDRoleInput) (*model.APIResponseRoleDelete, error) {
	return ResolverHandle(r.ResolverHandle, "DeleteRolePermanent", ctx, func(ctx context.Context) (*model.APIResponseRoleDelete, error) {
		roleID := int(input.RoleID)
		if roleID == 0 {
			return nil, errors.NewBadRequestError("valid Role ID is required")
		}

		_, errResp := r.RoleGraphql.RoleService.DeleteRolePermanent(ctx, roleID)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "DeleteRolePermanent")
		}

		res := &model.APIResponseRoleDelete{
			Status:  "success",
			Message: "Role permanently deleted",
		}

		return res, nil
	})
}

// RestoreAllRole is the resolver for the restoreAllRole field.
func (r *mutationResolver) RestoreAllRole(ctx context.Context) (*model.APIResponseRoleAll, error) {
	return ResolverHandle(r.ResolverHandle, "RestoreAllRole", ctx, func(ctx context.Context) (*model.APIResponseRoleAll, error) {
		_, errResp := r.RoleGraphql.RoleService.RestoreAllRole(ctx)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "RestoreAllRole")
		}

		res := &model.APIResponseRoleAll{
			Status:  "success",
			Message: "All roles restored successfully",
		}

		return res, nil
	})
}

// DeleteAllRolePermanent is the resolver for the deleteAllRolePermanent field.
func (r *mutationResolver) DeleteAllRolePermanent(ctx context.Context) (*model.APIResponseRoleAll, error) {
	return ResolverHandle(r.ResolverHandle, "DeleteAllRolePermanent", ctx, func(ctx context.Context) (*model.APIResponseRoleAll, error) {
		_, errResp := r.RoleGraphql.RoleService.DeleteAllRolePermanent(ctx)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "DeleteAllRolePermanent")
		}

		res := &model.APIResponseRoleAll{
			Status:  "success",
			Message: "All roles permanently deleted successfully",
		}

		return res, nil
	})
}

// FindAllRole is the resolver for the findAllRole field.
func (r *queryResolver) FindAllRole(ctx context.Context, input *model.FindAllRoleInput) (*model.APIResponsePaginationRole, error) {
	return ResolverHandle(r.ResolverHandle, "FindAllRole", ctx, func(ctx context.Context) (*model.APIResponsePaginationRole, error) {
		page := int(*input.Page)
		pageSize := int(*input.PageSize)
		search := input.Search

		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}

		reqService := requests.FindAllRoles{
			Page:     page,
			PageSize: pageSize,
			Search:   *search,
		}

		roles, totalRecords, errResp := r.RoleGraphql.RoleService.FindAll(ctx, &reqService)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "FindAllRole")
		}

		totalPages := int(math.Ceil(float64(*totalRecords) / float64(pageSize)))
		paginationMeta := &model.PaginationMeta{
			CurrentPage:  int32(page),
			PageSize:     int32(pageSize),
			TotalRecords: int32(*totalRecords),
			TotalPages:   int32(totalPages),
		}

		graphQlRoles := make([]*model.RoleResponse, len(roles))
		for i, role := range roles {
			graphQlRoles[i] = &model.RoleResponse{
				ID:        int32(role.RoleID),
				Name:      role.RoleName,
				CreatedAt: role.CreatedAt.Time.Format("2006-01-02 15:04:05"),
				UpdatedAt: role.UpdatedAt.Time.Format("2006-01-02 15:04:05"),
			}
		}

		so := &model.APIResponsePaginationRole{
			Status:     "success",
			Message:    "Roles retrieved successfully",
			Data:       graphQlRoles,
			Pagination: paginationMeta,
		}
		return so, nil
	})
}

// FindByIDRole is the resolver for the findByIdRole field.
func (r *queryResolver) FindByIDRole(ctx context.Context, input model.FindByIDRoleInput) (*model.APIResponseRole, error) {
	return ResolverHandle(r.ResolverHandle, "FindByIDRole", ctx, func(ctx context.Context) (*model.APIResponseRole, error) {
		id := int(input.RoleID)

		if id == 0 {
			return nil, errors.NewBadRequestError("invalid request: role ID cannot be zero")
		}

		role, errResp := r.RoleGraphql.RoleService.FindById(ctx, id)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "FindByIDRole")
		}

		so := &model.APIResponseRole{
			Status:  "success",
			Message: "Role retrieved successfully",
			Data: &model.RoleResponse{
				ID:        int32(role.RoleID),
				Name:      role.RoleName,
				CreatedAt: role.CreatedAt.Time.Format("2006-01-02 15:04:05"),
				UpdatedAt: role.UpdatedAt.Time.Format("2006-01-02 15:04:05"),
			},
		}
		return so, nil
	})
}

// FindByActiveRole is the resolver for the findByActiveRole field.
func (r *queryResolver) FindByActiveRole(ctx context.Context, input *model.FindAllRoleInput) (*model.APIResponsePaginationRoleDeleteAt, error) {
	return ResolverHandle(r.ResolverHandle, "FindByActiveRole", ctx, func(ctx context.Context) (*model.APIResponsePaginationRoleDeleteAt, error) {
		page := int(*input.Page)
		pageSize := int(*input.PageSize)
		search := input.Search

		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}

		reqService := requests.FindAllRoles{
			Page:     page,
			PageSize: pageSize,
			Search:   *search,
		}

		roles, totalRecords, errResp := r.RoleGraphql.RoleService.FindByActiveRole(ctx, &reqService)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "FindByActiveRole")
		}

		totalPages := int(math.Ceil(float64(*totalRecords) / float64(pageSize)))
		paginationMeta := &model.PaginationMeta{
			CurrentPage:  int32(page),
			PageSize:     int32(pageSize),
			TotalRecords: int32(*totalRecords),
			TotalPages:   int32(totalPages),
		}

		graphQlRoles := make([]*model.RoleResponseDeleteAt, len(roles))
		for i, role := range roles {
			deletedAt := role.DeletedAt.Time.Format("2006-01-02 15:04:05")
			graphQlRoles[i] = &model.RoleResponseDeleteAt{
				ID:        int32(role.RoleID),
				Name:      role.RoleName,
				CreatedAt: role.CreatedAt.Time.Format("2006-01-02 15:04:05"),
				UpdatedAt: role.UpdatedAt.Time.Format("2006-01-02 15:04:05"),
				DeletedAt: &deletedAt,
			}
		}

		so := &model.APIResponsePaginationRoleDeleteAt{
			Status:     "success",
			Message:    "Active roles retrieved successfully",
			Data:       graphQlRoles,
			Pagination: paginationMeta,
		}
		return so, nil
	})
}

// FindByTrashedRole is the resolver for the findByTrashedRole field.
func (r *queryResolver) FindByTrashedRole(ctx context.Context, input *model.FindAllRoleInput) (*model.APIResponsePaginationRoleDeleteAt, error) {
	return ResolverHandle(r.ResolverHandle, "FindByTrashedRole", ctx, func(ctx context.Context) (*model.APIResponsePaginationRoleDeleteAt, error) {
		page := int(*input.Page)
		pageSize := int(*input.PageSize)
		search := input.Search

		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}

		reqService := requests.FindAllRoles{
			Page:     page,
			PageSize: pageSize,
			Search:   *search,
		}

		roles, totalRecords, errResp := r.RoleGraphql.RoleService.FindByTrashedRole(ctx, &reqService)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "FindByTrashedRole")
		}

		totalPages := int(math.Ceil(float64(*totalRecords) / float64(pageSize)))
		paginationMeta := &model.PaginationMeta{
			CurrentPage:  int32(page),
			PageSize:     int32(pageSize),
			TotalRecords: int32(*totalRecords),
			TotalPages:   int32(totalPages),
		}

		graphQlRoles := make([]*model.RoleResponseDeleteAt, len(roles))
		for i, role := range roles {
			deletedAt := role.DeletedAt.Time.Format("2006-01-02 15:04:05")

			graphQlRoles[i] = &model.RoleResponseDeleteAt{
				ID:        int32(role.RoleID),
				Name:      role.RoleName,
				CreatedAt: role.CreatedAt.Time.Format("2006-01-02 15:04:05"),
				UpdatedAt: role.UpdatedAt.Time.Format("2006-01-02 15:04:05"),
				DeletedAt: &deletedAt,
			}
		}

		so := &model.APIResponsePaginationRoleDeleteAt{
			Status:     "success",
			Message:    "Trashed roles retrieved successfully",
			Data:       graphQlRoles,
			Pagination: paginationMeta,
		}
		return so, nil
	})
}

// FindByUserIDRole is the resolver for the findByUserIdRole field.
func (r *queryResolver) FindByUserIDRole(ctx context.Context, input model.FindByIDUserRoleInput) (*model.APIResponsesRole, error) {
	return ResolverHandle(r.ResolverHandle, "FindByUserIDRole", ctx, func(ctx context.Context) (*model.APIResponsesRole, error) {
		id := int(input.UserID)
		if id == 0 {
			return nil, errors.NewBadRequestError("invalid request: user ID cannot be zero")
		}

		roles, errResp := r.RoleGraphql.RoleService.FindByUserId(ctx, id)
		if errResp != nil {
			return nil, r.handleGraphQLError(errResp, "FindByUserIDRole")
		}

		graphQlRoles := make([]*model.RoleResponse, len(roles))
		for i, role := range roles {
			graphQlRoles[i] = &model.RoleResponse{
				ID:        int32(role.RoleID),
				Name:      role.RoleName,
				CreatedAt: role.CreatedAt.Time.Format("2006-01-02 15:04:05"),
				UpdatedAt: role.UpdatedAt.Time.Format("2006-01-02 15:04:05"),
			}
		}

		so := &model.APIResponsesRole{
			Status:  "success",
			Message: "Roles retrieved successfully",
			Data:    graphQlRoles,
		}
		return so, nil
	})
}
