package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClustersResponse Response Object
type ListClustersResponse struct {

	// **参数解释**：集群总数。 **取值范围**：大于等于0的整数。
	TotalCount *int32 `json:"total_count,omitempty"`

	// **参数解释**：集群摘要列表。 **取值范围**：数组元素个数为0-1024。
	Clusters *[]ClusterSummary `json:"clusters,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListClustersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClustersResponse struct{}"
	}

	return strings.Join([]string{"ListClustersResponse", string(data)}, " ")
}
