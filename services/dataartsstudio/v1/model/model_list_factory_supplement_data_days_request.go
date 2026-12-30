package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFactorySupplementDataDaysRequest Request Object
type ListFactorySupplementDataDaysRequest struct {

	// 工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
	Workspace string `json:"workspace"`

	// 项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。  多project场景采用AK/SK认证的接口请求，则该字段必选。
	XProjectId *string `json:"X-Project-Id,omitempty"`

	// **参数解释**： 补数据实例名称。指定要查询天列表的目标补数据实例名称，可通过\"查询补数据实例列表\"接口获取。 **约束限制**： 不涉及。 **取值范围**： 长度为1~128个字符。 **默认取值**： 不涉及。
	InstanceName string `json:"instance_name"`

	// **参数解释**： 分页列表的起始页，指定返回第几页的数据。 **约束限制**： 不涉及。 **取值范围**： 大于等于0的整数。 **默认取值**： 0。
	Page *int32 `json:"page,omitempty"`

	// **参数解释**： 分页返回结果，指定每页最大记录数。 **约束限制**： 不涉及。 **取值范围**： 1~1000的整数。 **默认取值**： 20。
	Size *int32 `json:"size,omitempty"`
}

func (o ListFactorySupplementDataDaysRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFactorySupplementDataDaysRequest struct{}"
	}

	return strings.Join([]string{"ListFactorySupplementDataDaysRequest", string(data)}, " ")
}
