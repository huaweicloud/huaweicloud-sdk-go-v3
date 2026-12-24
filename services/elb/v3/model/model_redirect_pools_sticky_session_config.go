package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RedirectPoolsStickySessionConfig **参数解释**： 配置转发策略关联的服务器组之间会话保持。负载均衡器会根据客户端第一个请求生成一个cookie，后续所有包含这个cookie值的请求都会由同一个pool处理。  [不支持该字段，请勿使用。](tag:hcso_dt)  [荷兰region不支持该字段，请勿使用。](tag:dt)
type RedirectPoolsStickySessionConfig struct {

	// **参数解释**： 转发策略服务器组会话保持开启的开关。  **取值范围**： - true：开启服务器组会话保持。 - false：关闭服务器组会话保持。  **默认取值**： false。
	Enable *bool `json:"enable,omitempty"`

	// **参数解释**： 会话保持的时间。  **取值范围**： 1-1440（分钟）  [荷兰region不支持QUIC。](tag:dt)
	Timeout *int32 `json:"timeout,omitempty"`
}

func (o RedirectPoolsStickySessionConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RedirectPoolsStickySessionConfig struct{}"
	}

	return strings.Join([]string{"RedirectPoolsStickySessionConfig", string(data)}, " ")
}
