package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAlarmTemplatesResponse Response Object
type BatchDeleteAlarmTemplatesResponse struct {

	// **参数解释**： 成功删除的告警模板ID列表，用于确认哪些告警模板已被成功删除。 **约束限制**： 列表长度1到100。
	TemplateIds    *[]string `json:"template_ids,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o BatchDeleteAlarmTemplatesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAlarmTemplatesResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteAlarmTemplatesResponse", string(data)}, " ")
}
