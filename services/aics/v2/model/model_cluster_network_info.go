package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClusterNetworkInfo 集群网络信息
type ClusterNetworkInfo struct {

	// **参数解释**: 参数面网络接口数量。该参数用于描述NPU集群参数面通信的网络接口数量，影响NPU集群间的通信带宽。 **取值范围**: 0-1024。
	ClusterNetworkInterfaceCount int32 `json:"cluster_network_interface_count"`
}

func (o ClusterNetworkInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterNetworkInfo struct{}"
	}

	return strings.Join([]string{"ClusterNetworkInfo", string(data)}, " ")
}
