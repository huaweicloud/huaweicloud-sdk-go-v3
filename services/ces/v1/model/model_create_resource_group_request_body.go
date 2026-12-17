package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateResourceGroupRequestBody 创建资源分组，请求参数。
type CreateResourceGroupRequestBody struct {

	// **参数解释**： 资源分组的名称。 **取值范围**： 只能为字母、数字、汉字、-或_，长度为1~128个字符。
	GroupName string `json:"group_name"`

	// **参数解释**： 手动创建时的资源详情。 **约束限制**： 不超过1000个资源。
	Resources *[]CreateResourceGroup `json:"resources,omitempty"`

	// **参数解释**： 资源分组添加资源方式，非必填，不传为手动添加。 **约束限制**： type为EPS时relation_ids必传，type为TAG时tags必传。 **取值范围**： 取值只能为EPS（同步企业项目），TAG（标签动态匹配）。 **默认取值**： 不涉及
	Type *string `json:"type,omitempty"`

	// **参数解释**： 该资源分组内包含的资源来源的企业项目ID。 **约束限制**： type为EPS时必传，不超过50个企业项目ID。
	RelationIds *[]string `json:"relation_ids,omitempty"`

	// **参数解释**： 标签动态匹配时的关联标签。 **约束限制**： 不超过50个标签。 > type为TAG时必传。若不传可以正常创建资源分组，但资源分组不会自动按标签同步资源。
	Tags *[]ResourceGroupTagRelation `json:"tags,omitempty"`

	// **参数解释**： 资源分组归属企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 由数字、字母和-组成，或者为0（默认企业项目ID）。 **默认取值**： 不涉及
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`
}

func (o CreateResourceGroupRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResourceGroupRequestBody struct{}"
	}

	return strings.Join([]string{"CreateResourceGroupRequestBody", string(data)}, " ")
}
