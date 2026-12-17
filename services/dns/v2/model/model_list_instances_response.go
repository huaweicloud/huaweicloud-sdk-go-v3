package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListInstancesResponse Response Object
type ListInstancesResponse struct {

	// **参数解释：** 返回查询到的解析量资源实例。 该字段为数组，每个元素包含公网域名ID、公网记录集ID及VPC ID等。
	Instances      *[]ResolutionInstances `json:"instances,omitempty"`
	HttpStatusCode int                    `json:"-"`
}

func (o ListInstancesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListInstancesResponse struct{}"
	}

	return strings.Join([]string{"ListInstancesResponse", string(data)}, " ")
}
