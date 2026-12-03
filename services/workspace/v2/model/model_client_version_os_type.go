package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClientVersionOsType 客户端版本号与操作系统类型组合。
type ClientVersionOsType struct {

	// 客户端版本号。
	ClientVersion string `json:"client_version"`

	// 操作系统类型（必填）。Linux/Windows/Android/MacOS。
	OsType string `json:"os_type"`
}

func (o ClientVersionOsType) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClientVersionOsType struct{}"
	}

	return strings.Join([]string{"ClientVersionOsType", string(data)}, " ")
}
