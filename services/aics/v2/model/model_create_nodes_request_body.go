package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateNodesRequestBody struct {

	// **参数解释**: 创建节点的数量。 **约束限制**: 单次最多创建50个。 **取值范围**: 1-50。 **默认取值**: 不涉及。
	Count int32 `json:"count"`

	// **参数解释**: 要求最少成功的节点数量。当成功数量少于该值时，HPS会回退所有已创建的资源。 **约束限制**: 不能超过count的值。 **取值范围**: 1-count。 **默认取值**: 1。
	MinCount *int32 `json:"min_count,omitempty"`

	// **参数解释**: 节点规格。 **约束限制**: 需要该规格保证可售卖。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。可通过查询节点规格列表获取。 **默认取值**: 不涉及。
	NodeType string `json:"node_type"`

	// **参数解释**: 节点镜像ID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，可通过镜像服务控制台获取。 **默认取值**: 不涉及。
	ImageId string `json:"image_id"`

	// **参数解释**: 节点登录密钥对名称。 **约束限制**: 与admin_password互斥，不能同时设置；如需使用私有镜像的默认密码，则两者都不设置。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。可通过密钥对管理控制台获取。 **默认取值**: 不涉及。
	KeypairName *string `json:"keypair_name,omitempty"`

	// **参数解释**: 节点登录密码。 **约束限制**: 与keypair_name互斥，不能同时设置；如需使用私有镜像的默认密码，则两者都不设置。 admin_password存在时，不能设置user_data。 密码复杂度要求：8-26位，至少包含大写字母、小写字母、数字和特殊字符中的三种。 不能包含用户名或倒序的用户名（root）。 **取值范围**: 长度为8-26。 **默认取值**: 不涉及。
	AdminPassword *string `json:"admin_password,omitempty"`

	// **参数解释**: 节点名称。批量创建时系统自动添加序号后缀。 **约束限制**: 同一租户下名称不可重复。 **取值范围**: 长度1-58（预留6字符给批量序号后缀），只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Name string `json:"name"`

	// **参数解释**: 集群唯一标识UUID。创建的节点将归属于该集群。 **约束限制**: 不涉及。 **取值范围**: UUID格式。可通过查询集群列表接口获取。 **默认取值**: 不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**: 子网网卡信息，主网卡为数组索引为0的子网。 **约束限制**: 创建时网卡数量上限为3个。所有网卡需归属同一个VPC。 **取值范围**: 网卡数量为1-3。 **默认取值**: 不涉及。
	NetworkInterfaces []NodeNetworkInterfaceOption `json:"network_interfaces"`

	RootVolume *NodeRootVolume `json:"root_volume"`

	// **参数解释**: 数据盘信息。 **约束限制**: 创建时数据盘数量上限为8个。 **取值范围**: 数据盘数量为0-8。 **默认取值**: 不涉及。
	DataVolume *[]NodeDataVolume `json:"data_volume,omitempty"`

	MarketOptions *NodeMarketOptions `json:"market_options"`

	// **参数解释**: 节点初始化配置数据。注入的数据为需要base64编码后的内容。 **约束限制**: 必须base64转码，转码后长度不大于40k。 **取值范围**: 长度为0-40960。 **默认取值**: 不涉及。
	UserData *string `json:"user_data,omitempty"`

	// **参数解释**: 租户标签。 **约束限制**: 不涉及。 **取值范围**: 标签数量为0-20。 **默认取值**: 不涉及。
	Tags *[]TagKv `json:"tags,omitempty"`

	// **参数解释**: 节点元数据。 **约束限制**: 不允许传入重复key、黑名单中的key或以_sys_开头的key。 **取值范围**: 元数据数量为0-5。 **默认取值**: 不涉及。
	Metadata *[]Metadata `json:"metadata,omitempty"`
}

func (o CreateNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateNodesRequestBody struct{}"
	}

	return strings.Join([]string{"CreateNodesRequestBody", string(data)}, " ")
}
