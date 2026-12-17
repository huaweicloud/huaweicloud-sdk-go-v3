package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListTemplateResourceGroupRelationsResponse Response Object
type ListTemplateResourceGroupRelationsResponse struct {

	// **参数解释**： 资源分组关联信息列表。
	ResourceGroups *[]AssociateResourceGroupResp `json:"resource_groups,omitempty"`

	// 资源分组总数量
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListTemplateResourceGroupRelationsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListTemplateResourceGroupRelationsResponse struct{}"
	}

	return strings.Join([]string{"ListTemplateResourceGroupRelationsResponse", string(data)}, " ")
}
