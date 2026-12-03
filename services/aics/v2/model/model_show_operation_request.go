package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowOperationRequest Request Object
type ShowOperationRequest struct {

	// **参数解释**: 操作记录唯一标识。可从查询操作记录列表接口获取。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	OperationId string `json:"operation_id"`
}

func (o ShowOperationRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowOperationRequest struct{}"
	}

	return strings.Join([]string{"ShowOperationRequest", string(data)}, " ")
}
