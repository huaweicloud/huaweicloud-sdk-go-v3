package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountServerByHdaVersionReq 按HDA版本统计云应用数量请求。
type CountServerByHdaVersionReq struct {

	// HDA版本过滤条件列表。
	AgentVersionFilters []HdaVersionFilter `json:"agent_version_filters"`
}

func (o CountServerByHdaVersionReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountServerByHdaVersionReq struct{}"
	}

	return strings.Join([]string{"CountServerByHdaVersionReq", string(data)}, " ")
}
