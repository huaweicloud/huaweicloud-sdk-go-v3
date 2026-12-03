package model

import (
	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"strings"
)

type HypernodeResponseBody struct {

	// **参数解释**: 资源或操作的创建时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	CreatedAt *sdktime.SdkTime `json:"created_at,omitempty"`

	// **参数解释**: 可用区标识。 **取值范围**: 长度1-256，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	AvailabilityZoneId *string `json:"availability_zone_id,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点组唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HyperGroupId *string `json:"hyper_group_id,omitempty"`

	// **参数解释**: 超节点唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 超节点镜像ID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HypernodeImageId *string `json:"hypernode_image_id,omitempty"`

	// **参数解释**: 超节点规格。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	HypernodeType *string `json:"hypernode_type,omitempty"`

	// **参数解释**: 超节点名称。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Name *string `json:"name,omitempty"`

	MarketInfo *HypernodeResponseBodyMarketInfo `json:"market_info,omitempty"`

	// **参数解释**: 超节点状态。 **取值范围**:  - PROVISIONING: 超节点创建请求已被接受，但是仍在创建过程中。 - ACTIVE: 超节点处于活动状态，其资源可被使用。 - ERROR: 超节点创建失败。 - TERMINATING: 超节点资源释放中。 - TERMINATED: 超节点资源已经被释放，其资源不再可用。 - TERMINATE_ERROR: 超节点资源释放失败。
	Status *HypernodeResponseBodyStatus `json:"status,omitempty"`

	// **参数解释**: 冻结状态，非冻结状态时，此状态值为空。 **取值范围**: - ARREAR,DELETABLE: 超节点处于欠费冻结可删除状态。 - POLICE,UNDELETABLE: 超节点处于公安冻结不可删除状态。 - ILLEGAL,DELETABLE: 超节点处于违规冻结可删除状态。 - VERIFY,DELETABLE: 超节点处于未实名冻结可删除状态。
	FrozenStatus *[]string `json:"frozen_status,omitempty"`

	// **参数解释**: 租户标签。 **取值范围**: 标签数量为0-20。
	Tags *[]TagKv `json:"tags,omitempty"`

	// **参数解释**: 资源或操作的更新时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	UpdatedAt *sdktime.SdkTime `json:"updated_at,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	Generation *GenerationEnum `json:"generation,omitempty"`
}

func (o HypernodeResponseBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeResponseBody struct{}"
	}

	return strings.Join([]string{"HypernodeResponseBody", string(data)}, " ")
}

type HypernodeResponseBodyStatus struct {
	value string
}

type HypernodeResponseBodyStatusEnum struct {
	PROVISIONING    HypernodeResponseBodyStatus
	ACTIVE          HypernodeResponseBodyStatus
	ERROR           HypernodeResponseBodyStatus
	TERMINATING     HypernodeResponseBodyStatus
	TERMINATED      HypernodeResponseBodyStatus
	TERMINATE_ERROR HypernodeResponseBodyStatus
}

func GetHypernodeResponseBodyStatusEnum() HypernodeResponseBodyStatusEnum {
	return HypernodeResponseBodyStatusEnum{
		PROVISIONING: HypernodeResponseBodyStatus{
			value: "PROVISIONING",
		},
		ACTIVE: HypernodeResponseBodyStatus{
			value: "ACTIVE",
		},
		ERROR: HypernodeResponseBodyStatus{
			value: "ERROR",
		},
		TERMINATING: HypernodeResponseBodyStatus{
			value: "TERMINATING",
		},
		TERMINATED: HypernodeResponseBodyStatus{
			value: "TERMINATED",
		},
		TERMINATE_ERROR: HypernodeResponseBodyStatus{
			value: "TERMINATE_ERROR",
		},
	}
}

func (c HypernodeResponseBodyStatus) Value() string {
	return c.value
}

func (c HypernodeResponseBodyStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeResponseBodyStatus) UnmarshalJSON(b []byte) error {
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
