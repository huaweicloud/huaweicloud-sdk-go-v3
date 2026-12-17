package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNotificationPolicyConfigRequest Request Object
type ListNotificationPolicyConfigRequest struct {
}

func (o ListNotificationPolicyConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNotificationPolicyConfigRequest struct{}"
	}

	return strings.Join([]string{"ListNotificationPolicyConfigRequest", string(data)}, " ")
}
