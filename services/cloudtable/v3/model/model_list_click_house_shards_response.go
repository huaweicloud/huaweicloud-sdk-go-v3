package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClickHouseShardsResponse Response Object
type ListClickHouseShardsResponse struct {

	// **参数解释**：逻辑集群节点信息列表。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-1024。 **默认取值**：不涉及，无数据时返回空数组。
	NodeInfo *[]ClickHouseNodeInfoBody `json:"node_info,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListClickHouseShardsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClickHouseShardsResponse struct{}"
	}

	return strings.Join([]string{"ListClickHouseShardsResponse", string(data)}, " ")
}
