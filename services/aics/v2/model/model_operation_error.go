package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// OperationError **参数解释**: 操作错误信息，操作失败时相关的报错信息。 **取值范围**: 不涉及。
type OperationError struct {

	// **参数解释**: 错误码。 **取值范围**: 不涉及。
	Code *string `json:"code,omitempty"`

	// **参数解释**: 错误描述。 **取值范围**: 不涉及。
	Message *string `json:"message,omitempty"`
}

func (o OperationError) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OperationError struct{}"
	}

	return strings.Join([]string{"OperationError", string(data)}, " ")
}
