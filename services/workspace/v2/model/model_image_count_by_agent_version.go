package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ImageCountByAgentVersion 按agent_version和os_type统计镜像数量。
type ImageCountByAgentVersion struct {

	// Agent版本。
	AgentVersion *string `json:"agent_version,omitempty"`

	// 操作系统类型。
	OsType *string `json:"os_type,omitempty"`

	// 镜像数量。
	Count *int64 `json:"count,omitempty"`
}

func (o ImageCountByAgentVersion) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ImageCountByAgentVersion struct{}"
	}

	return strings.Join([]string{"ImageCountByAgentVersion", string(data)}, " ")
}
