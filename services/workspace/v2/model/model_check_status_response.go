package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CheckStatusResponse Response Object
type CheckStatusResponse struct {
	CheckKerberosPasswordRsp *CheckKerberosPasswordRsp `json:"check_kerberos_password_rsp,omitempty"`

	// 出错时错误码。
	InvalidCode *string `json:"invalid_code,omitempty"`

	// 出错时错误描述。
	InvalidMsg     *string `json:"invalid_msg,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CheckStatusResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CheckStatusResponse struct{}"
	}

	return strings.Join([]string{"CheckStatusResponse", string(data)}, " ")
}
