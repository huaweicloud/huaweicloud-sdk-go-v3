package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AgentVersionOsType agent_version和os_type的组合。
type AgentVersionOsType struct {

	// Agent版本。
	AgentVersion string `json:"agent_version"`

	// 操作系统类型。
	OsType string `json:"os_type"`
}

func (o AgentVersionOsType) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AgentVersionOsType struct{}"
	}

	return strings.Join([]string{"AgentVersionOsType", string(data)}, " ")
}
