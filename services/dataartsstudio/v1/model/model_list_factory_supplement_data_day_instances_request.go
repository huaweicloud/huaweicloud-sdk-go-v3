package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFactorySupplementDataDayInstancesRequest Request Object
type ListFactorySupplementDataDayInstancesRequest struct {

	// 工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
	Workspace string `json:"workspace"`

	// 项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。  多project场景采用AK/SK认证的接口请求，则该字段必选。
	XProjectId *string `json:"X-Project-Id,omitempty"`

	// **参数解释**： 补数据实例名称。指定要查询作业实例列表的目标补数据实例名称，可通过\"查询补数据实例列表\"接口获取。 **约束限制**： 不涉及。 **取值范围**： 长度为1~128个字符。 **默认取值**： 不涉及。
	InstanceName string `json:"instance_name"`

	// **参数解释**： 补数据业务日期，13位毫秒时间戳（当天0点）。可通过\"查询补数据实例的天列表\"接口获取。 **约束限制**： 不涉及。 **取值范围**： 13位毫秒时间戳，当天0点整。 **默认取值**： 不涉及。
	Day int64 `json:"day"`

	// **参数解释**： 时区偏移，用于按指定时区解释补数据业务日期。 **约束限制**： 必须传入。 **取值范围**： 形如+08:00的时区偏移，长度为1~6个字符，URL编码为%2B08:00。 **默认取值**： 不涉及。
	ZoneString string `json:"zone_string"`

	// **参数解释**： 实例运行状态，用于筛选指定状态的作业实例。 **约束限制**： 不涉及。 **取值范围**： 长度为0~32个字符，取值如下： - waiting：等待运行。 - running：运行中。 - success：运行成功。 - fail：运行失败。 - running-exception：运行异常。 - pause：暂停。 - manual-stop：取消。 - freeze：冻结。 - skip-by-depend：跳过。 不传入该参数时查询所有状态。 **默认取值**： 不涉及。
	Status *string `json:"status,omitempty"`

	// **参数解释**： 作业名称，用于筛选指定作业的实例。 **约束限制**： 不涉及。 **取值范围**： 长度为0~128个字符。 **默认取值**： 不涉及。
	JobName *string `json:"job_name,omitempty"`

	// **参数解释**： 分页列表的起始页，指定返回第几页的数据。 **约束限制**： 不涉及。 **取值范围**： 大于等于0的整数。 **默认取值**： 0。
	Page *int32 `json:"page,omitempty"`

	// **参数解释**： 分页返回结果，指定每页最大记录数。 **约束限制**： 不涉及。 **取值范围**： 1~1000的整数。 **默认取值**： 20。
	Size *int32 `json:"size,omitempty"`
}

func (o ListFactorySupplementDataDayInstancesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFactorySupplementDataDayInstancesRequest struct{}"
	}

	return strings.Join([]string{"ListFactorySupplementDataDayInstancesRequest", string(data)}, " ")
}
