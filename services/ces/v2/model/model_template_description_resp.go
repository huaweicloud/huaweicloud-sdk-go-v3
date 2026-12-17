package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TemplateDescriptionResp **参数解释**： 告警模板的描述。 **取值范围**： 长度范围0到256。
type TemplateDescriptionResp struct {
}

func (o TemplateDescriptionResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TemplateDescriptionResp struct{}"
	}

	return strings.Join([]string{"TemplateDescriptionResp", string(data)}, " ")
}
