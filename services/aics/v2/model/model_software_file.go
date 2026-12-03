package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type SoftwareFile struct {

	// **参数解释**: 软件中的文件名。 **取值范围**: 只能由英文字母、数字及“_”、“-”、“.”组成，且长度为1-128。
	Name string `json:"name"`

	// **参数解释**: 软件中的文件类型，如HDK包括的类型有driver/firmware/mcu。 **取值范围**: 只能由英文字母、数字及“_”、“-”、“.”组成，且长度为1-64。
	Type string `json:"type"`
}

func (o SoftwareFile) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SoftwareFile struct{}"
	}

	return strings.Join([]string{"SoftwareFile", string(data)}, " ")
}
