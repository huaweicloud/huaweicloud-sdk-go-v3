package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowRepoTagConfigResponse Response Object
type ShowRepoTagConfigResponse struct {

	// 镜像的CPU架构
	Architecture *string `json:"architecture,omitempty"`

	Config *ImageContainerConfig `json:"config,omitempty"`

	// 创建镜像的容器ID
	Container *string `json:"container,omitempty"`

	ContainerConfig *ImageContainerConfig `json:"container_config,omitempty"`

	// 镜像的创建时间，UTC时间格式
	Created *string `json:"created,omitempty"`

	// 构建镜像的Docker版本
	DockerVersion *string `json:"docker_version,omitempty"`

	// 镜像的构建历史列表
	History *[]ImageConfigHistory `json:"history,omitempty"`

	// 镜像的操作系统类型
	Os *string `json:"os,omitempty"`

	Rootfs         *ImageConfigRootfs `json:"rootfs,omitempty"`
	HttpStatusCode int                `json:"-"`
}

func (o ShowRepoTagConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowRepoTagConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowRepoTagConfigResponse", string(data)}, " ")
}
