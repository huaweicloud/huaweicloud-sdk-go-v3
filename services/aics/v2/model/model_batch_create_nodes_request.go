package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchCreateNodesRequest Request Object
type BatchCreateNodesRequest struct {

	// **参数解释**: 保证请求幂等性的标识，携带相同标识的重复请求返回相同结果。 **约束限制**: 有效期8小时。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	XClientToken *string `json:"X-Client-Token,omitempty"`

	Body *CreateNodesRequestBody `json:"body,omitempty"`
}

func (o BatchCreateNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreateNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchCreateNodesRequest", string(data)}, " ")
}
