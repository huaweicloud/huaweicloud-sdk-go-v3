package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type CreateHypernodeRequestBody struct {

	// **参数解释**: 批量创建超节点的数量。 **约束限制**: 最多10台。 **取值范围**: 1~10。 **默认取值**: 1。
	Count *int32 `json:"count,omitempty"`

	// **参数解释**: 超节点规格。 **约束限制**: 需要该产品规格保证可售卖。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。可通过查询超节点规格列表获取。 **默认取值**: 不涉及。
	HypernodeType string `json:"hypernode_type"`

	// **参数解释**: 超节点镜像ID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，可通过镜像服务控制台获取。 **默认取值**: 不涉及。
	ImageId string `json:"image_id"`

	// **参数解释**: 超节点登录密钥对名称。 **约束限制**: 与admin_password互斥，不能同时设置；如需使用私有镜像的默认密码，则两者都不设置。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。可通过密钥对管理控制台获取。 **默认取值**: 不涉及。
	KeypairName *string `json:"keypair_name,omitempty"`

	// **参数解释**: 超节点登录密码。 **约束限制**: 与keypair_name互斥，不能同时设置；如需使用私有镜像的默认密码，则两者都不设置。 admin_password存在时，不能设置user_data。 密码复杂度要求：8-26位，至少包含大写字母、小写字母、数字和特殊字符中的三种。 不能包含用户名或倒序的用户名（root）。 **取值范围**: 长度为8-26。 **默认取值**: 不涉及。
	AdminPassword *string `json:"admin_password,omitempty"`

	// **参数解释**: 超节点名称。批量创建时，后缀自增，形式：name-01，name-02。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Name string `json:"name"`

	// **参数解释**: 节点名称前缀。 **约束限制**: 不涉及。 **取值范围**: 只能由英文字母、数字、下划线、点组成，且长度不超过56。 **默认取值**: 不涉及。
	NodeNamePrefix *string `json:"node_name_prefix,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: cluster_id与hyper_group_id二选一，必须填写其中一个。若两个都填写，则校验hyper_group_id是否属于该cluster_id。 **取值范围**: UUID格式。可通过查询集群列表接口获取，或从集群管理控制台获取。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点组唯一标识UUID。 **约束限制**: cluster_id与hyper_group_id二选一，必须填写其中一个。若两个都填写，则校验hyper_group_id是否属于该cluster_id。 **取值范围**: UUID格式。可通过查询超节点组列表接口获取。 **默认取值**: 不涉及。
	HyperGroupId *string `json:"hyper_group_id,omitempty"`

	// **参数解释**: 批量创建超节点时组的创建策略。 **约束限制**: 与hyper_group_id互斥，不能同时指定。若hyper_group_id和本参数均未指定，则默认使用HYPERNODES_IN_ONE_GROUP。 **取值范围**:  - HYPERNODES_IN_ONE_GROUP: 所有超节点创建在同一个组中。 - ONE_GROUP_PER_HYPERNODE: 每个超节点单独创建一个独立的组。  **默认取值**: HYPERNODES_IN_ONE_GROUP。
	HyperGroupCreateStrategy *CreateHypernodeRequestBodyHyperGroupCreateStrategy `json:"hyper_group_create_strategy,omitempty"`

	// **参数解释**: 子网网卡信息，主网卡为数组索引为0的子网。 **约束限制**: 创建时网卡数量上限为3个，后续可以按需添加网卡，直到产品规格的最大网卡数量上限。 **取值范围**: 网卡数量为1-3。 **默认取值**: 不涉及。
	NetworkInterfaces []HypernodeNetworkInterface `json:"network_interfaces"`

	RootVolume *HypernodeRootVolume `json:"root_volume"`

	// **参数解释**: 数据盘信息。 **约束限制**: 创建时数据盘数量上限为8个，后续可以按需添加数据盘，直到产品规格的最大磁盘数量上限。 **取值范围**: 数据盘数量为0-8。 **默认取值**: 不涉及。
	DataVolume *[]HypernodeDataVolume `json:"data_volume,omitempty"`

	MarketOptions *HypernodeMarketOptions `json:"market_options"`

	// **参数解释**: 云服务器初始化配置数据。注入的数据为需要base64编码后的内容。 **约束限制**: 必须base64转码，转码后长度不大于40k。 **取值范围**: 长度为0-40960。 **默认取值**: 不涉及。
	UserData *string `json:"user_data,omitempty"`

	// **参数解释**: 租户标签。 **约束限制**: 不涉及。 **取值范围**: 标签数量为0-20。 **默认取值**: 不涉及。
	Tags *[]TagKv `json:"tags,omitempty"`

	// **参数解释**: 是否将标签同步到子节点。 **约束限制**: 不涉及。 **取值范围**: true：同步标签到子节点。 false：不同步标签到子节点。 **默认取值**: false。
	SyncTagsToNodes *bool `json:"sync_tags_to_nodes,omitempty"`

	// **参数解释**: 超节点元数据。 **约束限制**: 不允许传入重复key、黑名单中的key或以_sys_开头的key。 **取值范围**: 元数据数量为0-5。 **默认取值**: 不涉及。
	Metadata *[]Metadata `json:"metadata,omitempty"`
}

func (o CreateHypernodeRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHypernodeRequestBody struct{}"
	}

	return strings.Join([]string{"CreateHypernodeRequestBody", string(data)}, " ")
}

type CreateHypernodeRequestBodyHyperGroupCreateStrategy struct {
	value string
}

type CreateHypernodeRequestBodyHyperGroupCreateStrategyEnum struct {
	HYPERNODES_IN_ONE_GROUP CreateHypernodeRequestBodyHyperGroupCreateStrategy
	ONE_GROUP_PER_HYPERNODE CreateHypernodeRequestBodyHyperGroupCreateStrategy
}

func GetCreateHypernodeRequestBodyHyperGroupCreateStrategyEnum() CreateHypernodeRequestBodyHyperGroupCreateStrategyEnum {
	return CreateHypernodeRequestBodyHyperGroupCreateStrategyEnum{
		HYPERNODES_IN_ONE_GROUP: CreateHypernodeRequestBodyHyperGroupCreateStrategy{
			value: "HYPERNODES_IN_ONE_GROUP",
		},
		ONE_GROUP_PER_HYPERNODE: CreateHypernodeRequestBodyHyperGroupCreateStrategy{
			value: "ONE_GROUP_PER_HYPERNODE",
		},
	}
}

func (c CreateHypernodeRequestBodyHyperGroupCreateStrategy) Value() string {
	return c.value
}

func (c CreateHypernodeRequestBodyHyperGroupCreateStrategy) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateHypernodeRequestBodyHyperGroupCreateStrategy) UnmarshalJSON(b []byte) error {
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
