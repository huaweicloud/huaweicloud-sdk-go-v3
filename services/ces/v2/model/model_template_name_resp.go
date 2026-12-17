package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TemplateNameResp **参数解释**： 告警模板的名称。 **取值范围**： 可包含字母、数字、汉字、_、-、(、)、.、空格，长度为1到128个字符。
type TemplateNameResp struct {
}

func (o TemplateNameResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TemplateNameResp struct{}"
	}

	return strings.Join([]string{"TemplateNameResp", string(data)}, " ")
}
