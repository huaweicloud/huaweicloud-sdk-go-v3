package model

import (
	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"strings"
)

// ShowNodeResponse Response Object
type ShowNodeResponse struct {

	// **参数解释** : 节点ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	Id *string `json:"id,omitempty"`

	// **参数解释** : 实例名称。 **取值范围** : 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Name *string `json:"name,omitempty"`

	// **参数解释** : 节点规格ID。 **取值范围** : 长度1-128。
	NodeType *string `json:"node_type,omitempty"`

	// **参数解释** : 密钥对名称。 **取值范围** : 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	KeypairName *string `json:"keypair_name,omitempty"`

	// **参数解释** : 可用区信息。 **取值范围** : 只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	AvailabilityZoneId *string `json:"availability_zone_id,omitempty"`

	// **参数解释** : 集群ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释** : 超节点组ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HyperGroupId *string `json:"hyper_group_id,omitempty"`

	// **参数解释** : 服务器所属的超节点资源ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 节点状态。 **取值范围**:  - PROVISIONING：节点发放中。 - RUNNING：节点运行中。 - STOPPING：节点停止中。 - TERMINATING：节点删除中。 - TERMINATED：节点已删除。 - STOPPED：节点已停止。 - STARTING：节点启动中。 - ERROR：错误，需要运维人员干预。 - REBOOTING：节点重启中。 - REIMAGING：节点切换镜像中。 - REINSTALLING：节点重装中。 - REDEPLOYING：节点重部署中。
	Status *ShowNodeResponseStatus `json:"status,omitempty"`

	// **参数解释** : 节点处于中间态或错误状态时的原因说明，正常状态时为空。 **取值范围** : 最长256字符。
	StatusReason *string `json:"status_reason,omitempty"`

	// **参数解释**: 冻结状态，非冻结状态时此状态值为空。 **取值范围**:  - ARREAR,DELETABLE：处于欠费冻结可删除状态。 - POLICE,UNDELETABLE：处于公安冻结不可删除状态。 - ILLEGAL,DELETABLE：处于违规冻结可删除状态。
	FrozenStatus *[]string `json:"frozen_status,omitempty"`

	// **参数解释** : VPC网口信息。 **取值范围** : 不涉及。
	NetworkInterfaces *[]NodeNetworkInterface `json:"network_interfaces,omitempty"`

	MarketInfo *NodeResponseBodyMarketInfo `json:"market_info,omitempty"`

	// **参数解释**: 资源或操作的创建时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	CreatedAt *sdktime.SdkTime `json:"created_at,omitempty"`

	// **参数解释**: 资源或操作的更新时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	UpdatedAt *sdktime.SdkTime `json:"updated_at,omitempty"`

	ProviderResourceInfo *ProviderResourceInfo `json:"provider_resource_info,omitempty"`

	// **参数解释** : 节点服务器磁盘信息。 **取值范围** : 不涉及。
	Volumes *[]Volume `json:"volumes,omitempty"`

	// **参数解释** : 租户标签。 **取值范围** : 不涉及。
	Tags *[]TagKv `json:"tags,omitempty"`

	// **参数解释** : 服务器镜像ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ImageId *string `json:"image_id,omitempty"`

	// **参数解释**: 超节点下节点的切片索引id，相同的索引id表示节点在同一个切片内。 **取值范围**: 不涉及。
	SliceIndex *int32 `json:"slice_index,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	Generation *GenerationEnum `json:"generation,omitempty"`

	// **参数解释**: 节点元数据。 **取值范围**: 不涉及。
	Metadata       *[]Metadata `json:"metadata,omitempty"`
	HttpStatusCode int         `json:"-"`
}

func (o ShowNodeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeResponse struct{}"
	}

	return strings.Join([]string{"ShowNodeResponse", string(data)}, " ")
}

type ShowNodeResponseStatus struct {
	value string
}

type ShowNodeResponseStatusEnum struct {
	PROVISIONING ShowNodeResponseStatus
	RUNNING      ShowNodeResponseStatus
	STOPPING     ShowNodeResponseStatus
	TERMINATING  ShowNodeResponseStatus
	TERMINATED   ShowNodeResponseStatus
	STOPPED      ShowNodeResponseStatus
	STARTING     ShowNodeResponseStatus
	ERROR        ShowNodeResponseStatus
	REBOOTING    ShowNodeResponseStatus
	REIMAGING    ShowNodeResponseStatus
	REINSTALLING ShowNodeResponseStatus
	REDEPLOYING  ShowNodeResponseStatus
}

func GetShowNodeResponseStatusEnum() ShowNodeResponseStatusEnum {
	return ShowNodeResponseStatusEnum{
		PROVISIONING: ShowNodeResponseStatus{
			value: "PROVISIONING",
		},
		RUNNING: ShowNodeResponseStatus{
			value: "RUNNING",
		},
		STOPPING: ShowNodeResponseStatus{
			value: "STOPPING",
		},
		TERMINATING: ShowNodeResponseStatus{
			value: "TERMINATING",
		},
		TERMINATED: ShowNodeResponseStatus{
			value: "TERMINATED",
		},
		STOPPED: ShowNodeResponseStatus{
			value: "STOPPED",
		},
		STARTING: ShowNodeResponseStatus{
			value: "STARTING",
		},
		ERROR: ShowNodeResponseStatus{
			value: "ERROR",
		},
		REBOOTING: ShowNodeResponseStatus{
			value: "REBOOTING",
		},
		REIMAGING: ShowNodeResponseStatus{
			value: "REIMAGING",
		},
		REINSTALLING: ShowNodeResponseStatus{
			value: "REINSTALLING",
		},
		REDEPLOYING: ShowNodeResponseStatus{
			value: "REDEPLOYING",
		},
	}
}

func (c ShowNodeResponseStatus) Value() string {
	return c.value
}

func (c ShowNodeResponseStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowNodeResponseStatus) UnmarshalJSON(b []byte) error {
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
