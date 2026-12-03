package model

import (
	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"strings"
)

// ShowOperationResponse Response Object
type ShowOperationResponse struct {

	// **参数解释**: 批量操作任务的ID，同一批次提交的操作共享此ID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	BatchId *string `json:"batch_id,omitempty"`

	// **参数解释**: 操作记录唯一标识。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 操作状态。 **取值范围**:  - pending：等待执行。 - running：执行中。 - success：成功完成。 - fail：失败。
	Status *ShowOperationResponseStatus `json:"status,omitempty"`

	// **参数解释**: 操作类型。 **取值范围**:  - hypernode_create：超节点创建。 - node_create：节点创建。 - hypernode_terminate：超节点删除。 - node_delete：节点删除。 - node_attach_volume：节点挂载数据盘。 - node_detach_volume：节点卸载数据盘。 - node_save_image：节点保存镜像。 - node_stop：节点关机。 - node_reboot：节点重启。 - node_redeploy：节点重部署。 - node_start：节点开机。 - node_reinstall：节点重装操作系统。 - node_reimage：节点切换操作系统。 - node_repair_acceptance：节点维修验收检查。 - resource_cleanup：租户退租资源清理。
	Type *string `json:"type,omitempty"`

	// **参数解释**: 操作记录创建时间。 **取值范围**: 不涉及。
	CreatedAt *sdktime.SdkTime `json:"created_at,omitempty"`

	// **参数解释**: 操作记录更新时间，操作成功或失败时更新。 **取值范围**: 不涉及。
	UpdatedAt *sdktime.SdkTime `json:"updated_at,omitempty"`

	// **参数解释**: 操作所属超节点ID。可从查询超节点列表接口获取。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 操作所属节点ID。可从查询节点列表接口获取。超节点级别操作(如创建超节点、删除超节点)时该值为\"all_nodes\"。 **取值范围**: 不涉及。
	NodeId *string `json:"node_id,omitempty"`

	// **参数解释**: 操作所属集群ID。可从查询集群列表接口获取。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ClusterId *string `json:"cluster_id,omitempty"`

	Error          *OperationError `json:"error,omitempty"`
	HttpStatusCode int             `json:"-"`
}

func (o ShowOperationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowOperationResponse struct{}"
	}

	return strings.Join([]string{"ShowOperationResponse", string(data)}, " ")
}

type ShowOperationResponseStatus struct {
	value string
}

type ShowOperationResponseStatusEnum struct {
	PENDING ShowOperationResponseStatus
	RUNNING ShowOperationResponseStatus
	SUCCESS ShowOperationResponseStatus
	FAIL    ShowOperationResponseStatus
}

func GetShowOperationResponseStatusEnum() ShowOperationResponseStatusEnum {
	return ShowOperationResponseStatusEnum{
		PENDING: ShowOperationResponseStatus{
			value: "pending",
		},
		RUNNING: ShowOperationResponseStatus{
			value: "running",
		},
		SUCCESS: ShowOperationResponseStatus{
			value: "success",
		},
		FAIL: ShowOperationResponseStatus{
			value: "fail",
		},
	}
}

func (c ShowOperationResponseStatus) Value() string {
	return c.value
}

func (c ShowOperationResponseStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowOperationResponseStatus) UnmarshalJSON(b []byte) error {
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
