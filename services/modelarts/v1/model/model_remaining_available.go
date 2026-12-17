package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RemainingAvailable 剩余可用资源量，资源池可用容量减去资源已分配量
type RemainingAvailable struct {
	Value *Value `json:"value,omitempty"`

	// UTC时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'
	Timestamp *string `json:"timestamp,omitempty"`

	// 统计间隔，1s表示1秒，1m表示一分钟，1h为一小时
	Window *string `json:"window,omitempty"`
}

func (o RemainingAvailable) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RemainingAvailable struct{}"
	}

	return strings.Join([]string{"RemainingAvailable", string(data)}, " ")
}
