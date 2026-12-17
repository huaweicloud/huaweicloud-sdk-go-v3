package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type OsVersion struct {

	// **参数解释**：系统镜像的名称。 **取值范围**：不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释**：系统镜像的服务到期时间。 **取值范围**：不涉及。
	EndOfService *string `json:"endOfService,omitempty"`
}

func (o OsVersion) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OsVersion struct{}"
	}

	return strings.Join([]string{"OsVersion", string(data)}, " ")
}
