package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Extend struct {

	// **参数解释**：指标扩展字段。 **取值范围**：不涉及。
	Field *string `json:"field,omitempty"`

	// **参数解释**：指标扩展字段中文名称。 **取值范围**：不涉及。
	Cn *string `json:"cn,omitempty"`

	// **参数解释**：指标扩展字段中文描述。 **取值范围**：不涉及。
	DesCn *string `json:"des_cn,omitempty"`

	// **参数解释**：指标扩展字段英文名称。 **取值范围**：不涉及。
	En *string `json:"en,omitempty"`

	// **参数解释**：指标扩展字段英文描述。 **取值范围**：不涉及。
	DesEn *string `json:"des_en,omitempty"`

	// **参数解释**：指标扩展字段单位。 **取值范围**：不涉及。
	Unit *string `json:"unit,omitempty"`
}

func (o Extend) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Extend struct{}"
	}

	return strings.Join([]string{"Extend", string(data)}, " ")
}
