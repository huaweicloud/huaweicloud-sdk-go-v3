package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowInstanceArtifactManifestResponse Response Object
type ShowInstanceArtifactManifestResponse struct {

	// Manifest的schema版本号
	SchemaVersion *int32 `json:"schemaVersion,omitempty"`

	// Manifest的MIME类型
	MediaType *string `json:"mediaType,omitempty"`

	Config *ManifestDescriptor `json:"config,omitempty"`

	// Manifest引用的镜像层描述信息列表
	Layers         *[]ManifestDescriptor `json:"layers,omitempty"`
	HttpStatusCode int                   `json:"-"`
}

func (o ShowInstanceArtifactManifestResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowInstanceArtifactManifestResponse struct{}"
	}

	return strings.Join([]string{"ShowInstanceArtifactManifestResponse", string(data)}, " ")
}
