package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SetPrivateZoneProxyPatternRequestBody **参数解释：** 设置内网域名反向代理模式请求，包含代理模式标识。 **约束限制：** 不涉及。
type SetPrivateZoneProxyPatternRequestBody struct {

	// **参数解释：** 内网域名的子域名递归解析代理模式。 **约束限制：** 不涉及。 **取值范围：** - AUTHORITY：当前域名未开启递归解析代理 - RECURSIVE：当前域名已开启递归解析代理  **默认取值：** 不涉及。
	ProxyPattern string `json:"proxy_pattern"`
}

func (o SetPrivateZoneProxyPatternRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SetPrivateZoneProxyPatternRequestBody struct{}"
	}

	return strings.Join([]string{"SetPrivateZoneProxyPatternRequestBody", string(data)}, " ")
}
