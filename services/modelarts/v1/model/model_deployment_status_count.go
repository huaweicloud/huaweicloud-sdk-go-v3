package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type DeploymentStatusCount struct {

	// **参数解释：** 部署状态。 **取值范围：** - DEPLOYING：部署中。 - FAILED：失败。 - STOPPED：停止。 - RUNNING：运行中。 - DELETING：删除中。 - STOPPING：停止中。 - CONCERNING：告警。 - UPGRADING：升级中。 - ERROR：异常。 - INTERRUPTING：中断中。
	Status *string `json:"status,omitempty"`

	// **参数解释：** 该状态的部署数量 **取值范围：** 不涉及。
	Count *int32 `json:"count,omitempty"`
}

func (o DeploymentStatusCount) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeploymentStatusCount struct{}"
	}

	return strings.Join([]string{"DeploymentStatusCount", string(data)}, " ")
}
