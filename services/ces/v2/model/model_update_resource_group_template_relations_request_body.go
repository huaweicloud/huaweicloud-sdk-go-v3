package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateResourceGroupTemplateRelationsRequestBody 修改资源分组与告警模板关联关系请求体
type UpdateResourceGroupTemplateRelationsRequestBody struct {

	// **参数解释**： 告警模板ID列表。 **约束限制**： 告警模板ID不超过100个。 > 当告警模板ID列表为空或不传时，会解除资源分组关联的全部告警模板。
	TemplateIds *[]string `json:"template_ids,omitempty"`

	InheritNotification *InheritNotification `json:"inherit_notification,omitempty"`
}

func (o UpdateResourceGroupTemplateRelationsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateResourceGroupTemplateRelationsRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateResourceGroupTemplateRelationsRequestBody", string(data)}, " ")
}
