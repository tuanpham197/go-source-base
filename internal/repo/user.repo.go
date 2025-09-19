package repo

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/database"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/po"
)

type IUserRepository interface {
	Register(email, password string) error
	GetByEmail(email string) (*po.User, error)
	GetUserByEmail(email string) bool
}

type userRepository struct {
	sqlc *database.Queries
}

func (r *userRepository) GetByEmail(email string) (*po.User, error) {
	return &po.User{}, nil
}

func (r *userRepository) GetUserByEmail(email string) bool {
	// row := global.Mdb.Table(TableNameGoCrmUser).Where("usr_email = ?", email).First(&model.GoCrmUser{}).RowsAffected

	// userCnt, err := r.sqlc.GetProjects(ctx)

	// if err != nil {
	// 	return false
	// }

	// return 1
	return true
}

func (*userRepository) Register(email, password string) error {
	panic("implement me")
}

func NewUserRepository() IUserRepository {
	return &userRepository{
		sqlc: database.New(global.Mdbc),
	}
}
