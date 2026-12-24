package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteListenersResponse Response Object
type BatchDeleteListenersResponse struct {

	// **参数解释**： 批量删除任务ID。  **取值范围**： 不涉及。
	JobId *string `json:"job_id,omitempty"`

	// **参数解释**： 待删除的监听器ID列表。  **取值范围**： 不涉及。
	ListenerIds    *[]string `json:"listener_ids,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o BatchDeleteListenersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteListenersResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteListenersResponse", string(data)}, " ")
}
