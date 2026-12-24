package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteMasterSlavePoolRequest Request Object
type DeleteMasterSlavePoolRequest struct {

	// **参数解释**： 后端服务器组ID。获取方式请参见[查询后端服务器组列表](ListPools.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	PoolId string `json:"pool_id"`
}

func (o DeleteMasterSlavePoolRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteMasterSlavePoolRequest struct{}"
	}

	return strings.Join([]string{"DeleteMasterSlavePoolRequest", string(data)}, " ")
}
