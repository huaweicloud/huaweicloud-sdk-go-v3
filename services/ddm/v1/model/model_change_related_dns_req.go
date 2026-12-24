package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ChangeRelatedDnsReq struct {

	// **参数解释**：  源DN实例ID列表，此参数是DN实例的唯一标识。  **约束限制**：  不涉及。  **取值范围**：  列表内的值只能由英文字母、数字组成，后缀为in01，长度为36个字符。  **默认取值**：  不涉及。
	SourceDnIds []string `json:"source_dn_ids"`

	// **参数解释**：  目标DN实例ID列表，此参数是DN实例的唯一标识。  **约束限制**：  不涉及。  **取值范围**：  列表内的值只能由英文字母、数字组成，后缀为in01，长度为36个字符。  **默认取值**：  不涉及。
	DestinationDnIds []string `json:"destination_dn_ids"`
}

func (o ChangeRelatedDnsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ChangeRelatedDnsReq struct{}"
	}

	return strings.Join([]string{"ChangeRelatedDnsReq", string(data)}, " ")
}
