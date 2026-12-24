package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRulesetRequest Request Object
type CreateRulesetRequest struct {

	// **参数解释：** 语言，决定响应以哪种语言返回。 **约束限制：** 不涉及。 **取值范围：** - zh-cn：中文。 - en-us：英文。 **默认取值：** zh-cn。
	XLanguage *string `json:"X-Language,omitempty"`

	Body *Ruleset `json:"body,omitempty"`
}

func (o CreateRulesetRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRulesetRequest struct{}"
	}

	return strings.Join([]string{"CreateRulesetRequest", string(data)}, " ")
}
