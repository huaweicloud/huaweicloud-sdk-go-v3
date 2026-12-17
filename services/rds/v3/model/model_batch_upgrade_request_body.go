package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpgradeRequestBody 批量升级实例小版本的请求体。
type BatchUpgradeRequestBody struct {

	// **参数解释**： 待升级的实例ID列表。 **约束限制**： 单次最多 50 个实例。 **取值范围**： 实例ID，长度为 36 个字符。 **默认取值**： 无。
	InstanceIds []string `json:"instance_ids"`

	// **参数解释**： 目标小版本号。 **约束限制**： 仅 RDS for PostgreSQL 实例支持；仅当实例支持指定小版本升级时生效。 **取值范围**： 格式为 x.y.z，例如 16.6.241100。 **默认取值**： 不传时默认升级到当前大版本的最新小版本。
	TargetVersion *string `json:"target_version,omitempty"`

	// **参数解释**： 是否延迟升级。 **取值范围**： - true：在可维护时间段内升级。 - false：立即升级。 **默认取值**： false。
	Delay *bool `json:"delay,omitempty"`
}

func (o BatchUpgradeRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpgradeRequestBody struct{}"
	}

	return strings.Join([]string{"BatchUpgradeRequestBody", string(data)}, " ")
}
