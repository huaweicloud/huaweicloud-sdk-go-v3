package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateDashboardRequestBody struct {

	// **参数解释**： 自定义监控看板名称。 **约束限制**： 不涉及。 **取值范围**： 长度为1到128个字符，只允许中文、英文、数字0-9、_和-。 **默认取值**： 不涉及。
	DashboardName *string `json:"dashboard_name,omitempty"`

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及。 **取值范围**： 只能包含小写字母、数字、“-”，可以自定义企业项目ID，长度为36个字符。也可以为0（代表默认企业项目ID）。 **默认取值**： 不涉及。
	EnterpriseId *string `json:"enterprise_id,omitempty"`

	// **参数解释**： 监控看板ID，如果需要从已有监控看板复制，该字段指定为待复制的监控看板ID，如果是新建监控看板，该字段置为空。通过[[查询监控看板列表](https://support.huaweicloud.com/api-ces/ListDashboardInfos.html)](tag:hc)[[查询监控看板列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListDashboardInfos.html)](tag:hk)[[查询监控看板列表](https://support.huaweicloud.com/eu/api-ces/ListDashboardInfos.html)](tag:hws_eu)[[查询监控看板列表](ListDashboardInfos.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取监控看板ID。 **约束限制**： 不涉及。 **取值范围**： 以db开头，包含22个字母和数字，长度为24个字符。 **默认取值**： 不涉及。
	DashboardId *string `json:"dashboard_id,omitempty"`

	// **参数解释**： 监控视图展示模式。 **约束限制**： 不涉及 **取值范围**： - 0：表示自定义坐标。 - 1：代表每行1个监控视图。 - 2：代表每行2个监控视图。 - 3：代表每行3个监控视图。 - 4：代表每行4个监控视图。 **默认取值**： 0
	RowWidgetNum *int32 `json:"row_widget_num,omitempty"`
}

func (o CreateDashboardRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateDashboardRequestBody struct{}"
	}

	return strings.Join([]string{"CreateDashboardRequestBody", string(data)}, " ")
}
