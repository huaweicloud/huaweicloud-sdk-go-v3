package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowClusterDetailResponse Response Object
type ShowClusterDetailResponse struct {

	// **参数解释**：集群当前正在执行的动作，或最近一次失败后尚未清除的失败记录，用于判断集群是否处于变更中。 **取值范围**： - ADD_DISK：正在为集群增加磁盘（仅StarRocks支持） - RESIZING_DISK：正在扩容已有磁盘的容量 - RESIZING_FLAVOR：正在变更节点规格 - GROWING：正在扩容节点 - GROWING_CLUSTER_RESOURCES：正在创建冷热分离所需的资源 - SCALE_INING：正在缩容节点 - SHRINKING：缩容后正在进行数据迁移 - VIRTUAL_CLUSTER_UPDATING：正在变更虚拟集群配置（ClickHouse、Doris） - COPIER_TASK_EXECUTING：正在执行数据迁移任务（ClickHouse副本搬运） - MODIFY_MOVE_FACTOR：正在修改ClickHouse副本迁移系数 - DORIS_MODIFY_SETTING：正在修改Doris集群参数 - BACKING_UP_SNAPSHOT：正在创建备份 - RESTORING_SNAPSHOT：正在从备份恢复数据 - CREATING_CATALOG_CONNECT：正在创建外部Catalog连接 - DELETING_CATALOG_CONNECT：正在删除外部Catalog连接 - STORAGE_OPERATING：正在执行磁盘挂载、卸载等存储操作 - REBOOTING：正在重启节点 - RESTART_INSTANCE_ACTION：正在重启单个实例 - CREATING：集群仍在创建过程中 - ADD_DISK_FAILED：增加磁盘失败 - RESIZING_DISK_FAILURE：磁盘扩容失败 - RESIZING_FLAVOR_FAILURE：规格变更失败 - GROWING_CLUSTER_RESOURCES_FAILURE：冷热分离资源创建失败 - VIRTUAL_CLUSTER_UPDATING_FAILURE：虚拟集群配置变更失败 - MODIFY_MOVE_FACTOR_FAILED：副本迁移系数修改失败 - RESTART_INSTANCE_FAILURE：实例重启失败 - SHRINKING_FAILED：缩容或数据迁移失败 - CLUSTER_CREATE_ECS_FAILED：集群创建时ECS资源创建失败 - CLUSTER_CREATE_OBS_FAILED：集群创建时OBS资源创建失败 - CLUSTER_CREATE_PORT_FAILED：集群创建时端口申请失败 - CLUSTER_CREATE_SERVER_GROUP_FAILED：集群创建时云服务器组创建失败
	Actions *[]string `json:"actions,omitempty"`

	// **参数解释**：最近一次规格变更或磁盘容量变更成功/失败的节点数量。 **取值范围**：数组元素格式为：成功节点数,失败节点数，例如3,1表示成功3个节点、失败1个节点。仅当actions中包含RESIZING_FLAVOR_FAILURE或RESIZING_DISK_FAILURE时，该记录才有实际展示意义。未发生过变更或重新尝试变更成功时返回空数组。
	ActionsCount *[]string `json:"actions_count,omitempty"`

	// **参数解释**：集群的标签列表。 **取值范围**：数组元素为标签键值对，见ResourceTag。无标签时返回空数组。
	Tags *[]ResourceTag `json:"tags,omitempty"`

	// **参数解释**：集群ID。 **取值范围**：只能由英文字母、数字及“-”组成，且长度为1-64个字符。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：集群名称。 **取值范围**：只能由英文字母、数字及“-”组成，以英文字母开头，且长度为4-32个字符。
	ClusterName *string `json:"cluster_name,omitempty"`

	// **参数解释**：集群别名，用于控制台展示。 **取值范围**：只能由英文字母、数字及“-”组成，以英文字母开头，且长度为4-32个字符。集群未设置别名时不返回该字段。
	ClusterAlias *string `json:"cluster_alias,omitempty"`

	// **参数解释**：集群状态。 **取值范围**： - ACTIVE：运行中 - BUILD：创建中 - DELETE：已删除 - DOWN：不可用 - ERROR：异常 - PENDING_DELETE：删除中 - PENDING_UPDATE：变更中 - UNKNOWN：状态未知
	Status *ShowClusterDetailResponseStatus `json:"status,omitempty"`

	Datastore *ClusterDatastore `json:"datastore,omitempty"`

	// **参数解释**：集群所在可用区。 **取值范围**：不涉及
	AvailabilityZone *string `json:"availability_zone,omitempty"`

	// **参数解释**：集群创建时间。 **取值范围**：符合yyyy-MM-dd'T'HH:mm:ss格式的时间字符串。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释**：集群最近更新时间。 **取值范围**：符合yyyy-MM-dd'T'HH:mm:ss格式的时间字符串。
	UpdatedAt *string `json:"updated_at,omitempty"`

	// **参数解释**：虚拟私有云ID。 **取值范围**：不涉及
	VpcId *string `json:"vpc_id,omitempty"`

	// **参数解释**：子网ID。 **取值范围**：不涉及
	SubnetId *string `json:"subnet_id,omitempty"`

	// **参数解释**：安全组ID。 **取值范围**：不涉及
	SecurityGroupId *string `json:"security_group_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowClusterDetailResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowClusterDetailResponse struct{}"
	}

	return strings.Join([]string{"ShowClusterDetailResponse", string(data)}, " ")
}

type ShowClusterDetailResponseStatus struct {
	value string
}

type ShowClusterDetailResponseStatusEnum struct {
	ACTIVE         ShowClusterDetailResponseStatus
	BUILD          ShowClusterDetailResponseStatus
	DELETE         ShowClusterDetailResponseStatus
	DOWN           ShowClusterDetailResponseStatus
	ERROR          ShowClusterDetailResponseStatus
	PENDING_DELETE ShowClusterDetailResponseStatus
	PENDING_UPDATE ShowClusterDetailResponseStatus
	UNKNOWN        ShowClusterDetailResponseStatus
}

func GetShowClusterDetailResponseStatusEnum() ShowClusterDetailResponseStatusEnum {
	return ShowClusterDetailResponseStatusEnum{
		ACTIVE: ShowClusterDetailResponseStatus{
			value: "ACTIVE",
		},
		BUILD: ShowClusterDetailResponseStatus{
			value: "BUILD",
		},
		DELETE: ShowClusterDetailResponseStatus{
			value: "DELETE",
		},
		DOWN: ShowClusterDetailResponseStatus{
			value: "DOWN",
		},
		ERROR: ShowClusterDetailResponseStatus{
			value: "ERROR",
		},
		PENDING_DELETE: ShowClusterDetailResponseStatus{
			value: "PENDING_DELETE",
		},
		PENDING_UPDATE: ShowClusterDetailResponseStatus{
			value: "PENDING_UPDATE",
		},
		UNKNOWN: ShowClusterDetailResponseStatus{
			value: "UNKNOWN",
		},
	}
}

func (c ShowClusterDetailResponseStatus) Value() string {
	return c.value
}

func (c ShowClusterDetailResponseStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterDetailResponseStatus) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
