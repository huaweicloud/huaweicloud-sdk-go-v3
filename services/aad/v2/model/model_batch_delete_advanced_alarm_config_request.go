package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAdvancedAlarmConfigRequest Request Object
type BatchDeleteAdvancedAlarmConfigRequest struct {
	Body *BatchDeleteAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o BatchDeleteAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteAdvancedAlarmConfigRequest", string(data)}, " ")
}
