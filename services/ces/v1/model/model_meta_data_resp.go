package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MetaDataResp 查询结果元数据信息，包括分页信息等。
type MetaDataResp struct {

	// **参数解释**： 当前返回结果条数。 **取值范围**: 0 - 2147483647
	Count *int32 `json:"count,omitempty"`

	// **参数解释**： 结果总条数。 **取值范围**： 0 - 2147483647
	Total *int32 `json:"total,omitempty"`

	// **参数解释**： 下一页开始的标记（告警规则ID），用于分页。当前响应中的marker，作为下一个请求的start参数。 **取值范围**： 以al开头，后跟22个数字或字母。字符长度为24。
	Marker *string `json:"marker,omitempty"`
}

func (o MetaDataResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MetaDataResp struct{}"
	}

	return strings.Join([]string{"MetaDataResp", string(data)}, " ")
}
