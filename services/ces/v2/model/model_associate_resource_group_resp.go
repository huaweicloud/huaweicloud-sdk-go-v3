package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssociateResourceGroupResp 单个资源分组关联信息
type AssociateResourceGroupResp struct {

	// **参数解释**： 资源分组ID，通过[[查询资源分组列表](https://support.huaweicloud.com/api-ces/ListResourceGroups.html)](tag:hc)[[查询资源分组列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListResourceGroups.html)](tag:hk)[[查询资源分组列表](https://support.huaweicloud.com/eu/api-ces/ListResourceGroups.html)](tag:hws_eu)[[查询资源分组列表](ListResourceGroups.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取资源分组ID。 **约束限制**： 不涉及。  **取值范围**： 以rg开头，后跟22位由字母或数字组成的字符串。长度为2到24个字符。       **默认取值**： 不涉及。
	ResourceGroupId *string `json:"resource_group_id,omitempty"`

	// **参数解释**： 资源分组的名称。  **约束限制**： 不涉及 **取值范围**： 只能为字母、数字、汉字、-或_，长度为1到128个字符。 **默认取值**： 不涉及
	ResourceGroupName *string `json:"resource_group_name,omitempty"`
}

func (o AssociateResourceGroupResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateResourceGroupResp struct{}"
	}

	return strings.Join([]string{"AssociateResourceGroupResp", string(data)}, " ")
}
