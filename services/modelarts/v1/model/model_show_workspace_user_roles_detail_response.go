package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowWorkspaceUserRolesDetailResponse Response Object
type ShowWorkspaceUserRolesDetailResponse struct {

	// **参数解释**：用户角色。
	Roles          *[]string `json:"roles,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ShowWorkspaceUserRolesDetailResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowWorkspaceUserRolesDetailResponse struct{}"
	}

	return strings.Join([]string{"ShowWorkspaceUserRolesDetailResponse", string(data)}, " ")
}
