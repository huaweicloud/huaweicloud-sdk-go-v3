package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListRulesRequest Request Object
type ListRulesRequest struct {

	// **参数解释：** 语言，决定响应以哪种语言返回。 **约束限制：** 不涉及。 **取值范围：** - zh-cn：中文。 - en-us：英文。 **默认取值：** zh-cn。
	XLanguage *string `json:"X-Language,omitempty"`

	// 规则对应的语言
	RuleLanguages *string `json:"rule_languages,omitempty"`

	// 缺陷等级，0致命，1严重，2一般，3提示
	RuleSeverity *string `json:"rule_severity,omitempty"`

	// 分页索引，偏移量
	Offset *int32 `json:"offset,omitempty"`

	// 每页显示的数量
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListRulesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListRulesRequest struct{}"
	}

	return strings.Join([]string{"ListRulesRequest", string(data)}, " ")
}
