package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateEventsRequestBody 请求参数。
type CreateEventsRequestBody struct {

	// **参数解释**： 事件名称，可输入自定义的事件名称，或输入系统事件的事件ID。例如弹性云服务器的系统事件删除虚拟机，对应的event_name为deleteServer。各云服务支持的系统事件请参阅事件监控支持的事件说明[[支持事件的服务列表](https://support.huaweicloud.com/api-ces/ces_01_0054.html)](tag:hc)[[支持事件的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_01_0054.html)](tag:hk)[[支持事件的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_01_0054.html)](tag:hws_eu)[[支持事件的服务列表](ces_01_0054.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 必须以字母开头，只能包含0-9/a-z/A-Z/_，长度为1~64个字符。 **默认取值**： 不涉及
	EventName string `json:"event_name"`

	// **参数解释**： 事件来源。 如果是自定义事件，参数值格式为service.item，如SYS.ECS（弹性云服务器），用户根据需要自行配置，中间使用“.”符号隔开。 如果是系统事件，事件来源为云服务的命名空间，各云服务的命名空间请参阅事件监控支持的事件说明[[支持事件的服务列表](https://support.huaweicloud.com/api-ces/ces_01_0054.html)](tag:hc)[[支持事件的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_01_0054.html)](tag:hk)[[支持事件的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_01_0054.html)](tag:hws_eu)[[支持事件的服务列表](ces_01_0054.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 格式为service.item，如SYS.ECS（弹性云服务器），根据实际情况自定义配置。 service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，service.item 长度为[0,32]个字符。如果传空，代表全部来源。 **默认取值**： 不涉及
	EventSource string `json:"event_source"`

	// **参数解释**： 事件发生时间。UNIX时间戳，单位毫秒。 **约束限制**： 因为客户端到服务器端有延时，因此插入数据的时间戳应该在[当前时间-1小时+10秒，当前时间+10分钟-10秒]区间内，保证到达服务器时不会因为传输时延造成数据不能插入数据库。 **取值范围**： 插入数据的时间戳应该在[当前时间-1小时+10秒，当前时间+10分钟-10秒]区间内。 **默认取值**： 不涉及
	Time int64 `json:"time"`

	Detail *EventItemDetail `json:"detail"`
}

func (o CreateEventsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateEventsRequestBody struct{}"
	}

	return strings.Join([]string{"CreateEventsRequestBody", string(data)}, " ")
}
