package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ParentRemainingAvailable 父池剩余可用资源量
type ParentRemainingAvailable struct {
	Value *Value `json:"value,omitempty"`

	// UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'
	Timestamp *string `json:"timestamp,omitempty"`

	// 统计间隔，1s表示1秒，1m表示一分钟，1h为一小时
	Window *string `json:"window,omitempty"`
}

func (o ParentRemainingAvailable) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ParentRemainingAvailable struct{}"
	}

	return strings.Join([]string{"ParentRemainingAvailable", string(data)}, " ")
}
