package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SupabaseEipConfig 创建时绑定的弹性公网IP配置。
type SupabaseEipConfig struct {

	// 弹性公网IP ID（UUID）。
	PublicIpId string `json:"public_ip_id"`

	// 弹性公网IP地址。
	PublicIpAddress string `json:"public_ip_address"`
}

func (o SupabaseEipConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SupabaseEipConfig struct{}"
	}

	return strings.Join([]string{"SupabaseEipConfig", string(data)}, " ")
}
