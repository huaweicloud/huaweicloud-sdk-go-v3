package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ImageCountByAgentVersionReq 根据agent_version和os_type列表统计镜像数量请求。
type ImageCountByAgentVersionReq struct {

	// agent_version和os_type的组合列表。
	Items []AgentVersionOsType `json:"items"`
}

func (o ImageCountByAgentVersionReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ImageCountByAgentVersionReq struct{}"
	}

	return strings.Join([]string{"ImageCountByAgentVersionReq", string(data)}, " ")
}
