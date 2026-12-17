package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteInferDeploymentPodResponse Response Object
type BatchDeleteInferDeploymentPodResponse struct {

	// **参数解释：** 删除的Pod总数。 **约束限制：** 不涉及。 **取值范围：** [1, 50]。 **默认取值：** 不涉及。
	Total *int32 `json:"total,omitempty"`

	// **参数解释：** 删除成功的Pod数。 **约束限制：** 不涉及。 **取值范围：** [0, 50]。 **默认取值：** 不涉及。
	SuccessCount *int32 `json:"success_count,omitempty"`

	// **参数解释：** 删除失败的Pod数。 **约束限制：** 不涉及。 **取值范围：** [0, 50]。 **默认取值：** 不涉及。
	FailureCount *int32 `json:"failure_count,omitempty"`

	// **参数解释：** 删除成功的pod ID列表。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	SuccessItems *[]BatchDeletePodSuccessItem `json:"success_items,omitempty"`

	// **参数解释：** 删除失败的pod ID列表。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	FailureItems   *[]BatchDeletePodFailureItem `json:"failure_items,omitempty"`
	HttpStatusCode int                          `json:"-"`
}

func (o BatchDeleteInferDeploymentPodResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteInferDeploymentPodResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteInferDeploymentPodResponse", string(data)}, " ")
}
