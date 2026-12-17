package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// InternalAccess 集群内部访问地址
type InternalAccess struct {

	// **参数解释：** 集群内部访问域名。
	Domain *string `json:"domain,omitempty"`

	// **参数解释：** 端口列表（含主端口及额外端口）。
	Ports *[]PortConfig `json:"ports,omitempty"`
}

func (o InternalAccess) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "InternalAccess struct{}"
	}

	return strings.Join([]string{"InternalAccess", string(data)}, " ")
}
