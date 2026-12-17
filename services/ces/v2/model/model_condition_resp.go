package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ConditionResp **参数解释**： 匹配条件
type ConditionResp struct {

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **取值范围**： 由数字、字母和-组成，或者为0（默认企业项目ID）
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	InstanceName *CombResourceNameResp `json:"instance_name,omitempty"`

	Tag *ResourceGroupTagRelationResp `json:"tag,omitempty"`
}

func (o ConditionResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ConditionResp struct{}"
	}

	return strings.Join([]string{"ConditionResp", string(data)}, " ")
}
