package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowTaskDefectsRequest Request Object
type ShowTaskDefectsRequest struct {

	// **参数解释：** 语言，决定响应以哪种语言返回。 **约束限制：** 不涉及。 **取值范围：** - zh-cn：中文。 - en-us：英文。 **默认取值：** zh-cn。
	XLanguage *string `json:"X-Language,omitempty"`

	// 任务ID
	TaskId string `json:"task_id"`

	// 分页索引，偏移量
	Offset *int32 `json:"offset,omitempty"`

	// 每页显示的数量,每页最多显示100条
	Limit *int32 `json:"limit,omitempty"`

	// 问题状态筛选
	StatusIds *string `json:"status_ids,omitempty"`

	// 严重级别，0致命，1严重，2一般，3提示
	Severity *string `json:"severity,omitempty"`
}

func (o ShowTaskDefectsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowTaskDefectsRequest struct{}"
	}

	return strings.Join([]string{"ShowTaskDefectsRequest", string(data)}, " ")
}
