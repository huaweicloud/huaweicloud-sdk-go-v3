package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MetaData **参数解释**： 查询结果元数据信息，包括分页信息等
type MetaData struct {

	// **参数解释**： 当前返回结果条数。  **取值范围**： 在[0,2147483647]区间内
	Count *int32 `json:"count,omitempty"`

	// **参数解释**： 总条数。  **取值范围**： 在[0,2147483647]区间内。
	Total *int32 `json:"total,omitempty"`

	// **参数解释**： 下一个开始的标记（告警模板ID），用于分页，当前响应体中的marker作为下一个请求的start参数。 如果当前页为最后一页，此参数为空。 **取值范围**： 以at开头，后跟字母、数字，长度最长为64。
	Marker *string `json:"marker,omitempty"`
}

func (o MetaData) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MetaData struct{}"
	}

	return strings.Join([]string{"MetaData", string(data)}, " ")
}
