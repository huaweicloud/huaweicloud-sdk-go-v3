package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SparkJobError **参数解释**：Spark作业失败时的错误信息。
type SparkJobError struct {

	// **参数解释**：作业失败错误码，格式为AIDataLake.<8位码>。 **取值范围**：长度不超过32个字符。
	Code *string `json:"code,omitempty"`

	// **参数解释**：作业失败错误信息。 **取值范围**：长度不超过1024个字符。
	Message *string `json:"message,omitempty"`
}

func (o SparkJobError) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SparkJobError struct{}"
	}

	return strings.Join([]string{"SparkJobError", string(data)}, " ")
}
