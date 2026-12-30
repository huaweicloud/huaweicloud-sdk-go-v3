package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateClusterRequestBody **参数解释**：创建集群发起的请求的请求体对象。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type CreateClusterRequestBody struct {

	// **参数解释**：集群名称。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字及“-”组成，以英文字母开头，且长度为4-32个字符。 **默认取值**：不涉及
	ClusterName string `json:"cluster_name"`

	Datastore *Datastore `json:"datastore"`

	// **参数解释**：集群所在可用区。 **约束限制**：取值必须是当前region下已纳管的可用区。本接口不支持指定节点级可用区，多可用区部署时节点落位由控制台编排，开放API侧按控制台使用的可用区编码传入。 **取值范围**：不涉及 **默认取值**：不涉及
	AvailabilityZone string `json:"availability_zone"`

	// **参数解释**：网络信息列表。 **约束限制**：不涉及 **取值范围**：不涉及 **默认取值**：不涉及
	Nics []Nics `json:"nics"`

	ClusterInfo *ClusterInfoBody `json:"cluster_info"`

	// **参数解释**：企业项目ID。 **约束限制**：个人账号无企业项目时无需传入，取值必须为已存在的企业项目ID。 **取值范围**：只能由英文字母和数字组成，且长度为1-64个字符。取0表示default企业项目。 **默认取值**：0，即default企业项目。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**：虚拟私有云ID。 **约束限制**：不涉及 **取值范围**：必须为UUID且在当前账号下真实存在，否则返回VPC不存在。 **默认取值**：不涉及
	VpcId string `json:"vpc_id"`

	// **参数解释**：数据库管理员账号admin的初始密码，由调用方在创建集群时设置。 **约束限制**：Doris、StarRocks、ClickHouse必选，HBase引擎无需传入。 **取值范围**：必须同时包含大写字母、小写字母、数字以及$ @ ! % * ? & . _ { } ( ) + = ^ < >中的至少一个特殊字符，且长度为8-12个字符。 **默认取值**：不涉及
	Dbuserpwd *string `json:"dbuserpwd,omitempty"`

	// **参数解释**：标签列表。 **约束限制**：创建集群时最多设置20个标签，创建接口会校验数量、键是否重复以及键值的长度与字符集。 **取值范围**：不涉及 **默认取值**：不涉及
	Tags *[]ResourceTag `json:"tags,omitempty"`
}

func (o CreateClusterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterRequestBody struct{}"
	}

	return strings.Join([]string{"CreateClusterRequestBody", string(data)}, " ")
}
