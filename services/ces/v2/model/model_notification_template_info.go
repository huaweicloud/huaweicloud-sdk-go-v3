package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NotificationTemplateInfo **参数解释**： 通知内容模板信息。 **约束限制**： 不涉及。 **取值范围**： 不涉及。 **默认取值**： 不涉及。
type NotificationTemplateInfo struct {

	// **参数解释**： 指标类型通知内容模板信息。 **约束限制**： 列表对象数量为0到8。
	MetricTemplateInfo []NotificationTemplate `json:"metric_template_info"`
}

func (o NotificationTemplateInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationTemplateInfo struct{}"
	}

	return strings.Join([]string{"NotificationTemplateInfo", string(data)}, " ")
}
