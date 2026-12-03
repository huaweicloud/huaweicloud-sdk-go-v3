package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCustomVersionConfigReq 保存租户版本配置请求
type UpdateCustomVersionConfigReq struct {

	// 自定义描述
	CustomReleaseNote string `json:"custom_release_note"`

	// 版本下载地址
	VersionDownloadUrl *string `json:"version_download_url,omitempty"`
}

func (o UpdateCustomVersionConfigReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCustomVersionConfigReq struct{}"
	}

	return strings.Join([]string{"UpdateCustomVersionConfigReq", string(data)}, " ")
}
