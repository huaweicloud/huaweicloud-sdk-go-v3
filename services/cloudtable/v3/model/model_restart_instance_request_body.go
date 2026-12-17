package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestartInstanceRequestBody 节点重启接口请求
type RestartInstanceRequestBody struct {

	// **参数解释**：要重启的实例名，取自查询集群实例列表接口返回的 instance_name。 **约束限制**：必填；取值需与集群内实例名称后缀一致，匹配不到或集群存在其他操作时拒绝。 **取值范围**：长度 1-255，例如 regionserver-2-1。 **默认取值**：不涉及。
	InstanceName string `json:"instance_name"`
}

func (o RestartInstanceRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestartInstanceRequestBody struct{}"
	}

	return strings.Join([]string{"RestartInstanceRequestBody", string(data)}, " ")
}
