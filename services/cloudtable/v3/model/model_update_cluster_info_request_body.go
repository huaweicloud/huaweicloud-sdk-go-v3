package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateClusterInfoRequestBody 修改集群信息请求参数
type UpdateClusterInfoRequestBody struct {

	// **参数解释**：安全组ID列表。 **约束限制**：可选，修改集群信息时用于替换集群绑定的安全组。 **取值范围**：数组元素个数 0-5，每个元素为安全组ID字符串。 **默认取值**：不涉及，未传则不修改安全组。
	SgIdList *[]string `json:"sg_id_list,omitempty"`

	// **参数解释**：集群别名。 **约束限制**：可选，用于替换集群展示名。 **取值范围**：长度 4-32 个字符，以字母开头，只允许字母、数字与连字符。 **默认取值**：不涉及。
	ClusterAlias *string `json:"cluster_alias,omitempty"`
}

func (o UpdateClusterInfoRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterInfoRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateClusterInfoRequestBody", string(data)}, " ")
}
