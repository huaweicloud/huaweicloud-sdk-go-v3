package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// EnterpriseProjectIdAndTags **参数解释**： 企业项目Id或标签信息。 **约束限制**： 不涉及。
type EnterpriseProjectIdAndTags struct {

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及。 **取值范围**： 由字母、数字、_和-组成，长度为1到128个字符。 **默认取值**： 不涉及。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	Tag *ResourceGroupTagRelation `json:"tag,omitempty"`
}

func (o EnterpriseProjectIdAndTags) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EnterpriseProjectIdAndTags struct{}"
	}

	return strings.Join([]string{"EnterpriseProjectIdAndTags", string(data)}, " ")
}
