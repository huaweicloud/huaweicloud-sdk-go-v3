package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteEnlargeFailedNodesRequest Request Object
type BatchDeleteEnlargeFailedNodesRequest struct {

	// **参数解释：** 实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	InstanceId string `json:"instance_id"`

	Body *BatchDeleteEnlargeFailedNodesRequestBody `json:"body,omitempty"`
}

func (o BatchDeleteEnlargeFailedNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteEnlargeFailedNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteEnlargeFailedNodesRequest", string(data)}, " ")
}
