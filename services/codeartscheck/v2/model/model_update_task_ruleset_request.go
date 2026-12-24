package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateTaskRulesetRequest Request Object
type UpdateTaskRulesetRequest struct {

	// **参数解释：** 语言，决定响应以哪种语言返回。 **约束限制：** 不涉及。 **取值范围：** - zh-cn：中文。 - en-us：英文。 **默认取值：** zh-cn。
	XLanguage *string `json:"X-Language,omitempty"`

	// 任务ID
	TaskId string `json:"task_id"`

	// **参数解释：** 规则集信息。 **约束限制：** 不涉及。
	Body *[]UpdateTaskRulesetItem `json:"body,omitempty"`
}

func (o UpdateTaskRulesetRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateTaskRulesetRequest struct{}"
	}

	return strings.Join([]string{"UpdateTaskRulesetRequest", string(data)}, " ")
}
