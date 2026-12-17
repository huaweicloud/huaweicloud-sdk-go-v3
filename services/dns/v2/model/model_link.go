package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Link **参数解释：** 指向当前资源的链接。 **取值范围：** 不涉及。
type Link struct {

	// **参数解释：** 当前资源的链接。 **取值范围：** 不涉及。
	Self *string `json:"self,omitempty"`
}

func (o Link) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Link struct{}"
	}

	return strings.Join([]string{"Link", string(data)}, " ")
}
