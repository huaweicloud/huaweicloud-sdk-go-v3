package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowMasterSlavePoolRequest Request Object
type ShowMasterSlavePoolRequest struct {

	// **参数解释**： 后端服务器组ID。获取方式可参见[查询后端服务器组列表](ListPools.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	PoolId string `json:"pool_id"`
}

func (o ShowMasterSlavePoolRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowMasterSlavePoolRequest struct{}"
	}

	return strings.Join([]string{"ShowMasterSlavePoolRequest", string(data)}, " ")
}
