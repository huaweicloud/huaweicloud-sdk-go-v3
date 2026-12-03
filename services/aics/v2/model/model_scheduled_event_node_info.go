package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ScheduledEventNodeInfo struct {

	// **参数解释**: 节点ID，可以从查询节点列表接口的响应中获取。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	NodeId string `json:"node_id"`

	ExecuteOptions *ScheduledEventNodeInfoExecuteOptions `json:"execute_options,omitempty"`
}

func (o ScheduledEventNodeInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ScheduledEventNodeInfo struct{}"
	}

	return strings.Join([]string{"ScheduledEventNodeInfo", string(data)}, " ")
}
