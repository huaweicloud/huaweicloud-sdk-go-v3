package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RetryScopeRequest 重试开启作业类型的请求体。
type RetryScopeRequest struct {

	// **参数解释**：需要重试开启的作业类型。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Scope string `json:"scope"`
}

func (o RetryScopeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RetryScopeRequest struct{}"
	}

	return strings.Join([]string{"RetryScopeRequest", string(data)}, " ")
}
