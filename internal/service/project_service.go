package service

import (
	"context"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/models"
)

type (
	IProjectAdminService interface {
		CreateProject(ctx context.Context, in *models.CreatePostInput) (rs int, err error)
	}
)

var (
	projectAdmin IProjectAdminService
)

func ProjectAdmin() IProjectAdminService {
	if projectAdmin == nil {
		panic("Impl postAdmin not found for interface IPostAdminService")
	}

	return projectAdmin
}

func InitProjectAdmin(i IProjectAdminService) {
	projectAdmin = i
}
