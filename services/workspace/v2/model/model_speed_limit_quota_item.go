package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SpeedLimitQuotaItem 限速配额项。
type SpeedLimitQuotaItem struct {

	// 配额记录ID。
	Id *string `json:"id,omitempty"`

	// 站点ID。
	SiteId string `json:"site_id"`

	// 站点名称。
	SiteName *string `json:"site_name,omitempty"`

	// 上传限速值（Mb/s）。
	UploadSpeedLimit int64 `json:"upload_speed_limit"`

	// 下载限速值（Mb/s）。
	DownloadSpeedLimit int64 `json:"download_speed_limit"`

	// 是否启用限速。
	Enabled bool `json:"enabled"`

	// 创建时间，UTC时间，格式为RFC3339，例如2024-01-01T00:00:00Z。
	CreateTime *string `json:"create_time,omitempty"`

	// 更新时间，UTC时间，格式为RFC3339，例如2024-01-01T00:00:00Z。
	UpdateTime *string `json:"update_time,omitempty"`
}

func (o SpeedLimitQuotaItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SpeedLimitQuotaItem struct{}"
	}

	return strings.Join([]string{"SpeedLimitQuotaItem", string(data)}, " ")
}
