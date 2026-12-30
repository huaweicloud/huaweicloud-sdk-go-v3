package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListFactorySupplementDataDayInstancesResponse Response Object
type ListFactorySupplementDataDayInstancesResponse struct {

	// **参数解释**： 查询结果信息，成功时为success。 **取值范围**： 长度为0~512个字符。
	Msg *string `json:"msg,omitempty"`

	// **参数解释**： 该天的作业实例列表。 **取值范围**： 数组元素个数为0~1000个。
	Rows *[]SupplementDayInstance `json:"rows,omitempty"`

	// **参数解释**： 查询是否成功。 **取值范围**： true、false。
	Success *bool `json:"success,omitempty"`

	// **参数解释**： 该天的作业实例总数。 **取值范围**： 大于等于0的整数。
	Total          *int32 `json:"total,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListFactorySupplementDataDayInstancesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFactorySupplementDataDayInstancesResponse struct{}"
	}

	return strings.Join([]string{"ListFactorySupplementDataDayInstancesResponse", string(data)}, " ")
}
