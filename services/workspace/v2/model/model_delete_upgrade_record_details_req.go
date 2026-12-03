package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteUpgradeRecordDetailsReq 批量删除历史升级记录详情请求
type DeleteUpgradeRecordDetailsReq struct {

	// 升级执行记录详情列表
	Ids *[]int64 `json:"ids,omitempty"`
}

func (o DeleteUpgradeRecordDetailsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteUpgradeRecordDetailsReq struct{}"
	}

	return strings.Join([]string{"DeleteUpgradeRecordDetailsReq", string(data)}, " ")
}
