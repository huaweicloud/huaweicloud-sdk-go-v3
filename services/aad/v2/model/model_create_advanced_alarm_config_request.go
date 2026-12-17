package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAdvancedAlarmConfigRequest Request Object
type CreateAdvancedAlarmConfigRequest struct {
	Body *CreateAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o CreateAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"CreateAdvancedAlarmConfigRequest", string(data)}, " ")
}
