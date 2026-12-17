package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateHraRequestBody HRA修改请求对象
type UpdateHraRequestBody struct {

	// **参数解释：** 工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。 **取值范围：** - 0：默认空间ID - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml) **约束限制：** 不涉及。 **默认取值：** 不涉及。
	WorkspaceId string `json:"workspace_id"`

	// **参数解释：** HRA规则列表。 **约束限制：** 不涉及。
	HraRules []HraRuleUpdateRequest `json:"hra_rules"`

	// **参数解释：** 用户控制的启用/禁用开关。 **取值范围：** true表示禁用，false表示启用 **约束限制：** 不涉及。 **默认取值：** 不涉及。
	Disable *bool `json:"disable,omitempty"`

	// **参数解释：** 最小副本数。 **取值范围：** 1~128（由于当前版本不会进行实质扩缩，因此该配置值无效）。 **约束限制：** 不涉及。 **默认取值：** 1。
	MinReplicas *int32 `json:"min_replicas,omitempty"`

	// **参数解释：** 最大副本数。 **取值范围：** 1~128（由于当前版本不会进行实质扩缩，因此该配置值无效）。 **约束限制：** 不涉及。 **默认取值：** 128。
	MaxReplicas *int32 `json:"max_replicas,omitempty"`

	// **参数解释：** 扩缩容时间窗。 **取值范围：** 不涉及。 **约束限制：** 不涉及。 **默认取值：** 300（由于当前版本不会进行实质扩缩，因此该配置值无效）。
	ScaleWindow *int32 `json:"scale_window,omitempty"`
}

func (o UpdateHraRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateHraRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateHraRequestBody", string(data)}, " ")
}
