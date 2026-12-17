package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteCnadAdvancedAlarmConfigRequest Request Object
type BatchDeleteCnadAdvancedAlarmConfigRequest struct {
	Body *BatchDeleteAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o BatchDeleteCnadAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteCnadAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteCnadAdvancedAlarmConfigRequest", string(data)}, " ")
}
