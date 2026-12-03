package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteEnlargeFailedNodesResponse Response Object
type BatchDeleteEnlargeFailedNodesResponse struct {

	// **参数解释：** 任务ID。 **取值范围：** 不涉及。
	JobId          *string `json:"job_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o BatchDeleteEnlargeFailedNodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteEnlargeFailedNodesResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteEnlargeFailedNodesResponse", string(data)}, " ")
}
