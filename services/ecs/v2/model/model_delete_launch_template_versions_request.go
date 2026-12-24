package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteLaunchTemplateVersionsRequest Request Object
type DeleteLaunchTemplateVersionsRequest struct {

	// 模板版本ID。
	TemplateVersionId string `json:"template_version_id"`
}

func (o DeleteLaunchTemplateVersionsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteLaunchTemplateVersionsRequest struct{}"
	}

	return strings.Join([]string{"DeleteLaunchTemplateVersionsRequest", string(data)}, " ")
}
