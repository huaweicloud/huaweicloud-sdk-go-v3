package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PoolScopePlugin **参数解释**：资源池作业类型的配置信息。
type PoolScopePlugin struct {

	// **参数解释**：作业类型。 **取值范围**：可选值如下：   - Train：训练作业   - Infer：推理作业   - [Notebook：Notebook作业](tag:hc)   - [X-Infer：Kubeinfer作业](tag:hc)   - [X-Infer2.0: 推理2.0 X-In作业](tag:hcs)
	Scope string `json:"scope"`

	// **参数解释**：插件列表。
	Plugins *[]string `json:"plugins,omitempty"`

	// **参数解释**：是否有外部依赖。 **取值范围**：可选值如下：   - false： 启用该作业类型没有外部依赖。   - true：启用该作业类型有外部依赖。
	ExternalDependency *bool `json:"externalDependency,omitempty"`

	// **参数解释**：是否支持失败重试。 **取值范围**：可选值如下：   - false：不支持。   - true：支持。
	SupportRetry *bool `json:"supportRetry,omitempty"`

	// **参数解释**：保留网段。
	ReservedNetworkCidr *[]string `json:"reservedNetworkCidr,omitempty"`
}

func (o PoolScopePlugin) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PoolScopePlugin struct{}"
	}

	return strings.Join([]string{"PoolScopePlugin", string(data)}, " ")
}
