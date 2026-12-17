package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowClusterDetailResponse Response Object
type ShowClusterDetailResponse struct {

	// **参数解释**：集群当前正在执行的动作，或最近一次失败后尚未清除的失败记录，用于判断集群是否处于变更中。 **约束限制**：不涉及。 **取值范围**： - ADD_DISK：正在为集群增加磁盘（仅 StarRocks 支持）。 - RESIZING_DISK：正在扩容已有磁盘的容量。 - RESIZING_FLAVOR：正在变更节点规格。 - GROWING：正在扩容节点。 - GROWING_CLUSTER_RESOURCES：正在创建冷热分离所需的资源。 - SCALE_INING：正在缩容节点。 - SHRINKING：缩容后正在进行数据迁移。 - VIRTUAL_CLUSTER_UPDATING：正在变更虚拟集群配置（ClickHouse、Doris）。 - COPIER_TASK_EXECUTING：正在执行数据迁移任务（ClickHouse 副本搬运）。 - MODIFY_MOVE_FACTOR：正在修改 ClickHouse 副本迁移系数。 - DORIS_MODIFY_SETTING：正在修改 Doris 集群参数。 - BACKING_UP_SNAPSHOT：正在创建备份。 - RESTORING_SNAPSHOT：正在从备份恢复数据。 - CREATING_CATALOG_CONNECT：正在创建 StarRocks 外部 Catalog 连接。 - DELETING_CATALOG_CONNECT：正在删除 StarRocks 外部 Catalog 连接。 - STORAGE_OPERATING：正在执行磁盘挂载、卸载等存储操作。 - REBOOTING：正在重启节点。 - RESTART_INSTANCE_ACTION：正在重启单个实例。 - CREATING：集群仍在创建过程中。 - ADD_DISK_FAILED：上一次增加磁盘失败，记录未清除。 - RESIZING_DISK_FAILURE：上一次磁盘扩容失败，记录未清除。 - RESIZING_FLAVOR_FAILURE：上一次规格变更失败，记录未清除。 - GROWING_CLUSTER_RESOURCES_FAILURE：上一次冷热分离资源创建失败，记录未清除。 - VIRTUAL_CLUSTER_UPDATING_FAILURE：上一次虚拟集群配置变更失败，记录未清除。 - MODIFY_MOVE_FACTOR_FAILED：上一次副本迁移系数修改失败，记录未清除。 - STORAGE_ACTION_FAILED：上一次存储操作失败，记录未清除。 - RESTART_INSTANCE_FAILURE：上一次实例重启失败，记录未清除。 - SHRINKING_FAILED：上一次缩容或数据迁移失败，记录未清除。 - CLUSTER_CREATE_ECS_FAILED：集群创建时 ECS 资源创建失败。 - CLUSTER_CREATE_OBS_FAILED：集群创建时 OBS 资源创建失败。 - CLUSTER_CREATE_PORT_FAILED：集群创建时端口申请失败。 - CLUSTER_CREATE_SERVER_GROUP_FAILED：集群创建时云服务器组创建失败。 **默认取值**：不涉及。
	Actions *[]string `json:"actions,omitempty"`

	// **参数解释**：最近一次规格变更或容量变更的结果记录，用于提示变更失败的节点数量。 **约束限制**：不涉及。 **取值范围**：数组元素格式为「成功节点数,失败节点数」，例如 3,1 表示成功 3 个节点、失败 1 个节点； 仅当 actions 中包含 RESIZING_FLAVOR_FAILURE 或 RESIZING_DISK_FAILURE 时该记录才有实际展示意义； - 未发生过变更或记录已清理时返回空数组。 **默认取值**：不涉及。
	ActionsCount *[]string `json:"actions_count,omitempty"`

	// **参数解释**：集群的标签列表。 **约束限制**：不涉及。 **取值范围**：数组元素为标签键值对，见 ResourceTag；无标签时返回空数组。 **默认取值**：不涉及。
	Tags *[]ResourceTag `json:"tags,omitempty"`

	// **参数解释**：集群ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：集群名称。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	ClusterName *string `json:"cluster_name,omitempty"`

	// **参数解释**：集群别名，用于控制台展示。 **约束限制**：不涉及。 **取值范围**：长度 4-32 个字符，以字母开头，只允许字母、数字与连字符；集群未设置别名时不返回该字段。 **默认取值**：不涉及。
	ClusterAlias *string `json:"cluster_alias,omitempty"`

	// **参数解释**：集群状态。 **约束限制**：不涉及。 **取值范围**：ACTIVE（运行中）、BUILD（创建中）、DELETE（已删除）、DOWN（不可用）、ERROR（异常）、PENDING_DELETE（删除中）、 PENDING_UPDATE（变更中）、UNKNOWN（状态未知）。 **默认取值**：不涉及。
	Status *ShowClusterDetailResponseStatus `json:"status,omitempty"`

	Datastore *ClusterDatastore `json:"datastore,omitempty"`

	// **参数解释**：集群所在可用区。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符，取值见可用区查询接口。 **默认取值**：不涉及。
	AvailabilityZone *string `json:"availability_zone,omitempty"`

	// **参数解释**：集群创建时间。 **约束限制**：不涉及。 **取值范围**：符合 yyyy-MM-dd'T'HH:mm:ss 格式的时间字符串。 **默认取值**：不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释**：集群最近更新时间。 **约束限制**：不涉及。 **取值范围**：符合 yyyy-MM-dd'T'HH:mm:ss 格式的时间字符串。 **默认取值**：不涉及，无更新记录时取创建时间。
	UpdatedAt *string `json:"updated_at,omitempty"`

	// **参数解释**：虚拟私有云ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	VpcId *string `json:"vpc_id,omitempty"`

	// **参数解释**：子网ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	SubnetId *string `json:"subnet_id,omitempty"`

	// **参数解释**：安全组ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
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
