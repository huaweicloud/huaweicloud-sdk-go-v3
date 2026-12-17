package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowInferServiceExecutionResponse Response Object
type ShowInferServiceExecutionResponse struct {

	// **参数解释：** 资源池api-server地址。 **取值范围：** 不涉及。
	Endpoint *string `json:"endpoint,omitempty"`

	// **参数解释：** 待登录的容器名。 **取值范围：** 不涉及。
	PodName *string `json:"pod_name,omitempty"`

	// **参数解释：** pod状态。 **取值范围：** 不涉及。
	PodStatus *string `json:"pod_status,omitempty"`

	// **参数解释：** 待登录的容器名。 **取值范围：** 不涉及。
	ContainerName *string `json:"container_name,omitempty"`

	// **参数解释：** pod所在的namespace。 **取值范围：** 不涉及。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释：** 集群所属租户token。 **取值范围：** 不涉及。
	ClusterToken   *string `json:"cluster_token,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowInferServiceExecutionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowInferServiceExecutionResponse struct{}"
	}

	return strings.Join([]string{"ShowInferServiceExecutionResponse", string(data)}, " ")
}
