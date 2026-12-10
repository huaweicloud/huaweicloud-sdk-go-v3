package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowWorkspaceUserRolesDetailRequest Request Object
type ShowWorkspaceUserRolesDetailRequest struct {
}

func (o ShowWorkspaceUserRolesDetailRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowWorkspaceUserRolesDetailRequest struct{}"
	}

	return strings.Join([]string{"ShowWorkspaceUserRolesDetailRequest", string(data)}, " ")
}
