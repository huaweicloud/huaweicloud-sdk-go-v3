package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAvailableManagementIpCidrRequest Request Object
type ListAvailableManagementIpCidrRequest struct {

	// 虚拟私有云ID。
	VpcId string `json:"vpc_id"`

	// 子网ID。
	SubnetId string `json:"subnet_id"`

	// 语言。默认en-us。
	XLanguage *string `json:"X-Language,omitempty"`
}

func (o ListAvailableManagementIpCidrRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAvailableManagementIpCidrRequest struct{}"
	}

	return strings.Join([]string{"ListAvailableManagementIpCidrRequest", string(data)}, " ")
}
