package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateTemplateResourceGroupRelationsRequest Request Object
type UpdateTemplateResourceGroupRelationsRequest struct {

	// **参数解释**： 告警模板ID，通过[[查询告警模板列表](https://support.huaweicloud.com/api-ces/ListAlarmTemplates.html)](tag:hc)[[查询告警模板列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListAlarmTemplates.html)](tag:hk)[[查询告警模板列表](https://support.huaweicloud.com/eu/api-ces/ListAlarmTemplates.html)](tag:hws_eu)[[查询告警模板列表](ListAlarmTemplates.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取告警模板ID。  **约束限制**： 不涉及。 **取值范围**： 以at开头，后跟字母、数字，长度为2到64个字符。           **默认取值**： 不涉及。
	TemplateId string `json:"template_id"`

	Body *UpdateTemplateResourceGroupRelationsRequestBody `json:"body,omitempty"`
}

func (o UpdateTemplateResourceGroupRelationsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateTemplateResourceGroupRelationsRequest struct{}"
	}

	return strings.Join([]string{"UpdateTemplateResourceGroupRelationsRequest", string(data)}, " ")
}
