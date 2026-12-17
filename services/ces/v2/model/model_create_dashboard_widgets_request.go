package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateDashboardWidgetsRequest Request Object
type CreateDashboardWidgetsRequest struct {

	// **参数解释**： 监控看板ID，通过[[查询监控看板列表](https://support.huaweicloud.com/api-ces/ListDashboardInfos.html)](tag:hc)[[查询监控看板列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListDashboardInfos.html)](tag:hk)[[查询监控看板列表](https://support.huaweicloud.com/eu/api-ces/ListDashboardInfos.html)](tag:hws_eu)[[查询监控看板列表](ListDashboardInfos.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取监控看板ID。 **约束限制**： 不涉及。 **取值范围**： 以db开头，包含22个字母和数字，长度为24个字符。 **默认取值**： 不涉及。
	DashboardId string `json:"dashboard_id"`

	// **参数解释**： 创建监控视图请求体。 **约束限制**： 包含的监控视图对象个数为1到100。
	Body *[]BaseWidgetInfo `json:"body,omitempty"`
}

func (o CreateDashboardWidgetsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateDashboardWidgetsRequest struct{}"
	}

	return strings.Join([]string{"CreateDashboardWidgetsRequest", string(data)}, " ")
}
