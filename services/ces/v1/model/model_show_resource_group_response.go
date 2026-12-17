package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowResourceGroupResponse Response Object
type ShowResourceGroupResponse struct {

	// **参数解释**： 资源分组的名称。 **取值范围**： 只能为字母、数字、汉字、-或_，长度为1~128个字符。
	GroupName *string `json:"group_name,omitempty"`

	// **参数解释**： 资源分组ID 。 **取值范围**： 以rg开头，后跟22位由字母或数字组成的字符串。长度为2~24个字符。
	GroupId *string `json:"group_id,omitempty"`

	// **参数解释**： 资源分组添加资源方式。 **取值范围**： 取值只能为EPS（同步企业项目），TAG（标签动态匹配），不传为手动添加。
	Type *string `json:"type,omitempty"`

	// **参数解释**： 资源分组中的资源列表，包含namespace、dimensions、status等字段。
	Resources *[]ResourceGroup `json:"resources,omitempty"`

	Status *StatusSchemaResp `json:"status,omitempty"`

	// **参数解释**： 资源分组的创建时间，UNIX时间戳，单位毫秒；如：1603819753000。  **取值范围**： 在[1,9223372036854775807]区间内。
	CreateTime *int64 `json:"create_time,omitempty"`

	MetaData *MetaData `json:"meta_data,omitempty"`

	// **参数解释**： 创建资源分组时关联的企业项目。 **取值范围**： 默认值为0，表示默认企业项目ID（default）；用户自定义时，ID由数字、字母和-组成。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**： 该资源分组内包含的资源来源的企业项目ID。
	RelationIds *[]string `json:"relation_ids,omitempty"`

	// **参数解释**： 标签动态匹配时的关联标签。
	Tags *[]ResourceGroupTagRelationResp `json:"tags,omitempty"`

	// **参数解释**： 云服务名称。已废弃。
	Providers *string `json:"providers,omitempty"`

	// **参数解释**： 资源层级。已废弃。
	ResourceLevel *string `json:"resource_level,omitempty"`

	// **参数解释**： 资源层级为云产品时的云产品名称。已废弃。
	ProductNames *string `json:"product_names,omitempty"`

	// **参数解释**： 选择资源层级为云产品时的资源详情。已废弃。
	ProductResources *string `json:"product_resources,omitempty"`

	// **参数解释**： 组合匹配参数。已废弃。
	CombRelation *interface{} `json:"comb_relation,omitempty"`

	// **参数解释**： 是否开启告警通知。已废弃。
	NotificationEnabled *bool `json:"notification_enabled,omitempty"`

	// **参数解释**： 通知方式。已废弃。
	NotificationManner *string `json:"notification_manner,omitempty"`
	HttpStatusCode     int     `json:"-"`
}

func (o ShowResourceGroupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowResourceGroupResponse struct{}"
	}

	return strings.Join([]string{"ShowResourceGroupResponse", string(data)}, " ")
}
