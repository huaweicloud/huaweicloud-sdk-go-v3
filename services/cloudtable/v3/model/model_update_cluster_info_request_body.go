package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateClusterInfoRequestBody **参数解释**：修改集群信息请求参数 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type UpdateClusterInfoRequestBody struct {

	// **参数解释**：安全组ID列表，修改集群信息时用于替换集群绑定的安全组。 **约束限制**：不涉及 **取值范围**：数组元素为0-5，每个元素为安全组ID字符串。 **默认取值**：不涉及
	SgIdList *[]string `json:"sg_id_list,omitempty"`

	// **参数解释**：集群别名，用于替换集群展示名。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字及“-”组成，以英文字母开头，且长度为4-32个字符。 **默认取值**：不涉及
	ClusterAlias *string `json:"cluster_alias,omitempty"`
}

func (o UpdateClusterInfoRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterInfoRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateClusterInfoRequestBody", string(data)}, " ")
}
