package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type BatchDeleteEnlargeFailedNodesRequestBody struct {

	// **参数解释：** 节点ID。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	NodeId string `json:"node_id"`
}

func (o BatchDeleteEnlargeFailedNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteEnlargeFailedNodesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteEnlargeFailedNodesRequestBody", string(data)}, " ")
}
