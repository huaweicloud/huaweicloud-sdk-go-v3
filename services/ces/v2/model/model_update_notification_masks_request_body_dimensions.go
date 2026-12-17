package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateNotificationMasksRequestBodyDimensions struct {

	// **参数解释**： 资源维度名，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。 **约束限制**： 不涉及。 **取值范围**： 长度为1到32个字符。 **默认取值**： 不涉及。
	Name string `json:"name"`

	// **参数解释**： 资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。全部资源用 * 表示。 **约束限制**： 不涉及。 **取值范围**： 长度为1到256个字符。 **默认取值**： 不涉及。
	Value string `json:"value"`
}

func (o UpdateNotificationMasksRequestBodyDimensions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNotificationMasksRequestBodyDimensions struct{}"
	}

	return strings.Join([]string{"UpdateNotificationMasksRequestBodyDimensions", string(data)}, " ")
}
