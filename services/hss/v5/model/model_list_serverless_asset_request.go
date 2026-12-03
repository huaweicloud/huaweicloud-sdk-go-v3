package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListServerlessAssetRequest Request Object
type ListServerlessAssetRequest struct {

	// **参数解释**: 企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。 如需查询所有企业项目下的资产请传参“all_granted_eps”。 **约束限制**: 开通企业项目功能后才需要配置企业项目ID参数。 **取值范围**: 字符长度1-256位 **默认取值**: 0，表示默认企业项目（default）。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**: 每页显示个数 **约束限制**: 不涉及 **取值范围**: 取值10-200 **默认取值**: 10
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 偏移量：指定返回记录的开始位置 **约束限制**: 不涉及 **取值范围**: 最小值0，最大值2000000 **默认取值**: 默认为0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**： 资产维度 **约束限制**： 不涉及 **取值范围**： - container: 容器维度 - pod: pod实例维度  **默认取值**： container
	Category string `json:"category"`

	// **参数解释**: 防护状态 **取值范围**: 字符长度0-32位，包含如下取值   - unprotect：未防护   - protecting：防护中   - abnormal_protection：防护异常   - degradation_protection：防护降级   - interruption_protection：防护中断  **默认取值**: 不涉及
	ProtectStatus *string `json:"protect_status,omitempty"`
}

func (o ListServerlessAssetRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListServerlessAssetRequest struct{}"
	}

	return strings.Join([]string{"ListServerlessAssetRequest", string(data)}, " ")
}
