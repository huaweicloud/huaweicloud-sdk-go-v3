package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateLoadbalancerAutoscalingOption **参数解释**： 弹性扩缩容配置信息。负载均衡器开启弹性扩缩容后，可根据负载情况自动调整负载均衡器的规格。  **约束限制**： - 仅当项目白名单放开后该字段才有效 - 开启弹性扩缩容后，l4_flavor_id和l7_flavor_id表示该LB实例弹性规格的上限。  **取值范围**： 不涉及  **默认取值**： 不涉及  [> 该字段已经废弃，但仍然保留兼容性支持，建议不要使用该字段。如果传入该字段，创建的弹性实例将会有保底规格并产生对应保底规格的费用。](tag:cmcc,ctc,dc2,dt,fcs_arm,fcs_dt,fm,h3dc,hcs,hcso_dt,HEC,hk_sbc,hk_tm,hws,hws_hk,hws_ocb,hws_test,kvm,nohcs,ocb,ct,sbc,sfsturb,tlf,tlf_test,tm)  [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b)
type UpdateLoadbalancerAutoscalingOption struct {

	// **参数解释**： 当前负载均衡器是否开启弹性扩缩容。  **约束限制**： 不涉及  **取值范围**： - true：开启。 - false：不开启。  **默认取值**： 不涉及
	Enable bool `json:"enable"`

	// **参数解释**： 弹性扩缩容的最小七层规格ID（规格类型L7_elastic），获取方式请参见[查询规格列表](ListFlavors.xml)。  **约束限制**： 有七层监听器时，该字段不能为空。  **取值范围**： 不涉及  **默认取值**： 不涉及
	MinL7FlavorId *string `json:"min_l7_flavor_id,omitempty"`
}

func (o UpdateLoadbalancerAutoscalingOption) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateLoadbalancerAutoscalingOption struct{}"
	}

	return strings.Join([]string{"UpdateLoadbalancerAutoscalingOption", string(data)}, " ")
}
