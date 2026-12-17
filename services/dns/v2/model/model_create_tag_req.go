package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateTagReq **参数解释：** 为指定实例添加标签请求，包含待添加的资源标签。 **约束限制：** 不涉及。
type CreateTagReq struct {
	Tag *TagReq `json:"tag"`
}

func (o CreateTagReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateTagReq struct{}"
	}

	return strings.Join([]string{"CreateTagReq", string(data)}, " ")
}
