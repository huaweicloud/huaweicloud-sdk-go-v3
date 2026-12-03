package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountHypernodesByTagResponse Response Object
type CountHypernodesByTagResponse struct {

	// **参数解释**: 满足过滤条件的资源实例总数。 **取值范围**: 大于等于 0 的整数。
	TotalCount     *int32 `json:"total_count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o CountHypernodesByTagResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountHypernodesByTagResponse struct{}"
	}

	return strings.Join([]string{"CountHypernodesByTagResponse", string(data)}, " ")
}
