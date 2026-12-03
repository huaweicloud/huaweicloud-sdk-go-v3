package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClientVersionStatisticsReq 查询客户端版本用户统计请求。
type ListClientVersionStatisticsReq struct {

	// 客户端版本号与操作系统类型组合列表。
	ClientVersionFilters []ClientVersionOsType `json:"client_version_filters"`
}

func (o ListClientVersionStatisticsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClientVersionStatisticsReq struct{}"
	}

	return strings.Join([]string{"ListClientVersionStatisticsReq", string(data)}, " ")
}
