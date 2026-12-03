package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// FeatureConfigInfo 特性配置信息
type FeatureConfigInfo struct {

	// **参数解释**: 特性配置ID。 **取值范围**: 不涉及
	Id *string `json:"id,omitempty"`

	// **参数解释**: 服务名称。 **取值范围**:  - AICS
	Service *string `json:"service,omitempty"`

	// **参数解释**: 租户Domain ID。 **取值范围**: 不涉及
	DomainId *string `json:"domain_id,omitempty"`

	// **参数解释**: 特性配置名称。 **取值范围**: 不涉及
	Feature *string `json:"feature,omitempty"`

	// **参数解释**: 特性配置的开关。 **取值范围**:  - true - false
	Switch *bool `json:"switch,omitempty"`

	// **参数解释**:  特性配置取值类型。 **取值范围**:    - BOOL  - INT  - LIST  - VARCHAR
	Type *string `json:"type,omitempty"`

	// **参数解释**:  特性配置取值。 **取值范围**: 不涉及
	Value *string `json:"value,omitempty"`

	// **参数解释**:  特性配置描述。 **取值范围**: 不涉及
	Description *string `json:"description,omitempty"`
}

func (o FeatureConfigInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FeatureConfigInfo struct{}"
	}

	return strings.Join([]string{"FeatureConfigInfo", string(data)}, " ")
}
