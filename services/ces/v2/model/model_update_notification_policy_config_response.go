package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateNotificationPolicyConfigResponse Response Object
type UpdateNotificationPolicyConfigResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UpdateNotificationPolicyConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNotificationPolicyConfigResponse struct{}"
	}

	return strings.Join([]string{"UpdateNotificationPolicyConfigResponse", string(data)}, " ")
}
