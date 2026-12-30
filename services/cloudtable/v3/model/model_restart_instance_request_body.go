package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestartInstanceRequestBody **参数解释**：节点重启接口请求 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type RestartInstanceRequestBody struct {

	// **参数解释**：要重启的实例名称，取自[查询集群实例列表](x-wc://file=zh-cn_topic_0000002809760208.html)接口返回的instance_name。 **约束限制**：取值需与集群内实例名称后缀一致，匹配不到或集群存在其他操作时拒绝。 **取值范围**：只能由英文字母、数字及“-”组成，且长度为1-64个字符，例如regionserver-2-1。 **默认取值**：不涉及
	InstanceName string `json:"instance_name"`
}

func (o RestartInstanceRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestartInstanceRequestBody struct{}"
	}

	return strings.Join([]string{"RestartInstanceRequestBody", string(data)}, " ")
}
