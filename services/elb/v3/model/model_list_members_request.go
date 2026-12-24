package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListMembersRequest Request Object
type ListMembersRequest struct {

	// **参数解释**： 后端服务器组ID。获取方式请参见[查询后端服务器组列表](ListPools.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	PoolId string `json:"pool_id"`

	// **参数解释**： 上一页最后一条记录的ID。  **约束限制**： - 必须与limit一起使用。 - 不指定时表示查询第一页。 - 该字段不允许为空或无效的ID。  **取值范围**： 不涉及  **默认取值**： 不涉及
	Marker *string `json:"marker,omitempty"`

	// **参数解释**： 每页返回的个数。  **约束限制**： 不涉及  **取值范围**： 0-2000  **默认取值**： 2000
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**： 是否反向查询。  **约束限制**： - 必须与limit一起使用。 - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。  **取值范围**： - true：查询上一页。 - false：查询下一页。  **默认取值**： false
	PageReverse *bool `json:"page_reverse,omitempty"`

	// **参数解释**： 后端服务器名称。注意：该名称并非ECS名称。 支持多值查询，查询条件格式：*name=xxx&name=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	Name *[]string `json:"name,omitempty"`

	// **参数解释**： 后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。 权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。 支持多值查询，查询条件格式：*weight=xxx&weight=xxx*。  **约束限制**： 不涉及  **取值范围**： 0-100  **默认取值**： 不涉及
	Weight *[]int32 `json:"weight,omitempty"`

	// **参数解释**： 后端服务器的管理状态。  **约束限制**： 不涉及  **取值范围**： - true：启用管理状态 - false：关闭管理状态  **默认取值**： 不涉及
	AdminStateUp *bool `json:"admin_state_up,omitempty"`

	// **参数解释**： 后端服务器所在子网的IPv4子网ID或IPv6子网ID。子网ID可通过VPC服务查询子网列表接口获取，IPv4子网取响应中的neutron_subnet_id。 支持多值查询，查询条件格式：*subnet_cidr_id=xxx&subnet_cidr_id=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	SubnetCidrId *[]string `json:"subnet_cidr_id,omitempty"`

	// **参数解释**： 后端服务器对应的IPv4或IPv6地址。 支持多值查询，查询条件格式：*address=xxx&address=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	Address *[]string `json:"address,omitempty"`

	// **参数解释**： 后端服务器业务端口号。 支持多值查询，查询条件格式：*protocol_port=xxx&protocol_port=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	ProtocolPort *[]int32 `json:"protocol_port,omitempty"`

	// **参数解释**： 后端服务器ID。 支持多值查询，查询条件格式：*id=xxx&id=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	Id *[]string `json:"id,omitempty"`

	// **参数解释**： 后端服务器的健康状态。 支持多值查询，查询条件格式：*operating_status=xxx&operating_status=xxx*。  **约束限制**： 不涉及  **取值范围**： - NO_MONITOR：后端服务器所在的服务器组没有开启健康检查。 - INITIAL：初始化中，表示负载均衡实例配置了健康检查，但查不到数据。 - ONLINE：后端服务器正常。 - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。 - UNKNOWN：未关联LB实例的pool下的member，或者创建后从未关联ECS的云服务器类型member，状态置为UNKNOWN。  **默认取值**： 不涉及
	OperatingStatus *[]string `json:"operating_status,omitempty"`

	// **参数解释**： 资源所属的企业项目ID。通过企业项目管理控制台获取。 支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。  **约束限制**： - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:members:list权限。 - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。  **取值范围**： 不涉及  **默认取值**： 不涉及  [不支持该字段，请勿使用。](tag:dt,hcso_dt)
	EnterpriseProjectId *[]string `json:"enterprise_project_id,omitempty"`

	// **参数解释**： 当前后端服务器的IP地址版本。  **约束限制**： 不涉及  **取值范围**： v4、v6。  **默认取值**： 不涉及
	IpVersion *[]string `json:"ip_version,omitempty"`

	// **参数解释**： 后端服务器的类型。  支持多值查询，查询条件格式：*member_type=xxx&member_type=xxx*。  **约束限制**： 不涉及  **取值范围**： - ip：跨VPC的member（IP类型的member）。 - instance：关联到ECS的member。  **默认取值**： 不涉及
	MemberType *[]string `json:"member_type,omitempty"`

	// **参数解释**： member关联的ECS实例ID，空表示跨VPC场景的member。 支持多值查询，查询条件格式：*instance_id=xxx&instance_id=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	InstanceId *[]string `json:"instance_id,omitempty"`

	// **参数解释**： 后端服务器的可用区。 支持多值查询，查询条件格式：*availability_zone=xxx&availability_zone=xxx*。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	AvailabilityZone *[]string `json:"availability_zone,omitempty"`
}

func (o ListMembersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListMembersRequest struct{}"
	}

	return strings.Join([]string{"ListMembersRequest", string(data)}, " ")
}
