package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ImageConfigRootfs struct {

	// 根文件系统的类型，当前取值为layers
	Type *string `json:"type,omitempty"`

	// 镜像层的摘要列表
	DiffIds *[]string `json:"diff_ids,omitempty"`
}

func (o ImageConfigRootfs) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ImageConfigRootfs struct{}"
	}

	return strings.Join([]string{"ImageConfigRootfs", string(data)}, " ")
}
