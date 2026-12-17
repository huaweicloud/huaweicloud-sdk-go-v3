package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowInferServiceExecutionRequest Request Object
type ShowInferServiceExecutionRequest struct {

	// **参数解释：** 服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。 **约束限制：** 不涉及。 **取值范围：** 服务ID。 **默认取值：** 不涉及。
	ServiceId string `json:"service_id"`

	// **参数解释：** 部署ID，在[创建服务](CreateInferService.xml)后会自动生成部署的名称，也可以通过[查询服务部署实例列表](ListInferDeploymentInstances.xml)获取。 **约束限制：** 不涉及。 **取值范围：** 部署ID。 **默认取值：** 不涉及。
	InstanceGroup string `json:"instance_group"`

	// **参数解释：** 实例名，在[创建服务](CreateInferService.xml)后由用户填写，也可以通过[查询服务部署实例列表](ListInferDeploymentInstances.xml)获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	InstanceName string `json:"instance_name"`

	// **参数解释：** Pod实例的名字，在[创建服务](CreateInferService.xml)后由K8S自动生成，也可以通过[查询服务部署的pod的列表](ListInferDeploymentPods.xml)获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	PodName string `json:"pod_name"`
}

func (o ShowInferServiceExecutionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowInferServiceExecutionRequest struct{}"
	}

	return strings.Join([]string{"ShowInferServiceExecutionRequest", string(data)}, " ")
}
