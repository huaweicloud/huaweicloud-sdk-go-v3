package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceDetail **参数解释**: 资源扩展属性。 **取值范围**: 不涉及。
type ResourceDetail struct {

	// **参数解释**: 资源所属集群 ID。 **取值范围**: 最大 64 个字符。
	ClusterId *string `json:"cluster_id,omitempty"`
}

func (o ResourceDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceDetail struct{}"
	}

	return strings.Join([]string{"ResourceDetail", string(data)}, " ")
}
