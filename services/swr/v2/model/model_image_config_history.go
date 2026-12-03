package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ImageConfigHistory struct {

	// 该构建记录的创建时间，UTC时间格式
	Created *string `json:"created,omitempty"`

	// 触发该构建记录的命令
	CreatedBy *string `json:"created_by,omitempty"`
}

func (o ImageConfigHistory) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ImageConfigHistory struct{}"
	}

	return strings.Join([]string{"ImageConfigHistory", string(data)}, " ")
}
