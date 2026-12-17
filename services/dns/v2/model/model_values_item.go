package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ValuesItem **参数解释：** 版本对象。
type ValuesItem struct {

	// **参数解释：** 所有版本列表。 该字段为数组，每个元素为一个API版本信息，包含版本号、版本状态及指向该版本的URL链接等。
	Values *[]ListApiVersionsItem `json:"values,omitempty"`
}

func (o ValuesItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ValuesItem struct{}"
	}

	return strings.Join([]string{"ValuesItem", string(data)}, " ")
}
