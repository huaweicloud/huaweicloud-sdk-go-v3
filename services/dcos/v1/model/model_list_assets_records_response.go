package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAssetsRecordsResponse Response Object
type ListAssetsRecordsResponse struct {

	// 资产变更记录列表
	Records *[]AssetRecord `json:"records,omitempty"`

	Pagination     *Pagination `json:"pagination,omitempty"`
	HttpStatusCode int         `json:"-"`
}

func (o ListAssetsRecordsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAssetsRecordsResponse struct{}"
	}

	return strings.Join([]string{"ListAssetsRecordsResponse", string(data)}, " ")
}
