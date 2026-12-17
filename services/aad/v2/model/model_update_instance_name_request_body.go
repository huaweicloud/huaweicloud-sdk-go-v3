package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateInstanceNameRequestBody struct {

	// 实例名称
	InstanceName string `json:"instance_name"`
}

func (o UpdateInstanceNameRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateInstanceNameRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateInstanceNameRequestBody", string(data)}, " ")
}
