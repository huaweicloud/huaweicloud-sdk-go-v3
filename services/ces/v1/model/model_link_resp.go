package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type LinkResp struct {

	// **参数解释**： 当前API版本的引用地址。 **取值范围**： 长度为0到128的字符串。
	Href *string `json:"href,omitempty"`

	// **参数解释**： 当前API版本和被引用地址的关系。 **取值范围**： 固定为self。
	Rel *string `json:"rel,omitempty"`
}

func (o LinkResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "LinkResp struct{}"
	}

	return strings.Join([]string{"LinkResp", string(data)}, " ")
}
