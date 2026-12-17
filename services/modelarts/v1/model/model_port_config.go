package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PortConfig 端口配置
type PortConfig struct {

	// **参数解释：** 端口号。 **取值范围：** [1, 65535]。
	Port int32 `json:"port"`

	// **参数解释：** 端口协议。 **取值范围：** - HTTP：HTTP协议。 - HTTPS：HTTPS协议。 - WS：WebSocket协议。 - WSS：WebSocket Secure协议。
	Protocol string `json:"protocol"`
}

func (o PortConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PortConfig struct{}"
	}

	return strings.Join([]string{"PortConfig", string(data)}, " ")
}
