package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CheckStatusRequest Request Object
type CheckStatusRequest struct {

	// 检测类型，包括KERBEROS_PASSWORD、MFA_SERVER等。
	CheckType string `json:"check_type"`
}

func (o CheckStatusRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CheckStatusRequest struct{}"
	}

	return strings.Join([]string{"CheckStatusRequest", string(data)}, " ")
}
