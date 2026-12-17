package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type NetworkUpdateLabels struct {

	// **参数解释**：网络所在的工作空间ID。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	OsModelartsWorkspaceId *string `json:"os.modelarts/workspace.id,omitempty"`
}

func (o NetworkUpdateLabels) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkUpdateLabels struct{}"
	}

	return strings.Join([]string{"NetworkUpdateLabels", string(data)}, " ")
}
