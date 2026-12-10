package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAvailableManagementIpCidrResponse Response Object
type ListAvailableManagementIpCidrResponse struct {

	// 可用管理IP网段列表。
	AvailableCidrOptions *[]string `json:"available_cidr_options,omitempty"`
	HttpStatusCode       int       `json:"-"`
}

func (o ListAvailableManagementIpCidrResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAvailableManagementIpCidrResponse struct{}"
	}

	return strings.Join([]string{"ListAvailableManagementIpCidrResponse", string(data)}, " ")
}
