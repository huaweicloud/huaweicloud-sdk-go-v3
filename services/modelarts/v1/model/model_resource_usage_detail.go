package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResourceUsageDetail struct {

	// **参数解释：** 部署名称。 **取值范围：** 不涉及。
	DeploymentName *string `json:"deployment_name,omitempty"`

	// **参数解释：** 部署ID。 **取值范围：** 不涉及。
	DeploymentId *string `json:"deployment_id,omitempty"`

	// **参数解释：** 资源池ID。 **取值范围：** 不涉及。
	PoolId *string `json:"pool_id,omitempty"`

	// **参数解释：** 资源池名称。 **取值范围：** 不涉及。
	PoolName *string `json:"pool_name,omitempty"`

	// **参数解释：** 部署状态。 **取值范围：** - DEPLOYING：部署中。 - FAILED：失败。 - STOPPED：停止。 - RUNNING：运行中。 - DELETING：删除中。 - STOPPING：停止中。 - CONCERNING：告警。 - UPGRADING：升级中。 - ERROR：异常。 - INTERRUPTING：中断中。
	Status *string `json:"status,omitempty"`

	Resources *ResourceSummary `json:"resources,omitempty"`
}

func (o ResourceUsageDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceUsageDetail struct{}"
	}

	return strings.Join([]string{"ResourceUsageDetail", string(data)}, " ")
}
