package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateTemplateResourceGroupRelationsRequestBody 修改告警模板与资源分组关联关系请求体
type UpdateTemplateResourceGroupRelationsRequestBody struct {

	// **参数解释**： 资源分组ID列表。 **约束限制**： 资源分组ID最少为1个，不超过100个。
	ResourceGroupIds []string `json:"resource_group_ids"`

	InheritNotification *InheritNotification `json:"inherit_notification,omitempty"`
}

func (o UpdateTemplateResourceGroupRelationsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateTemplateResourceGroupRelationsRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateTemplateResourceGroupRelationsRequestBody", string(data)}, " ")
}
