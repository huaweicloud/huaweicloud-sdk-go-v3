package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CloudConnectionSupportListCapabilityValue struct {

	// 租户支持的列表。
	SupportList []string `json:"support_list"`
}

func (o CloudConnectionSupportListCapabilityValue) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CloudConnectionSupportListCapabilityValue struct{}"
	}

	return strings.Join([]string{"CloudConnectionSupportListCapabilityValue", string(data)}, " ")
}
