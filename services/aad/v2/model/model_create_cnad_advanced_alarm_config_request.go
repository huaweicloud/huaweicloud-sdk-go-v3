package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateCnadAdvancedAlarmConfigRequest Request Object
type CreateCnadAdvancedAlarmConfigRequest struct {
	Body *CreateAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o CreateCnadAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateCnadAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"CreateCnadAdvancedAlarmConfigRequest", string(data)}, " ")
}
