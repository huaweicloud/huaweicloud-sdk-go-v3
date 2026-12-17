package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateClusterRequestBody 创建集群发起的请求的请求体对象。
type CreateClusterRequestBody struct {

	// **参数解释**：集群名称。 **约束限制**：必选，不允许空白；创建后不可修改；名称会用作主机名，因此不允许包含下划线。 **取值范围**：长度 4-64 个字符，以字母开头，只允许字母、数字和连字符。 **默认取值**：不涉及。
	ClusterName string `json:"cluster_name"`

	Datastore *Datastore `json:"datastore"`

	// **参数解释**：集群所在可用区，多可用区部署时用逗号分隔多个可用区编码。 **约束限制**：必选，不允许空白；取值必须是当前 region 下已纳管的可用区。 本接口不支持指定节点级可用区，多可用区部署时节点落位由控制台编排，开放 API 侧按控制台使用的可用区编码传入。 **取值范围**：单个可用区编码，或多个以逗号分隔的可用区编码；编码以字母开头，只含字母、数字、点、下划线和连字符。 **默认取值**：不涉及。
	AvailabilityZone string `json:"availability_zone"`

	// 网络信息列表。
	Nics []Nics `json:"nics"`

	ClusterInfo *ClusterInfoBody `json:"cluster_info"`

	// **参数解释**：企业项目ID。 **约束限制**：可选。个人账号无企业项目时无需传入；取值须为已存在的企业项目ID。 **取值范围**：长度 0-255，匹配 ^[a-zA-Z0-9_-]{0,255}$；取 0 表示 default 企业项目。 **默认取值**：0，即 default 企业项目。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**：虚拟私有云ID。 **约束限制**：必选，不允许空白；须为 UUID 且在当前账号下真实存在，否则返回 VPC 不存在。 **取值范围**：UUID 字符串。 **默认取值**：不涉及。
	VpcId string `json:"vpc_id"`

	// **参数解释**：数据库管理员账号 admin 的初始密码，由调用方在创建集群时设置。 **约束限制**：doris、starrocks、clickhouse 必选，必须同时包含大写字母、小写字母、数字， 以及 $ @ ! % * ? & . _ { } ( ) + = ^ < > 中的至少一个特殊字符； hbase 引擎无需传入。 **取值范围**：长度 8-16 个字符。 **默认取值**：不涉及。
	Dbuserpwd *string `json:"dbuserpwd,omitempty"`

	// 标签列表。创建集群时最多 20 个，创建接口会校验数量、键是否重复以及键值的长度与字符集。 键名不能以 _sys_ 开头。
	Tags *[]ResourceTag `json:"tags,omitempty"`
}

func (o CreateClusterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterRequestBody struct{}"
	}

	return strings.Join([]string{"CreateClusterRequestBody", string(data)}, " ")
}
