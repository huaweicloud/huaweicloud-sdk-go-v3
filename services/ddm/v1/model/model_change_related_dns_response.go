package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ChangeRelatedDnsResponse Response Object
type ChangeRelatedDnsResponse struct {

	// **参数解释**：  工作流ID。  **取值范围**：  不涉及。
	JobId          *string `json:"job_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ChangeRelatedDnsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ChangeRelatedDnsResponse struct{}"
	}

	return strings.Join([]string{"ChangeRelatedDnsResponse", string(data)}, " ")
}
