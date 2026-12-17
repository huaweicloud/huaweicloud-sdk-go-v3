package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateResourceGroupAssociationAlarmTemplateRequest Request Object
type UpdateResourceGroupAssociationAlarmTemplateRequest struct {

	// **参数解释**： 资源分组ID，通过[[查询资源分组列表](https://support.huaweicloud.com/api-ces/ListResourceGroups.html)](tag:hc)[[查询资源分组列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListResourceGroups.html)](tag:hk)[[查询资源分组列表](https://support.huaweicloud.com/eu/api-ces/ListResourceGroups.html)](tag:hws_eu)[[查询资源分组列表](ListResourceGroups.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取资源分组ID。 **约束限制**： 不涉及 **取值范围**： 以\"rg\"开头，后面跟着22个字母或数字 **默认取值**： 不涉及
	GroupId string `json:"group_id"`

	Body *AsyncAssociateRgAndTemplatesReq `json:"body,omitempty"`
}

func (o UpdateResourceGroupAssociationAlarmTemplateRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateResourceGroupAssociationAlarmTemplateRequest struct{}"
	}

	return strings.Join([]string{"UpdateResourceGroupAssociationAlarmTemplateRequest", string(data)}, " ")
}
