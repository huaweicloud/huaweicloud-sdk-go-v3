package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteLoadbalancersResponse Response Object
type BatchDeleteLoadbalancersResponse struct {

	// **参数解释**： 请求ID。  **取值范围**： 由数字、小写字母和中划线（-）组成的字符串，自动生成。
	RequestId *string `json:"request_id,omitempty"`

	// **参数解释**： 批量删除任务ID。  **取值范围**： 不涉及。
	JobId *string `json:"job_id,omitempty"`

	// **参数解释**： 待删除的负载均衡器id列表。  **取值范围**： 不涉及。
	LoadbalancerIds *[]string `json:"loadbalancer_ids,omitempty"`
	HttpStatusCode  int       `json:"-"`
}

func (o BatchDeleteLoadbalancersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteLoadbalancersResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteLoadbalancersResponse", string(data)}, " ")
}
