package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ClusterSummary 集群列表中的摘要信息。
type ClusterSummary struct {

	// **参数解释**：集群ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：集群名称。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	ClusterName string `json:"cluster_name"`

	// **参数解释**：集群别名。 **约束限制**：不涉及。 **取值范围**：长度 4-32 个字符，以字母开头，只允许字母、数字与连字符；未设置别名时不返回该字段。 **默认取值**：不涉及。
	ClusterAlias *string `json:"cluster_alias,omitempty"`

	// **参数解释**：集群当前可执行或正在执行的操作标识列表。 **约束限制**：不涉及。 **取值范围**：与查询集群详情接口 actions 字段的取值完全一致， - 例如 GROWING、SCALE_INING、REBOOTING、RESTART_INSTANCE_ACTION； 无进行中动作且无未清除的失败记录时返回空数组。 **默认取值**：不涉及。
	Actions []string `json:"actions"`

	// **参数解释**：最近一次规格变更或容量变更的结果记录，用于提示变更失败的节点数量。 **约束限制**：不涉及。 **取值范围**：数组元素格式为「成功节点数,失败节点数」，例如 3,1 表示成功 3 个节点、失败 1 个节点； 仅当 actions 中包含 RESIZING_FLAVOR_FAILURE 或 RESIZING_DISK_FAILURE 时该记录才有实际展示意义； - 未发生过变更或记录已清理时返回空数组。 **默认取值**：不涉及。
	ActionsCount []string `json:"actions_count"`

	// **参数解释**：集群的标签列表。 **约束限制**：不涉及。 **取值范围**：数组元素为标签键值对，见 ResourceTag；无标签时返回空数组。 **默认取值**：不涉及。
	Tags []ResourceTag `json:"tags"`

	// **参数解释**：集群状态。 **约束限制**：不涉及。 **取值范围**：ACTIVE（运行中）、BUILD（创建中）、DELETE（已删除）、DOWN（不可用）、ERROR（异常）、PENDING_DELETE（删除中）、 PENDING_UPDATE（变更中）、UNKNOWN（状态未知）。 **默认取值**：不涉及。
	Status ClusterSummaryStatus `json:"status"`

	Datastore *ClusterDatastore `json:"datastore"`

	// **参数解释**：可用区编码。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符，取值见可用区查询接口。 **默认取值**：不涉及。
	AvailabilityZone *string `json:"availability_zone,omitempty"`

	// **参数解释**：集群创建时间。 **约束限制**：不涉及。 **取值范围**：符合 yyyy-MM-dd'T'HH:mm:ss 格式的时间字符串。 **默认取值**：不涉及。
	CreatedAt *string `json:"created_at,omitempty"`
}

func (o ClusterSummary) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterSummary struct{}"
	}

	return strings.Join([]string{"ClusterSummary", string(data)}, " ")
}

type ClusterSummaryStatus struct {
	value string
}

type ClusterSummaryStatusEnum struct {
	ACTIVE         ClusterSummaryStatus
	BUILD          ClusterSummaryStatus
	DELETE         ClusterSummaryStatus
	DOWN           ClusterSummaryStatus
	ERROR          ClusterSummaryStatus
	PENDING_DELETE ClusterSummaryStatus
	PENDING_UPDATE ClusterSummaryStatus
	UNKNOWN        ClusterSummaryStatus
}

func GetClusterSummaryStatusEnum() ClusterSummaryStatusEnum {
	return ClusterSummaryStatusEnum{
		ACTIVE: ClusterSummaryStatus{
			value: "ACTIVE",
		},
		BUILD: ClusterSummaryStatus{
			value: "BUILD",
		},
		DELETE: ClusterSummaryStatus{
			value: "DELETE",
		},
		DOWN: ClusterSummaryStatus{
			value: "DOWN",
		},
		ERROR: ClusterSummaryStatus{
			value: "ERROR",
		},
		PENDING_DELETE: ClusterSummaryStatus{
			value: "PENDING_DELETE",
		},
		PENDING_UPDATE: ClusterSummaryStatus{
			value: "PENDING_UPDATE",
		},
		UNKNOWN: ClusterSummaryStatus{
			value: "UNKNOWN",
		},
	}
}

func (c ClusterSummaryStatus) Value() string {
	return c.value
}

func (c ClusterSummaryStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ClusterSummaryStatus) UnmarshalJSON(b []byte) error {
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
