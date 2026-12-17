package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeletePodRequestBody 批量删除pod请求body体
type BatchDeletePodRequestBody struct {

	// **参数解释：** 批量删除的pod ID列表。 **约束限制：** 0 < id个数 <= 50。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	PodIds []string `json:"pod_ids"`
}

func (o BatchDeletePodRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePodRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeletePodRequestBody", string(data)}, " ")
}
