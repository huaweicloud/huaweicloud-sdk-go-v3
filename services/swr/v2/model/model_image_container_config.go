package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ImageContainerConfig struct {

	// 容器的主机名
	Hostname *string `json:"Hostname,omitempty"`

	// 容器的域名
	Domainname *string `json:"Domainname,omitempty"`

	// 容器内运行进程的用户
	User *string `json:"User,omitempty"`

	// 是否绑定标准输入
	AttachStdin *bool `json:"AttachStdin,omitempty"`

	// 是否绑定标准输出
	AttachStdout *bool `json:"AttachStdout,omitempty"`

	// 是否绑定标准错误输出
	AttachStderr *bool `json:"AttachStderr,omitempty"`

	// 是否分配伪终端
	Tty *bool `json:"Tty,omitempty"`

	// 是否保持标准输入开启
	OpenStdin *bool `json:"OpenStdin,omitempty"`

	// 是否在客户端断开连接后关闭标准输入
	StdinOnce *bool `json:"StdinOnce,omitempty"`

	// 容器的环境变量列表
	Env *[]string `json:"Env,omitempty"`

	// 容器的启动命令
	Cmd *[]string `json:"Cmd,omitempty"`

	// 容器引用的镜像摘要
	Image *string `json:"Image,omitempty"`

	// 容器挂载的卷配置
	Volumes *interface{} `json:"Volumes,omitempty"`

	// 容器的工作目录
	WorkingDir *string `json:"WorkingDir,omitempty"`

	// 容器的入口命令
	Entrypoint *[]string `json:"Entrypoint,omitempty"`

	// 镜像被作为基础镜像构建时触发的命令
	OnBuild *[]string `json:"OnBuild,omitempty"`

	// 容器的标签
	Labels *interface{} `json:"Labels,omitempty"`
}

func (o ImageContainerConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ImageContainerConfig struct{}"
	}

	return strings.Join([]string{"ImageContainerConfig", string(data)}, " ")
}
