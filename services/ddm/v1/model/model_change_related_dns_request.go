package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ChangeRelatedDnsRequest Request Object
type ChangeRelatedDnsRequest struct {

	// **参数解释**：  实例ID，此参数是实例的唯一标识。  **约束限制**：  不涉及。  **取值范围**：  只能由英文字母、数字组成，后缀为in09，长度为36个字符。  **默认取值**：  不涉及。
	InstanceId string `json:"instance_id"`

	Body *ChangeRelatedDnsReq `json:"body,omitempty"`
}

func (o ChangeRelatedDnsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ChangeRelatedDnsRequest struct{}"
	}

	return strings.Join([]string{"ChangeRelatedDnsRequest", string(data)}, " ")
}
