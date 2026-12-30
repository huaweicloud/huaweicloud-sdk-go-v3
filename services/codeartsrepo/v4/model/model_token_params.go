package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TokenParams 创建令牌参数
type TokenParams struct {

	// **参数解释：** 令牌名称。 **取值范围：** 字符串长度不少于1，不超过1000。
	Name string `json:"name"`

	// **参数解释：** 令牌有效时长，单位为秒，会从当前时间开始计算。 **取值范围：** [900s, 86400s]，如果不传时默认86400。
	Duration *int32 `json:"duration,omitempty"`

	// **参数解释：** 令牌权限点。 **取值范围：** [download, push]。不传该参数时会默认同时赋值download、push，且该参数当前只支持同时传download、push。
	Scopes *[]string `json:"scopes,omitempty"`

	// **参数解释：** 令牌的描述。 **取值范围：** 字符串长度不少于1，不超过1000。
	Description *string `json:"description,omitempty"`
}

func (o TokenParams) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TokenParams struct{}"
	}

	return strings.Join([]string{"TokenParams", string(data)}, " ")
}
