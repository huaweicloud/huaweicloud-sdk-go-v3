package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListOperationsRequest Request Object
type ListOperationsRequest struct {

	// **参数解释**: 批量操作任务的ID，用于筛选同一批次提交的操作记录。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	BatchId *string `json:"batch_id,omitempty"`

	// **参数解释**: 操作记录ID列表。可从查询操作记录列表接口获取。 **约束限制**: 最多100个ID，多个ID以逗号分隔。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	OperationIds *[]string `json:"operation_ids,omitempty"`

	// **参数解释**: 操作类型列表，用于筛选指定类型的操作记录。 **约束限制**: 类型取值仅支持以下15种，多个类型以逗号分隔。 **取值范围**:  - hypernode_create：超节点创建。 - node_create：节点创建。 - hypernode_terminate：超节点删除。 - node_delete：节点删除。 - node_attach_volume：节点挂载数据盘。 - node_detach_volume：节点卸载数据盘。 - node_save_image：节点保存镜像。 - node_stop：节点关机。 - node_reboot：节点重启。 - node_redeploy：节点重部署。 - node_start：节点开机。 - node_reinstall：节点重装操作系统。 - node_reimage：节点切换操作系统。 - node_repair_acceptance：节点维修验收检查。 - resource_cleanup：租户退租资源清理。  **默认取值**: 不涉及。
	Types *[]ListOperationsRequestTypes `json:"types,omitempty"`

	// **参数解释**: 操作状态列表，用于筛选指定状态的操作记录。 **约束限制**: 状态取值仅支持以下4种，多个状态以逗号分隔。 **取值范围**:  - pending：等待执行。 - running：执行中。 - success：成功完成。 - fail：失败。  **默认取值**: 不涉及。
	Status *[]ListOperationsRequestStatus `json:"status,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 节点ID列表，用于筛选指定节点的操作记录。可从查询节点列表接口获取。 **约束限制**: 最多100个ID，多个ID以逗号分隔。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	NodeIds *[]string `json:"node_ids,omitempty"`

	// **参数解释**: 超节点ID列表，用于筛选指定超节点的操作记录。可从查询超节点列表接口获取。 **约束限制**: 最多100个ID，多个ID以逗号分隔。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeIds *[]string `json:"hypernode_ids,omitempty"`

	// **参数解释**: 操作所属资源页签，用于区分超节点自身页、超节点子节点页和节点管理页的操作。 **约束限制**: 不涉及。 **取值范围**: - HYPERNODE：超节点操作。 - HYPERNODE_NODE：超节点下的节点操作。 - NODE：单节点操作（非超节点下节点）。 **默认取值**: 不涉及。
	ResourceScope *ListOperationsRequestResourceScope `json:"resource_scope,omitempty"`
}

func (o ListOperationsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListOperationsRequest struct{}"
	}

	return strings.Join([]string{"ListOperationsRequest", string(data)}, " ")
}

type ListOperationsRequestTypes struct {
	value string
}

type ListOperationsRequestTypesEnum struct {
	HYPERNODE_CREATE       ListOperationsRequestTypes
	NODE_CREATE            ListOperationsRequestTypes
	HYPERNODE_TERMINATE    ListOperationsRequestTypes
	NODE_DELETE            ListOperationsRequestTypes
	NODE_ATTACH_VOLUME     ListOperationsRequestTypes
	NODE_DETACH_VOLUME     ListOperationsRequestTypes
	NODE_SAVE_IMAGE        ListOperationsRequestTypes
	NODE_STOP              ListOperationsRequestTypes
	NODE_REBOOT            ListOperationsRequestTypes
	NODE_REDEPLOY          ListOperationsRequestTypes
	NODE_START             ListOperationsRequestTypes
	NODE_REINSTALL         ListOperationsRequestTypes
	NODE_REIMAGE           ListOperationsRequestTypes
	NODE_REPAIR_ACCEPTANCE ListOperationsRequestTypes
	RESOURCE_CLEANUP       ListOperationsRequestTypes
}

func GetListOperationsRequestTypesEnum() ListOperationsRequestTypesEnum {
	return ListOperationsRequestTypesEnum{
		HYPERNODE_CREATE: ListOperationsRequestTypes{
			value: "hypernode_create",
		},
		NODE_CREATE: ListOperationsRequestTypes{
			value: "node_create",
		},
		HYPERNODE_TERMINATE: ListOperationsRequestTypes{
			value: "hypernode_terminate",
		},
		NODE_DELETE: ListOperationsRequestTypes{
			value: "node_delete",
		},
		NODE_ATTACH_VOLUME: ListOperationsRequestTypes{
			value: "node_attach_volume",
		},
		NODE_DETACH_VOLUME: ListOperationsRequestTypes{
			value: "node_detach_volume",
		},
		NODE_SAVE_IMAGE: ListOperationsRequestTypes{
			value: "node_save_image",
		},
		NODE_STOP: ListOperationsRequestTypes{
			value: "node_stop",
		},
		NODE_REBOOT: ListOperationsRequestTypes{
			value: "node_reboot",
		},
		NODE_REDEPLOY: ListOperationsRequestTypes{
			value: "node_redeploy",
		},
		NODE_START: ListOperationsRequestTypes{
			value: "node_start",
		},
		NODE_REINSTALL: ListOperationsRequestTypes{
			value: "node_reinstall",
		},
		NODE_REIMAGE: ListOperationsRequestTypes{
			value: "node_reimage",
		},
		NODE_REPAIR_ACCEPTANCE: ListOperationsRequestTypes{
			value: "node_repair_acceptance",
		},
		RESOURCE_CLEANUP: ListOperationsRequestTypes{
			value: "resource_cleanup",
		},
	}
}

func (c ListOperationsRequestTypes) Value() string {
	return c.value
}

func (c ListOperationsRequestTypes) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListOperationsRequestTypes) UnmarshalJSON(b []byte) error {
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

type ListOperationsRequestStatus struct {
	value string
}

type ListOperationsRequestStatusEnum struct {
	PENDING ListOperationsRequestStatus
	RUNNING ListOperationsRequestStatus
	SUCCESS ListOperationsRequestStatus
	FAIL    ListOperationsRequestStatus
}

func GetListOperationsRequestStatusEnum() ListOperationsRequestStatusEnum {
	return ListOperationsRequestStatusEnum{
		PENDING: ListOperationsRequestStatus{
			value: "pending",
		},
		RUNNING: ListOperationsRequestStatus{
			value: "running",
		},
		SUCCESS: ListOperationsRequestStatus{
			value: "success",
		},
		FAIL: ListOperationsRequestStatus{
			value: "fail",
		},
	}
}

func (c ListOperationsRequestStatus) Value() string {
	return c.value
}

func (c ListOperationsRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListOperationsRequestStatus) UnmarshalJSON(b []byte) error {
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

type ListOperationsRequestResourceScope struct {
	value string
}

type ListOperationsRequestResourceScopeEnum struct {
	HYPERNODE      ListOperationsRequestResourceScope
	HYPERNODE_NODE ListOperationsRequestResourceScope
	NODE           ListOperationsRequestResourceScope
}

func GetListOperationsRequestResourceScopeEnum() ListOperationsRequestResourceScopeEnum {
	return ListOperationsRequestResourceScopeEnum{
		HYPERNODE: ListOperationsRequestResourceScope{
			value: "HYPERNODE",
		},
		HYPERNODE_NODE: ListOperationsRequestResourceScope{
			value: "HYPERNODE_NODE",
		},
		NODE: ListOperationsRequestResourceScope{
			value: "NODE",
		},
	}
}

func (c ListOperationsRequestResourceScope) Value() string {
	return c.value
}

func (c ListOperationsRequestResourceScope) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListOperationsRequestResourceScope) UnmarshalJSON(b []byte) error {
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
