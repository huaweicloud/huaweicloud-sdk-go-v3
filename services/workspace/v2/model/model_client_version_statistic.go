package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClientVersionStatistic 客户端版本用户统计项。
type ClientVersionStatistic struct {

	// 客户端版本号。
	ClientVersion string `json:"client_version"`

	// 操作系统类型。
	OsType string `json:"os_type"`

	// 使用该版本的用户数。
	UserCount int64 `json:"user_count"`
}

func (o ClientVersionStatistic) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClientVersionStatistic struct{}"
	}

	return strings.Join([]string{"ClientVersionStatistic", string(data)}, " ")
}
