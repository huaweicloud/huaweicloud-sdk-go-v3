package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterInstancesResponse Response Object
type ListClusterInstancesResponse struct {

	// **参数解释**：集群实例明细列表。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-1024。 **默认取值**：不涉及，无实例时返回空数组。
	ClusterInstanceDetails *[]ClusterInstanceDetail `json:"cluster_instance_details,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListClusterInstancesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterInstancesResponse struct{}"
	}

	return strings.Join([]string{"ListClusterInstancesResponse", string(data)}, " ")
}
