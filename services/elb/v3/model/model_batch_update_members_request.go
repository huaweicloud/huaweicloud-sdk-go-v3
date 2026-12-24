package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateMembersRequest Request Object
type BatchUpdateMembersRequest struct {

	// **参数解释**： 后端服务器组ID。获取方式请参见[查询后端服务器组列表](ListPools.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	PoolId string `json:"pool_id"`

	Body *BatchUpdateMembersRequestBody `json:"body,omitempty"`
}

func (o BatchUpdateMembersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateMembersRequest struct{}"
	}

	return strings.Join([]string{"BatchUpdateMembersRequest", string(data)}, " ")
}
