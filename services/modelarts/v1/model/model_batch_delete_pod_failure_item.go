package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeletePodFailureItem **参数解释：** 批量删除失败的pod ID、错误码和错误信息。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
type BatchDeletePodFailureItem struct {

	// **参数解释：** 删除失败的pod ID。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	PodId *string `json:"pod_id,omitempty"`

	// **参数解释：** 错误码。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ErrorCode *string `json:"error_code,omitempty"`

	// **参数解释：** 错误信息。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ErrorMsg *string `json:"error_msg,omitempty"`
}

func (o BatchDeletePodFailureItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePodFailureItem struct{}"
	}

	return strings.Join([]string{"BatchDeletePodFailureItem", string(data)}, " ")
}
