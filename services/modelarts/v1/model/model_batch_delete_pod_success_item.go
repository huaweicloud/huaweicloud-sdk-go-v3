package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeletePodSuccessItem 批量删除成功的pod
type BatchDeletePodSuccessItem struct {

	// **参数解释：** 删除成功的pod ID。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	PodId *string `json:"pod_id,omitempty"`
}

func (o BatchDeletePodSuccessItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePodSuccessItem struct{}"
	}

	return strings.Join([]string{"BatchDeletePodSuccessItem", string(data)}, " ")
}
