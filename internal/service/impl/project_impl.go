package impl

import (
	"context"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/database"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/models"
)

type sProjectAdmin struct {
	r *database.Queries
}

// CreatePost implements service.IPostAdminService.
func (s *sProjectAdmin) CreateProject(ctx context.Context, in *models.CreatePostInput) (rs int, err error) {
	panic("unimplemented")
}

func NewProjectAdminImpl(r *database.Queries) *sProjectAdmin {
	return &sProjectAdmin{
		r: r,
	}
}
