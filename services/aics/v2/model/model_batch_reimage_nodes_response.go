package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchReimageNodesResponse Response Object
type BatchReimageNodesResponse struct {

	// **参数解释** : 批量操作的ID。 **取值范围** : 不涉及。
	BatchId *string `json:"batch_id,omitempty"`

	// **参数解释** : 操作列表。 **取值范围** : 不涉及。
	Operations     *[]Operation `json:"operations,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o BatchReimageNodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchReimageNodesResponse struct{}"
	}

	return strings.Join([]string{"BatchReimageNodesResponse", string(data)}, " ")
}
