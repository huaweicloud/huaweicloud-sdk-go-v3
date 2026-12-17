package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Osvo **参数解释**：操作系统镜像信息。
type Osvo struct {

	// **参数解释**：操作系统名称和版本，如EulorOS 2.5。 **取值范围**：不涉及。
	Name *string `json:"name,omitempty"`
}

func (o Osvo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Osvo struct{}"
	}

	return strings.Join([]string{"Osvo", string(data)}, " ")
}
