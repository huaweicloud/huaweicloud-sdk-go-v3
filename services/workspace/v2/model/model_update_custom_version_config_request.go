package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCustomVersionConfigRequest Request Object
type UpdateCustomVersionConfigRequest struct {

	// 版本配置ID
	VersionConfigId string `json:"version_config_id"`

	Body *UpdateCustomVersionConfigReq `json:"body,omitempty"`
}

func (o UpdateCustomVersionConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCustomVersionConfigRequest struct{}"
	}

	return strings.Join([]string{"UpdateCustomVersionConfigRequest", string(data)}, " ")
}
