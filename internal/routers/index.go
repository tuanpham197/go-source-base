package routers

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/routers/user"
)

type RouterGroup struct {
	User  user.UserRouterGroup
}

var RouterGroupApp = new(RouterGroup)
