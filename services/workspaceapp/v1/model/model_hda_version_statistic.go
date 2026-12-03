package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// HdaVersionStatistic HDA版本统计信息。
type HdaVersionStatistic struct {

	// HDA版本号。
	AgentVersion *string `json:"agent_version,omitempty"`

	// 操作系统类型： * `Windows` - Windows操作系统 * `Linux` - Linux操作系统
	OsType *string `json:"os_type,omitempty"`

	// 该版本下的云应用服务器数量。
	ServerCount *int64 `json:"server_count,omitempty"`
}

func (o HdaVersionStatistic) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HdaVersionStatistic struct{}"
	}

	return strings.Join([]string{"HdaVersionStatistic", string(data)}, " ")
}
