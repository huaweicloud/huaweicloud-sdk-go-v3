package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateNotificationPolicyConfigRequest Request Object
type UpdateNotificationPolicyConfigRequest struct {
	Body *UpdateNotificationPolicyConfigRequestBody `json:"body,omitempty"`
}

func (o UpdateNotificationPolicyConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNotificationPolicyConfigRequest struct{}"
	}

	return strings.Join([]string{"UpdateNotificationPolicyConfigRequest", string(data)}, " ")
}
