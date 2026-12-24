package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ChangeListenerTagsRequest Request Object
type ChangeListenerTagsRequest struct {

	// **参数解释**： 监听器ID。获取方式请参见[查询监听器列表](ListListeners.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	ListenerId string `json:"listener_id"`

	Body *ChangeListenerTagsRequestBody `json:"body,omitempty"`
}

func (o ChangeListenerTagsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ChangeListenerTagsRequest struct{}"
	}

	return strings.Join([]string{"ChangeListenerTagsRequest", string(data)}, " ")
}
