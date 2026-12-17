package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowWorkloadStatisticsRequest Request Object
type ShowWorkloadStatisticsRequest struct {

	// **参数解释**：作业所属的资源池。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	PoolName string `json:"pool_name"`

	// **参数解释**：节点IP地址，用于过滤在该节点上运行的workload。支持多个IP，传递多个参数或用逗号分隔. **约束限制**：指定此参数时，不支持分页（limit/offset会被忽略）。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Hostip *[]string `json:"hostip,omitempty"`
}

func (o ShowWorkloadStatisticsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowWorkloadStatisticsRequest struct{}"
	}

	return strings.Join([]string{"ShowWorkloadStatisticsRequest", string(data)}, " ")
}
