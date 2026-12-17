package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExpressGateway 网络的ExpressGateway配置信息。
type ExpressGateway struct {

	// **参数解释**：是否开启ExpressGateway。 **约束限制**：开启后为关联该网络的作业提供弹性网卡能力。 **取值范围**：不涉及。
	Enable bool `json:"enable"`
}

func (o ExpressGateway) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpressGateway struct{}"
	}

	return strings.Join([]string{"ExpressGateway", string(data)}, " ")
}
