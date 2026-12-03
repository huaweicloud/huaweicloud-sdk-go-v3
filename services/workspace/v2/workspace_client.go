package v2

import (
	httpclient "github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/workspace/v2/model"
)

type WorkspaceClient struct {
	HcClient *httpclient.HcHttpClient
}

func NewWorkspaceClient(hcClient *httpclient.HcHttpClient) *WorkspaceClient {
	return &WorkspaceClient{HcClient: hcClient}
}

func WorkspaceClientBuilder() *httpclient.HcHttpClientBuilder {
	builder := httpclient.NewHcHttpClientBuilder()
	return builder
}

// ListAccessAddressBackupConfig 获取云办公服务接入地址备份配置
//
// 该接口用于获取云办公服务接入地址备份配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAccessAddressBackupConfig(request *model.ListAccessAddressBackupConfigRequest) (*model.ListAccessAddressBackupConfigResponse, error) {
	requestDef := GenReqDefForListAccessAddressBackupConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAccessAddressBackupConfigResponse), nil
	}
}

// ListAccessAddressBackupConfigInvoker 获取云办公服务接入地址备份配置
func (c *WorkspaceClient) ListAccessAddressBackupConfigInvoker(request *model.ListAccessAddressBackupConfigRequest) *ListAccessAddressBackupConfigInvoker {
	requestDef := GenReqDefForListAccessAddressBackupConfig()
	return &ListAccessAddressBackupConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAccessAddressBackupConfig 修改云办公服务接入地址备份配置
//
// 该接口用于修改云办公服务接入地址备份配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAccessAddressBackupConfig(request *model.UpdateAccessAddressBackupConfigRequest) (*model.UpdateAccessAddressBackupConfigResponse, error) {
	requestDef := GenReqDefForUpdateAccessAddressBackupConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAccessAddressBackupConfigResponse), nil
	}
}

// UpdateAccessAddressBackupConfigInvoker 修改云办公服务接入地址备份配置
func (c *WorkspaceClient) UpdateAccessAddressBackupConfigInvoker(request *model.UpdateAccessAddressBackupConfigRequest) *UpdateAccessAddressBackupConfigInvoker {
	requestDef := GenReqDefForUpdateAccessAddressBackupConfig()
	return &UpdateAccessAddressBackupConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteAccessPolicies 删除接入策略
//
// 该接口用于删除指定接入策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteAccessPolicies(request *model.BatchDeleteAccessPoliciesRequest) (*model.BatchDeleteAccessPoliciesResponse, error) {
	requestDef := GenReqDefForBatchDeleteAccessPolicies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteAccessPoliciesResponse), nil
	}
}

// BatchDeleteAccessPoliciesInvoker 删除接入策略
func (c *WorkspaceClient) BatchDeleteAccessPoliciesInvoker(request *model.BatchDeleteAccessPoliciesRequest) *BatchDeleteAccessPoliciesInvoker {
	requestDef := GenReqDefForBatchDeleteAccessPolicies()
	return &BatchDeleteAccessPoliciesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateAccessPolicy 创建接入策略
//
// 该接口用于创建接入策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateAccessPolicy(request *model.CreateAccessPolicyRequest) (*model.CreateAccessPolicyResponse, error) {
	requestDef := GenReqDefForCreateAccessPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateAccessPolicyResponse), nil
	}
}

// CreateAccessPolicyInvoker 创建接入策略
func (c *WorkspaceClient) CreateAccessPolicyInvoker(request *model.CreateAccessPolicyRequest) *CreateAccessPolicyInvoker {
	requestDef := GenReqDefForCreateAccessPolicy()
	return &CreateAccessPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportIpTemplate 导入ip模板下载
//
// 该接口用于导入Ip模板下载。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportIpTemplate(request *model.ExportIpTemplateRequest) (*model.ExportIpTemplateResponse, error) {
	requestDef := GenReqDefForExportIpTemplate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportIpTemplateResponse), nil
	}
}

// ExportIpTemplateInvoker 导入ip模板下载
func (c *WorkspaceClient) ExportIpTemplateInvoker(request *model.ExportIpTemplateRequest) *ExportIpTemplateInvoker {
	requestDef := GenReqDefForExportIpTemplate()
	return &ExportIpTemplateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ImportIp 导入ip列表
//
// 以excel文件形式导入ip列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ImportIp(request *model.ImportIpRequest) (*model.ImportIpResponse, error) {
	requestDef := GenReqDefForImportIp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ImportIpResponse), nil
	}
}

// ImportIpInvoker 导入ip列表
func (c *WorkspaceClient) ImportIpInvoker(request *model.ImportIpRequest) *ImportIpInvoker {
	requestDef := GenReqDefForImportIp()
	return &ImportIpInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAccessPolicies 查询接入策略
//
// 该接口用于查询接入策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAccessPolicies(request *model.ListAccessPoliciesRequest) (*model.ListAccessPoliciesResponse, error) {
	requestDef := GenReqDefForListAccessPolicies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAccessPoliciesResponse), nil
	}
}

// ListAccessPoliciesInvoker 查询接入策略
func (c *WorkspaceClient) ListAccessPoliciesInvoker(request *model.ListAccessPoliciesRequest) *ListAccessPoliciesInvoker {
	requestDef := GenReqDefForListAccessPolicies()
	return &ListAccessPoliciesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAccessPolicyObjects 查询指定接入策略的应用对象
//
// 该接口用于查询指定接入策略的应用对象。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAccessPolicyObjects(request *model.ListAccessPolicyObjectsRequest) (*model.ListAccessPolicyObjectsResponse, error) {
	requestDef := GenReqDefForListAccessPolicyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAccessPolicyObjectsResponse), nil
	}
}

// ListAccessPolicyObjectsInvoker 查询指定接入策略的应用对象
func (c *WorkspaceClient) ListAccessPolicyObjectsInvoker(request *model.ListAccessPolicyObjectsRequest) *ListAccessPolicyObjectsInvoker {
	requestDef := GenReqDefForListAccessPolicyObjects()
	return &ListAccessPolicyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAccessPolicy 更新指定接入策略
//
// 该接口用于更新指定接入策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAccessPolicy(request *model.UpdateAccessPolicyRequest) (*model.UpdateAccessPolicyResponse, error) {
	requestDef := GenReqDefForUpdateAccessPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAccessPolicyResponse), nil
	}
}

// UpdateAccessPolicyInvoker 更新指定接入策略
func (c *WorkspaceClient) UpdateAccessPolicyInvoker(request *model.UpdateAccessPolicyRequest) *UpdateAccessPolicyInvoker {
	requestDef := GenReqDefForUpdateAccessPolicy()
	return &UpdateAccessPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAccessPolicyObjects 更新指定接入策略的应用对象
//
// 该接口用于更新指定接入策略的应用对象。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAccessPolicyObjects(request *model.UpdateAccessPolicyObjectsRequest) (*model.UpdateAccessPolicyObjectsResponse, error) {
	requestDef := GenReqDefForUpdateAccessPolicyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAccessPolicyObjectsResponse), nil
	}
}

// UpdateAccessPolicyObjectsInvoker 更新指定接入策略的应用对象
func (c *WorkspaceClient) UpdateAccessPolicyObjectsInvoker(request *model.UpdateAccessPolicyObjectsRequest) *UpdateAccessPolicyObjectsInvoker {
	requestDef := GenReqDefForUpdateAccessPolicyObjects()
	return &UpdateAccessPolicyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateAgencies 开通委托功能
//
// 开通委托功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateAgencies(request *model.CreateAgenciesRequest) (*model.CreateAgenciesResponse, error) {
	requestDef := GenReqDefForCreateAgencies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateAgenciesResponse), nil
	}
}

// CreateAgenciesInvoker 开通委托功能
func (c *WorkspaceClient) CreateAgenciesInvoker(request *model.CreateAgenciesRequest) *CreateAgenciesInvoker {
	requestDef := GenReqDefForCreateAgencies()
	return &CreateAgenciesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAgencies 查询委托功能
//
// 查询委托功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAgencies(request *model.ListAgenciesRequest) (*model.ListAgenciesResponse, error) {
	requestDef := GenReqDefForListAgencies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAgenciesResponse), nil
	}
}

// ListAgenciesInvoker 查询委托功能
func (c *WorkspaceClient) ListAgenciesInvoker(request *model.ListAgenciesRequest) *ListAgenciesInvoker {
	requestDef := GenReqDefForListAgencies()
	return &ListAgenciesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAgentInstances 查询 Agent 实例列表
//
// 查询 Agent 实例列表，支持多条件筛选、排序和分页。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAgentInstances(request *model.ListAgentInstancesRequest) (*model.ListAgentInstancesResponse, error) {
	requestDef := GenReqDefForListAgentInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAgentInstancesResponse), nil
	}
}

// ListAgentInstancesInvoker 查询 Agent 实例列表
func (c *WorkspaceClient) ListAgentInstancesInvoker(request *model.ListAgentInstancesRequest) *ListAgentInstancesInvoker {
	requestDef := GenReqDefForListAgentInstances()
	return &ListAgentInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceModelGroups 查询 Agent 实例关联的模型分组列表
//
// 根据 Agent 实例 ID 查询其关联的所有模型分组，按优先级升序排列，支持分页。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInstanceModelGroups(request *model.ListInstanceModelGroupsRequest) (*model.ListInstanceModelGroupsResponse, error) {
	requestDef := GenReqDefForListInstanceModelGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceModelGroupsResponse), nil
	}
}

// ListInstanceModelGroupsInvoker 查询 Agent 实例关联的模型分组列表
func (c *WorkspaceClient) ListInstanceModelGroupsInvoker(request *model.ListInstanceModelGroupsRequest) *ListInstanceModelGroupsInvoker {
	requestDef := GenReqDefForListInstanceModelGroups()
	return &ListInstanceModelGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceStatistics 查询 Agent 实例统计信息
//
// 查询 Agent 实例统计信息，包括桌面总数、未配置模型桌面数、未配置通道桌面数、存在风险桌面数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInstanceStatistics(request *model.ListInstanceStatisticsRequest) (*model.ListInstanceStatisticsResponse, error) {
	requestDef := GenReqDefForListInstanceStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceStatisticsResponse), nil
	}
}

// ListInstanceStatisticsInvoker 查询 Agent 实例统计信息
func (c *WorkspaceClient) ListInstanceStatisticsInvoker(request *model.ListInstanceStatisticsRequest) *ListInstanceStatisticsInvoker {
	requestDef := GenReqDefForListInstanceStatistics()
	return &ListInstanceStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSubscribeAiAssistantUsers 查询订阅AI助手的项目，用户组，用户列表
//
// 查询订阅AI助手的项目，用户组，用户列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSubscribeAiAssistantUsers(request *model.ListSubscribeAiAssistantUsersRequest) (*model.ListSubscribeAiAssistantUsersResponse, error) {
	requestDef := GenReqDefForListSubscribeAiAssistantUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSubscribeAiAssistantUsersResponse), nil
	}
}

// ListSubscribeAiAssistantUsersInvoker 查询订阅AI助手的项目，用户组，用户列表
func (c *WorkspaceClient) ListSubscribeAiAssistantUsersInvoker(request *model.ListSubscribeAiAssistantUsersRequest) *ListSubscribeAiAssistantUsersInvoker {
	requestDef := GenReqDefForListSubscribeAiAssistantUsers()
	return &ListSubscribeAiAssistantUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAiAssistantUsageFrequency 查询用户使用频次统计
//
// 查询用户使用频次统计。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAiAssistantUsageFrequency(request *model.ShowAiAssistantUsageFrequencyRequest) (*model.ShowAiAssistantUsageFrequencyResponse, error) {
	requestDef := GenReqDefForShowAiAssistantUsageFrequency()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAiAssistantUsageFrequencyResponse), nil
	}
}

// ShowAiAssistantUsageFrequencyInvoker 查询用户使用频次统计
func (c *WorkspaceClient) ShowAiAssistantUsageFrequencyInvoker(request *model.ShowAiAssistantUsageFrequencyRequest) *ShowAiAssistantUsageFrequencyInvoker {
	requestDef := GenReqDefForShowAiAssistantUsageFrequency()
	return &ShowAiAssistantUsageFrequencyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SubscribeAiAssistant 订阅和取消AI助手
//
// 订阅用户可以使用ai提供的能力。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SubscribeAiAssistant(request *model.SubscribeAiAssistantRequest) (*model.SubscribeAiAssistantResponse, error) {
	requestDef := GenReqDefForSubscribeAiAssistant()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SubscribeAiAssistantResponse), nil
	}
}

// SubscribeAiAssistantInvoker 订阅和取消AI助手
func (c *WorkspaceClient) SubscribeAiAssistantInvoker(request *model.SubscribeAiAssistantRequest) *SubscribeAiAssistantInvoker {
	requestDef := GenReqDefForSubscribeAiAssistant()
	return &SubscribeAiAssistantInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAlarmStatistics 查询告警统计
//
// 返回各级别告警数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAlarmStatistics(request *model.ListAlarmStatisticsRequest) (*model.ListAlarmStatisticsResponse, error) {
	requestDef := GenReqDefForListAlarmStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAlarmStatisticsResponse), nil
	}
}

// ListAlarmStatisticsInvoker 查询告警统计
func (c *WorkspaceClient) ListAlarmStatisticsInvoker(request *model.ListAlarmStatisticsRequest) *ListAlarmStatisticsInvoker {
	requestDef := GenReqDefForListAlarmStatistics()
	return &ListAlarmStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAlarms 查询告警列表
//
// 从ces查询告警列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAlarms(request *model.ListAlarmsRequest) (*model.ListAlarmsResponse, error) {
	requestDef := GenReqDefForListAlarms()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAlarmsResponse), nil
	}
}

// ListAlarmsInvoker 查询告警列表
func (c *WorkspaceClient) ListAlarmsInvoker(request *model.ListAlarmsRequest) *ListAlarmsInvoker {
	requestDef := GenReqDefForListAlarms()
	return &ListAlarmsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteApps 批量删除应用
//
// 批量删除应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteApps(request *model.BatchDeleteAppsRequest) (*model.BatchDeleteAppsResponse, error) {
	requestDef := GenReqDefForBatchDeleteApps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteAppsResponse), nil
	}
}

// BatchDeleteAppsInvoker 批量删除应用
func (c *WorkspaceClient) BatchDeleteAppsInvoker(request *model.BatchDeleteAppsRequest) *BatchDeleteAppsInvoker {
	requestDef := GenReqDefForBatchDeleteApps()
	return &BatchDeleteAppsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteJobs 批量删除job
//
// 批量删除job。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteJobs(request *model.BatchDeleteJobsRequest) (*model.BatchDeleteJobsResponse, error) {
	requestDef := GenReqDefForBatchDeleteJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteJobsResponse), nil
	}
}

// BatchDeleteJobsInvoker 批量删除job
func (c *WorkspaceClient) BatchDeleteJobsInvoker(request *model.BatchDeleteJobsRequest) *BatchDeleteJobsInvoker {
	requestDef := GenReqDefForBatchDeleteJobs()
	return &BatchDeleteJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDisableApps 批量设置不可见
//
// 批量设置不可见。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDisableApps(request *model.BatchDisableAppsRequest) (*model.BatchDisableAppsResponse, error) {
	requestDef := GenReqDefForBatchDisableApps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDisableAppsResponse), nil
	}
}

// BatchDisableAppsInvoker 批量设置不可见
func (c *WorkspaceClient) BatchDisableAppsInvoker(request *model.BatchDisableAppsRequest) *BatchDisableAppsInvoker {
	requestDef := GenReqDefForBatchDisableApps()
	return &BatchDisableAppsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchEnableApps 批量设置可见
//
// 批量设置可见。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchEnableApps(request *model.BatchEnableAppsRequest) (*model.BatchEnableAppsResponse, error) {
	requestDef := GenReqDefForBatchEnableApps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchEnableAppsResponse), nil
	}
}

// BatchEnableAppsInvoker 批量设置可见
func (c *WorkspaceClient) BatchEnableAppsInvoker(request *model.BatchEnableAppsRequest) *BatchEnableAppsInvoker {
	requestDef := GenReqDefForBatchEnableApps()
	return &BatchEnableAppsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchInstallApps 批量自动安装安装应用
//
// 批量自动安装安装应用 (应用需支持静默安装或者解压安装)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchInstallApps(request *model.BatchInstallAppsRequest) (*model.BatchInstallAppsResponse, error) {
	requestDef := GenReqDefForBatchInstallApps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchInstallAppsResponse), nil
	}
}

// BatchInstallAppsInvoker 批量自动安装安装应用
func (c *WorkspaceClient) BatchInstallAppsInvoker(request *model.BatchInstallAppsRequest) *BatchInstallAppsInvoker {
	requestDef := GenReqDefForBatchInstallApps()
	return &BatchInstallAppsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchUpdateAppAuthorizations 批量设置应用授权
//
// 批量设置应用授权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchUpdateAppAuthorizations(request *model.BatchUpdateAppAuthorizationsRequest) (*model.BatchUpdateAppAuthorizationsResponse, error) {
	requestDef := GenReqDefForBatchUpdateAppAuthorizations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchUpdateAppAuthorizationsResponse), nil
	}
}

// BatchUpdateAppAuthorizationsInvoker 批量设置应用授权
func (c *WorkspaceClient) BatchUpdateAppAuthorizationsInvoker(request *model.BatchUpdateAppAuthorizationsRequest) *BatchUpdateAppAuthorizationsInvoker {
	requestDef := GenReqDefForBatchUpdateAppAuthorizations()
	return &BatchUpdateAppAuthorizationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateAndAuthorizeBucket 添加并授权默认桶
//
// 添加并授权默认桶,桶不存在时会自动创建OBS桶。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateAndAuthorizeBucket(request *model.CreateAndAuthorizeBucketRequest) (*model.CreateAndAuthorizeBucketResponse, error) {
	requestDef := GenReqDefForCreateAndAuthorizeBucket()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateAndAuthorizeBucketResponse), nil
	}
}

// CreateAndAuthorizeBucketInvoker 添加并授权默认桶
func (c *WorkspaceClient) CreateAndAuthorizeBucketInvoker(request *model.CreateAndAuthorizeBucketRequest) *CreateAndAuthorizeBucketInvoker {
	requestDef := GenReqDefForCreateAndAuthorizeBucket()
	return &CreateAndAuthorizeBucketInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateBucketCredential 生成访问凭证信息
//
// 生成桶凭证信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateBucketCredential(request *model.CreateBucketCredentialRequest) (*model.CreateBucketCredentialResponse, error) {
	requestDef := GenReqDefForCreateBucketCredential()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateBucketCredentialResponse), nil
	}
}

// CreateBucketCredentialInvoker 生成访问凭证信息
func (c *WorkspaceClient) CreateBucketCredentialInvoker(request *model.CreateBucketCredentialRequest) *CreateBucketCredentialInvoker {
	requestDef := GenReqDefForCreateBucketCredential()
	return &CreateBucketCredentialInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteApp 删除应用
//
// 删除应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteApp(request *model.DeleteAppRequest) (*model.DeleteAppResponse, error) {
	requestDef := GenReqDefForDeleteApp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteAppResponse), nil
	}
}

// DeleteAppInvoker 删除应用
func (c *WorkspaceClient) DeleteAppInvoker(request *model.DeleteAppRequest) *DeleteAppInvoker {
	requestDef := GenReqDefForDeleteApp()
	return &DeleteAppInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// InstallApp 自动安装应用
//
// 自动安装应用(应用需支持静默安装或者解压安装)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) InstallApp(request *model.InstallAppRequest) (*model.InstallAppResponse, error) {
	requestDef := GenReqDefForInstallApp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.InstallAppResponse), nil
	}
}

// InstallAppInvoker 自动安装应用
func (c *WorkspaceClient) InstallAppInvoker(request *model.InstallAppRequest) *InstallAppInvoker {
	requestDef := GenReqDefForInstallApp()
	return &InstallAppInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAppAuthorizations 查询应用授权信息
//
// 查询应用授权信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAppAuthorizations(request *model.ListAppAuthorizationsRequest) (*model.ListAppAuthorizationsResponse, error) {
	requestDef := GenReqDefForListAppAuthorizations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAppAuthorizationsResponse), nil
	}
}

// ListAppAuthorizationsInvoker 查询应用授权信息
func (c *WorkspaceClient) ListAppAuthorizationsInvoker(request *model.ListAppAuthorizationsRequest) *ListAppAuthorizationsInvoker {
	requestDef := GenReqDefForListAppAuthorizations()
	return &ListAppAuthorizationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAppCatalogs 查询应用分类信息
//
// 查询应用分类信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAppCatalogs(request *model.ListAppCatalogsRequest) (*model.ListAppCatalogsResponse, error) {
	requestDef := GenReqDefForListAppCatalogs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAppCatalogsResponse), nil
	}
}

// ListAppCatalogsInvoker 查询应用分类信息
func (c *WorkspaceClient) ListAppCatalogsInvoker(request *model.ListAppCatalogsRequest) *ListAppCatalogsInvoker {
	requestDef := GenReqDefForListAppCatalogs()
	return &ListAppCatalogsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListApps 按照名称分页查询应用
//
// 按照名称分页查询应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListApps(request *model.ListAppsRequest) (*model.ListAppsResponse, error) {
	requestDef := GenReqDefForListApps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAppsResponse), nil
	}
}

// ListAppsInvoker 按照名称分页查询应用
func (c *WorkspaceClient) ListAppsInvoker(request *model.ListAppsRequest) *ListAppsInvoker {
	requestDef := GenReqDefForListApps()
	return &ListAppsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListJobs 查询应用安装job信息
//
// 查询应用安装job信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListJobs(request *model.ListJobsRequest) (*model.ListJobsResponse, error) {
	requestDef := GenReqDefForListJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListJobsResponse), nil
	}
}

// ListJobsInvoker 查询应用安装job信息
func (c *WorkspaceClient) ListJobsInvoker(request *model.ListJobsRequest) *ListJobsInvoker {
	requestDef := GenReqDefForListJobs()
	return &ListJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RetryJobs 重试失败job
//
// 重试指定失败job(仅支持失败job重试，其他类型job重试会响应错误)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RetryJobs(request *model.RetryJobsRequest) (*model.RetryJobsResponse, error) {
	requestDef := GenReqDefForRetryJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RetryJobsResponse), nil
	}
}

// RetryJobsInvoker 重试失败job
func (c *WorkspaceClient) RetryJobsInvoker(request *model.RetryJobsRequest) *RetryJobsInvoker {
	requestDef := GenReqDefForRetryJobs()
	return &RetryJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAppAuthorizations 设置应用授权
//
// 设置应用授权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAppAuthorizations(request *model.UpdateAppAuthorizationsRequest) (*model.UpdateAppAuthorizationsResponse, error) {
	requestDef := GenReqDefForUpdateAppAuthorizations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAppAuthorizationsResponse), nil
	}
}

// UpdateAppAuthorizationsInvoker 设置应用授权
func (c *WorkspaceClient) UpdateAppAuthorizationsInvoker(request *model.UpdateAppAuthorizationsRequest) *UpdateAppAuthorizationsInvoker {
	requestDef := GenReqDefForUpdateAppAuthorizations()
	return &UpdateAppAuthorizationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateUploadedApp 修改应用
//
// 修改应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateUploadedApp(request *model.UpdateUploadedAppRequest) (*model.UpdateUploadedAppResponse, error) {
	requestDef := GenReqDefForUpdateUploadedApp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateUploadedAppResponse), nil
	}
}

// UpdateUploadedAppInvoker 修改应用
func (c *WorkspaceClient) UpdateUploadedAppInvoker(request *model.UpdateUploadedAppRequest) *UpdateUploadedAppInvoker {
	requestDef := GenReqDefForUpdateUploadedApp()
	return &UpdateUploadedAppInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UploadApp 添加应用
//
// 添加应用应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UploadApp(request *model.UploadAppRequest) (*model.UploadAppResponse, error) {
	requestDef := GenReqDefForUploadApp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UploadAppResponse), nil
	}
}

// UploadAppInvoker 添加应用
func (c *WorkspaceClient) UploadAppInvoker(request *model.UploadAppRequest) *UploadAppInvoker {
	requestDef := GenReqDefForUploadApp()
	return &UploadAppInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddRestrictedRule 增加管控规则
//
// 增加管控规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddRestrictedRule(request *model.AddRestrictedRuleRequest) (*model.AddRestrictedRuleResponse, error) {
	requestDef := GenReqDefForAddRestrictedRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddRestrictedRuleResponse), nil
	}
}

// AddRestrictedRuleInvoker 增加管控规则
func (c *WorkspaceClient) AddRestrictedRuleInvoker(request *model.AddRestrictedRuleRequest) *AddRestrictedRuleInvoker {
	requestDef := GenReqDefForAddRestrictedRule()
	return &AddRestrictedRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteAppRules 批量删除规则
//
// 批量删除规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteAppRules(request *model.BatchDeleteAppRulesRequest) (*model.BatchDeleteAppRulesResponse, error) {
	requestDef := GenReqDefForBatchDeleteAppRules()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteAppRulesResponse), nil
	}
}

// BatchDeleteAppRulesInvoker 批量删除规则
func (c *WorkspaceClient) BatchDeleteAppRulesInvoker(request *model.BatchDeleteAppRulesRequest) *BatchDeleteAppRulesInvoker {
	requestDef := GenReqDefForBatchDeleteAppRules()
	return &BatchDeleteAppRulesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateAppRule 创建应用规则
//
// 创建应用规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateAppRule(request *model.CreateAppRuleRequest) (*model.CreateAppRuleResponse, error) {
	requestDef := GenReqDefForCreateAppRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateAppRuleResponse), nil
	}
}

// CreateAppRuleInvoker 创建应用规则
func (c *WorkspaceClient) CreateAppRuleInvoker(request *model.CreateAppRuleRequest) *CreateAppRuleInvoker {
	requestDef := GenReqDefForCreateAppRule()
	return &CreateAppRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteAppRule 删除应用规则
//
// 删除应用规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteAppRule(request *model.DeleteAppRuleRequest) (*model.DeleteAppRuleResponse, error) {
	requestDef := GenReqDefForDeleteAppRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteAppRuleResponse), nil
	}
}

// DeleteAppRuleInvoker 删除应用规则
func (c *WorkspaceClient) DeleteAppRuleInvoker(request *model.DeleteAppRuleRequest) *DeleteAppRuleInvoker {
	requestDef := GenReqDefForDeleteAppRule()
	return &DeleteAppRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteRestrictedRule 批量删除管控规则
//
// 批量删除管控规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteRestrictedRule(request *model.DeleteRestrictedRuleRequest) (*model.DeleteRestrictedRuleResponse, error) {
	requestDef := GenReqDefForDeleteRestrictedRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteRestrictedRuleResponse), nil
	}
}

// DeleteRestrictedRuleInvoker 批量删除管控规则
func (c *WorkspaceClient) DeleteRestrictedRuleInvoker(request *model.DeleteRestrictedRuleRequest) *DeleteRestrictedRuleInvoker {
	requestDef := GenReqDefForDeleteRestrictedRule()
	return &DeleteRestrictedRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DisableRuleRestriction 禁用规则管控
//
// 禁用规则管控。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DisableRuleRestriction(request *model.DisableRuleRestrictionRequest) (*model.DisableRuleRestrictionResponse, error) {
	requestDef := GenReqDefForDisableRuleRestriction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DisableRuleRestrictionResponse), nil
	}
}

// DisableRuleRestrictionInvoker 禁用规则管控
func (c *WorkspaceClient) DisableRuleRestrictionInvoker(request *model.DisableRuleRestrictionRequest) *DisableRuleRestrictionInvoker {
	requestDef := GenReqDefForDisableRuleRestriction()
	return &DisableRuleRestrictionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EnableRuleRestriction 启用规则管控
//
// 启用规则管控。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EnableRuleRestriction(request *model.EnableRuleRestrictionRequest) (*model.EnableRuleRestrictionResponse, error) {
	requestDef := GenReqDefForEnableRuleRestriction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EnableRuleRestrictionResponse), nil
	}
}

// EnableRuleRestrictionInvoker 启用规则管控
func (c *WorkspaceClient) EnableRuleRestrictionInvoker(request *model.EnableRuleRestrictionRequest) *EnableRuleRestrictionInvoker {
	requestDef := GenReqDefForEnableRuleRestriction()
	return &EnableRuleRestrictionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAppRule 查询应用规则
//
// 查询应用规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAppRule(request *model.ListAppRuleRequest) (*model.ListAppRuleResponse, error) {
	requestDef := GenReqDefForListAppRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAppRuleResponse), nil
	}
}

// ListAppRuleInvoker 查询应用规则
func (c *WorkspaceClient) ListAppRuleInvoker(request *model.ListAppRuleRequest) *ListAppRuleInvoker {
	requestDef := GenReqDefForListAppRule()
	return &ListAppRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRestrictedRule 查询管控规则列表
//
// 查询管控规则列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListRestrictedRule(request *model.ListRestrictedRuleRequest) (*model.ListRestrictedRuleResponse, error) {
	requestDef := GenReqDefForListRestrictedRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRestrictedRuleResponse), nil
	}
}

// ListRestrictedRuleInvoker 查询管控规则列表
func (c *WorkspaceClient) ListRestrictedRuleInvoker(request *model.ListRestrictedRuleRequest) *ListRestrictedRuleInvoker {
	requestDef := GenReqDefForListRestrictedRule()
	return &ListRestrictedRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetRuleRestriction 设置管控规则
//
// 设置管控规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SetRuleRestriction(request *model.SetRuleRestrictionRequest) (*model.SetRuleRestrictionResponse, error) {
	requestDef := GenReqDefForSetRuleRestriction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetRuleRestrictionResponse), nil
	}
}

// SetRuleRestrictionInvoker 设置管控规则
func (c *WorkspaceClient) SetRuleRestrictionInvoker(request *model.SetRuleRestrictionRequest) *SetRuleRestrictionInvoker {
	requestDef := GenReqDefForSetRuleRestriction()
	return &SetRuleRestrictionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRuleRestriction 查询管控规则
//
// 查询对应管控规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowRuleRestriction(request *model.ShowRuleRestrictionRequest) (*model.ShowRuleRestrictionResponse, error) {
	requestDef := GenReqDefForShowRuleRestriction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRuleRestrictionResponse), nil
	}
}

// ShowRuleRestrictionInvoker 查询管控规则
func (c *WorkspaceClient) ShowRuleRestrictionInvoker(request *model.ShowRuleRestrictionRequest) *ShowRuleRestrictionInvoker {
	requestDef := GenReqDefForShowRuleRestriction()
	return &ShowRuleRestrictionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAppRule 修改应用规则
//
// 修改应用规则。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAppRule(request *model.UpdateAppRuleRequest) (*model.UpdateAppRuleResponse, error) {
	requestDef := GenReqDefForUpdateAppRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAppRuleResponse), nil
	}
}

// UpdateAppRuleInvoker 修改应用规则
func (c *WorkspaceClient) UpdateAppRuleInvoker(request *model.UpdateAppRuleRequest) *UpdateAppRuleInvoker {
	requestDef := GenReqDefForUpdateAppRule()
	return &UpdateAppRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteAssistAuthConfigs 批量删除辅助认证策略
//
// 根据策略ID列表批量删除辅助认证策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteAssistAuthConfigs(request *model.BatchDeleteAssistAuthConfigsRequest) (*model.BatchDeleteAssistAuthConfigsResponse, error) {
	requestDef := GenReqDefForBatchDeleteAssistAuthConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteAssistAuthConfigsResponse), nil
	}
}

// BatchDeleteAssistAuthConfigsInvoker 批量删除辅助认证策略
func (c *WorkspaceClient) BatchDeleteAssistAuthConfigsInvoker(request *model.BatchDeleteAssistAuthConfigsRequest) *BatchDeleteAssistAuthConfigsInvoker {
	requestDef := GenReqDefForBatchDeleteAssistAuthConfigs()
	return &BatchDeleteAssistAuthConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckStatus 检测相关状态
//
// 检测相关状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckStatus(request *model.CheckStatusRequest) (*model.CheckStatusResponse, error) {
	requestDef := GenReqDefForCheckStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckStatusResponse), nil
	}
}

// CheckStatusInvoker 检测相关状态
func (c *WorkspaceClient) CheckStatusInvoker(request *model.CheckStatusRequest) *CheckStatusInvoker {
	requestDef := GenReqDefForCheckStatus()
	return &CheckStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateAssistAuthMethodConfig 创建辅助认证策略配置
//
// 创建辅助认证策略配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateAssistAuthMethodConfig(request *model.CreateAssistAuthMethodConfigRequest) (*model.CreateAssistAuthMethodConfigResponse, error) {
	requestDef := GenReqDefForCreateAssistAuthMethodConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateAssistAuthMethodConfigResponse), nil
	}
}

// CreateAssistAuthMethodConfigInvoker 创建辅助认证策略配置
func (c *WorkspaceClient) CreateAssistAuthMethodConfigInvoker(request *model.CreateAssistAuthMethodConfigRequest) *CreateAssistAuthMethodConfigInvoker {
	requestDef := GenReqDefForCreateAssistAuthMethodConfig()
	return &CreateAssistAuthMethodConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DownloadMetadata 下载SAML 2.0元数据信息
//
// 下载SAML 2.0元数据信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DownloadMetadata(request *model.DownloadMetadataRequest) (*model.DownloadMetadataResponse, error) {
	requestDef := GenReqDefForDownloadMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DownloadMetadataResponse), nil
	}
}

// DownloadMetadataInvoker 下载SAML 2.0元数据信息
func (c *WorkspaceClient) DownloadMetadataInvoker(request *model.DownloadMetadataRequest) *DownloadMetadataInvoker {
	requestDef := GenReqDefForDownloadMetadata()
	return &DownloadMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DownloadSpMetadata 下载SAML 2.0 SP元数据信息
//
// 下载SAML 2.0 SP元数据信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DownloadSpMetadata(request *model.DownloadSpMetadataRequest) (*model.DownloadSpMetadataResponse, error) {
	requestDef := GenReqDefForDownloadSpMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DownloadSpMetadataResponse), nil
	}
}

// DownloadSpMetadataInvoker 下载SAML 2.0 SP元数据信息
func (c *WorkspaceClient) DownloadSpMetadataInvoker(request *model.DownloadSpMetadataRequest) *DownloadSpMetadataInvoker {
	requestDef := GenReqDefForDownloadSpMetadata()
	return &DownloadSpMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAssistAuthConfigs 查询辅助认证策略列表
//
// 查询辅助认证策略列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAssistAuthConfigs(request *model.ListAssistAuthConfigsRequest) (*model.ListAssistAuthConfigsResponse, error) {
	requestDef := GenReqDefForListAssistAuthConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAssistAuthConfigsResponse), nil
	}
}

// ListAssistAuthConfigsInvoker 查询辅助认证策略列表
func (c *WorkspaceClient) ListAssistAuthConfigsInvoker(request *model.ListAssistAuthConfigsRequest) *ListAssistAuthConfigsInvoker {
	requestDef := GenReqDefForListAssistAuthConfigs()
	return &ListAssistAuthConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAssistAuthConfig 查询辅助认证配置
//
// 查询辅助认证的配置信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAssistAuthConfig(request *model.ShowAssistAuthConfigRequest) (*model.ShowAssistAuthConfigResponse, error) {
	requestDef := GenReqDefForShowAssistAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAssistAuthConfigResponse), nil
	}
}

// ShowAssistAuthConfigInvoker 查询辅助认证配置
func (c *WorkspaceClient) ShowAssistAuthConfigInvoker(request *model.ShowAssistAuthConfigRequest) *ShowAssistAuthConfigInvoker {
	requestDef := GenReqDefForShowAssistAuthConfig()
	return &ShowAssistAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAssistAuthConfigApplyObjects 查询辅助认证应用对象列表
//
// 查询辅助认证应用对象列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAssistAuthConfigApplyObjects(request *model.ShowAssistAuthConfigApplyObjectsRequest) (*model.ShowAssistAuthConfigApplyObjectsResponse, error) {
	requestDef := GenReqDefForShowAssistAuthConfigApplyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAssistAuthConfigApplyObjectsResponse), nil
	}
}

// ShowAssistAuthConfigApplyObjectsInvoker 查询辅助认证应用对象列表
func (c *WorkspaceClient) ShowAssistAuthConfigApplyObjectsInvoker(request *model.ShowAssistAuthConfigApplyObjectsRequest) *ShowAssistAuthConfigApplyObjectsInvoker {
	requestDef := GenReqDefForShowAssistAuthConfigApplyObjects()
	return &ShowAssistAuthConfigApplyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAuthConfig 查询认证登录方式
//
// 查询认证登录方式配置信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAuthConfig(request *model.ShowAuthConfigRequest) (*model.ShowAuthConfigResponse, error) {
	requestDef := GenReqDefForShowAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAuthConfigResponse), nil
	}
}

// ShowAuthConfigInvoker 查询认证登录方式
func (c *WorkspaceClient) ShowAuthConfigInvoker(request *model.ShowAuthConfigRequest) *ShowAuthConfigInvoker {
	requestDef := GenReqDefForShowAuthConfig()
	return &ShowAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAssistAuthConfigApplyObjects 更新辅助认证应用对象列表
//
// 更新辅助认证应用对象列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAssistAuthConfigApplyObjects(request *model.UpdateAssistAuthConfigApplyObjectsRequest) (*model.UpdateAssistAuthConfigApplyObjectsResponse, error) {
	requestDef := GenReqDefForUpdateAssistAuthConfigApplyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAssistAuthConfigApplyObjectsResponse), nil
	}
}

// UpdateAssistAuthConfigApplyObjectsInvoker 更新辅助认证应用对象列表
func (c *WorkspaceClient) UpdateAssistAuthConfigApplyObjectsInvoker(request *model.UpdateAssistAuthConfigApplyObjectsRequest) *UpdateAssistAuthConfigApplyObjectsInvoker {
	requestDef := GenReqDefForUpdateAssistAuthConfigApplyObjects()
	return &UpdateAssistAuthConfigApplyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAssistAuthMethodConfig 更新辅助认证策略配置
//
// 更新辅助认证策略配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAssistAuthMethodConfig(request *model.UpdateAssistAuthMethodConfigRequest) (*model.UpdateAssistAuthMethodConfigResponse, error) {
	requestDef := GenReqDefForUpdateAssistAuthMethodConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAssistAuthMethodConfigResponse), nil
	}
}

// UpdateAssistAuthMethodConfigInvoker 更新辅助认证策略配置
func (c *WorkspaceClient) UpdateAssistAuthMethodConfigInvoker(request *model.UpdateAssistAuthMethodConfigRequest) *UpdateAssistAuthMethodConfigInvoker {
	requestDef := GenReqDefForUpdateAssistAuthMethodConfig()
	return &UpdateAssistAuthMethodConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAuthConfig 增量更新认证配置
//
// 增量更新指定认证配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAuthConfig(request *model.UpdateAuthConfigRequest) (*model.UpdateAuthConfigResponse, error) {
	requestDef := GenReqDefForUpdateAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAuthConfigResponse), nil
	}
}

// UpdateAuthConfigInvoker 增量更新认证配置
func (c *WorkspaceClient) UpdateAuthConfigInvoker(request *model.UpdateAuthConfigRequest) *UpdateAuthConfigInvoker {
	requestDef := GenReqDefForUpdateAuthConfig()
	return &UpdateAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAuthMethodConfig 更新认证策略配置
//
// 更新认证策略配置信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAuthMethodConfig(request *model.UpdateAuthMethodConfigRequest) (*model.UpdateAuthMethodConfigResponse, error) {
	requestDef := GenReqDefForUpdateAuthMethodConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAuthMethodConfigResponse), nil
	}
}

// UpdateAuthMethodConfigInvoker 更新认证策略配置
func (c *WorkspaceClient) UpdateAuthMethodConfigInvoker(request *model.UpdateAuthMethodConfigRequest) *UpdateAuthMethodConfigInvoker {
	requestDef := GenReqDefForUpdateAuthMethodConfig()
	return &UpdateAuthMethodConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ValidateConfig 校验配置是否合法（当前仅支持SAML2配置校验）
//
// 校验配置是否合法（当前仅支持SAML2配置校验）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ValidateConfig(request *model.ValidateConfigRequest) (*model.ValidateConfigResponse, error) {
	requestDef := GenReqDefForValidateConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ValidateConfigResponse), nil
	}
}

// ValidateConfigInvoker 校验配置是否合法（当前仅支持SAML2配置校验）
func (c *WorkspaceClient) ValidateConfigInvoker(request *model.ValidateConfigRequest) *ValidateConfigInvoker {
	requestDef := GenReqDefForValidateConfig()
	return &ValidateConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAvailabilityZones 查询可用分区列表
//
// 该接口用于查询云桌面支持的可用分区列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAvailabilityZones(request *model.ListAvailabilityZonesRequest) (*model.ListAvailabilityZonesResponse, error) {
	requestDef := GenReqDefForListAvailabilityZones()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAvailabilityZonesResponse), nil
	}
}

// ListAvailabilityZonesInvoker 查询可用分区列表
func (c *WorkspaceClient) ListAvailabilityZonesInvoker(request *model.ListAvailabilityZonesRequest) *ListAvailabilityZonesInvoker {
	requestDef := GenReqDefForListAvailabilityZones()
	return &ListAvailabilityZonesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAzs 查询可用分区列表概要
//
// 该接口用于查询云桌面支持的可用分区列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAzs(request *model.ListAzsRequest) (*model.ListAzsResponse, error) {
	requestDef := GenReqDefForListAzs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAzsResponse), nil
	}
}

// ListAzsInvoker 查询可用分区列表概要
func (c *WorkspaceClient) ListAzsInvoker(request *model.ListAzsRequest) *ListAzsInvoker {
	requestDef := GenReqDefForListAzs()
	return &ListAzsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAzDetails 查询可用分区详情
//
// 该接口用于查询云桌面支持的可用分区列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAzDetails(request *model.ShowAzDetailsRequest) (*model.ShowAzDetailsResponse, error) {
	requestDef := GenReqDefForShowAzDetails()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAzDetailsResponse), nil
	}
}

// ShowAzDetailsInvoker 查询可用分区详情
func (c *WorkspaceClient) ShowAzDetailsInvoker(request *model.ShowAzDetailsRequest) *ShowAzDetailsInvoker {
	requestDef := GenReqDefForShowAzDetails()
	return &ShowAzDetailsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateCert 创建证书
//
// 创建证书。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateCert(request *model.CreateCertRequest) (*model.CreateCertResponse, error) {
	requestDef := GenReqDefForCreateCert()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateCertResponse), nil
	}
}

// CreateCertInvoker 创建证书
func (c *WorkspaceClient) CreateCertInvoker(request *model.CreateCertRequest) *CreateCertInvoker {
	requestDef := GenReqDefForCreateCert()
	return &CreateCertInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteCert 删除ca证书
//
// 删除ca证书。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteCert(request *model.DeleteCertRequest) (*model.DeleteCertResponse, error) {
	requestDef := GenReqDefForDeleteCert()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteCertResponse), nil
	}
}

// DeleteCertInvoker 删除ca证书
func (c *WorkspaceClient) DeleteCertInvoker(request *model.DeleteCertRequest) *DeleteCertInvoker {
	requestDef := GenReqDefForDeleteCert()
	return &DeleteCertInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportCertCrlFile 导出ca证书crl文件
//
// 导出ca证书crl文件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportCertCrlFile(request *model.ExportCertCrlFileRequest) (*model.ExportCertCrlFileResponse, error) {
	requestDef := GenReqDefForExportCertCrlFile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportCertCrlFileResponse), nil
	}
}

// ExportCertCrlFileInvoker 导出ca证书crl文件
func (c *WorkspaceClient) ExportCertCrlFileInvoker(request *model.ExportCertCrlFileRequest) *ExportCertCrlFileInvoker {
	requestDef := GenReqDefForExportCertCrlFile()
	return &ExportCertCrlFileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportCertCsrFile 导出ca证书签名请求
//
// 导出ca证书签名请求。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportCertCsrFile(request *model.ExportCertCsrFileRequest) (*model.ExportCertCsrFileResponse, error) {
	requestDef := GenReqDefForExportCertCsrFile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportCertCsrFileResponse), nil
	}
}

// ExportCertCsrFileInvoker 导出ca证书签名请求
func (c *WorkspaceClient) ExportCertCsrFileInvoker(request *model.ExportCertCsrFileRequest) *ExportCertCsrFileInvoker {
	requestDef := GenReqDefForExportCertCsrFile()
	return &ExportCertCsrFileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportCertPemFile 导出ca证书pem文件
//
// 导出ca证书pem文件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportCertPemFile(request *model.ExportCertPemFileRequest) (*model.ExportCertPemFileResponse, error) {
	requestDef := GenReqDefForExportCertPemFile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportCertPemFileResponse), nil
	}
}

// ExportCertPemFileInvoker 导出ca证书pem文件
func (c *WorkspaceClient) ExportCertPemFileInvoker(request *model.ExportCertPemFileRequest) *ExportCertPemFileInvoker {
	requestDef := GenReqDefForExportCertPemFile()
	return &ExportCertPemFileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ImportCert 导入ca子证书
//
// 导入ca子证书。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ImportCert(request *model.ImportCertRequest) (*model.ImportCertResponse, error) {
	requestDef := GenReqDefForImportCert()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ImportCertResponse), nil
	}
}

// ImportCertInvoker 导入ca子证书
func (c *WorkspaceClient) ImportCertInvoker(request *model.ImportCertRequest) *ImportCertInvoker {
	requestDef := GenReqDefForImportCert()
	return &ImportCertInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListCerts 查询CA证书列表
//
// 查询CA证书列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListCerts(request *model.ListCertsRequest) (*model.ListCertsResponse, error) {
	requestDef := GenReqDefForListCerts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCertsResponse), nil
	}
}

// ListCertsInvoker 查询CA证书列表
func (c *WorkspaceClient) ListCertsInvoker(request *model.ListCertsRequest) *ListCertsInvoker {
	requestDef := GenReqDefForListCerts()
	return &ListCertsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetCertStatus 启用或禁用ca证书
//
// 启用或禁用ca证书。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SetCertStatus(request *model.SetCertStatusRequest) (*model.SetCertStatusResponse, error) {
	requestDef := GenReqDefForSetCertStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetCertStatusResponse), nil
	}
}

// SetCertStatusInvoker 启用或禁用ca证书
func (c *WorkspaceClient) SetCertStatusInvoker(request *model.SetCertStatusRequest) *SetCertStatusInvoker {
	requestDef := GenReqDefForSetCertStatus()
	return &SetCertStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowCertDetail 查询ca证书详情
//
// 查询ca证书详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowCertDetail(request *model.ShowCertDetailRequest) (*model.ShowCertDetailResponse, error) {
	requestDef := GenReqDefForShowCertDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowCertDetailResponse), nil
	}
}

// ShowCertDetailInvoker 查询ca证书详情
func (c *WorkspaceClient) ShowCertDetailInvoker(request *model.ShowCertDetailRequest) *ShowCertDetailInvoker {
	requestDef := GenReqDefForShowCertDetail()
	return &ShowCertDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchCheckDesktopRejoinDomain 批量检查加域
//
// 该接口用于批量检查桌面是否支持重新加入AD域。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchCheckDesktopRejoinDomain(request *model.BatchCheckDesktopRejoinDomainRequest) (*model.BatchCheckDesktopRejoinDomainResponse, error) {
	requestDef := GenReqDefForBatchCheckDesktopRejoinDomain()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchCheckDesktopRejoinDomainResponse), nil
	}
}

// BatchCheckDesktopRejoinDomainInvoker 批量检查加域
func (c *WorkspaceClient) BatchCheckDesktopRejoinDomainInvoker(request *model.BatchCheckDesktopRejoinDomainRequest) *BatchCheckDesktopRejoinDomainInvoker {
	requestDef := GenReqDefForBatchCheckDesktopRejoinDomain()
	return &BatchCheckDesktopRejoinDomainInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckDesktopImages 检查桌面镜像是否存在
//
// 用于校验指定桌面列表的桌面镜像，当前是否存在，如果存在返回对应的imageId，不存在就不返回。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckDesktopImages(request *model.CheckDesktopImagesRequest) (*model.CheckDesktopImagesResponse, error) {
	requestDef := GenReqDefForCheckDesktopImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckDesktopImagesResponse), nil
	}
}

// CheckDesktopImagesInvoker 检查桌面镜像是否存在
func (c *WorkspaceClient) CheckDesktopImagesInvoker(request *model.CheckDesktopImagesRequest) *CheckDesktopImagesInvoker {
	requestDef := GenReqDefForCheckDesktopImages()
	return &CheckDesktopImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckSysprepInfo sysprep版本信息检查
//
// 检查sysprep版本信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckSysprepInfo(request *model.CheckSysprepInfoRequest) (*model.CheckSysprepInfoResponse, error) {
	requestDef := GenReqDefForCheckSysprepInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckSysprepInfoResponse), nil
	}
}

// CheckSysprepInfoInvoker sysprep版本信息检查
func (c *WorkspaceClient) CheckSysprepInfoInvoker(request *model.CheckSysprepInfoRequest) *CheckSysprepInfoInvoker {
	requestDef := GenReqDefForCheckSysprepInfo()
	return &CheckSysprepInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListCommonSkills 查询公共技能列表（只读）
//
// 企业租户查询公共技能列表（只读），支持按分类、状态过滤。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListCommonSkills(request *model.ListCommonSkillsRequest) (*model.ListCommonSkillsResponse, error) {
	requestDef := GenReqDefForListCommonSkills()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCommonSkillsResponse), nil
	}
}

// ListCommonSkillsInvoker 查询公共技能列表（只读）
func (c *WorkspaceClient) ListCommonSkillsInvoker(request *model.ListCommonSkillsRequest) *ListCommonSkillsInvoker {
	requestDef := GenReqDefForListCommonSkills()
	return &ListCommonSkillsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowCommonSkill 查询公共技能详情（只读）
//
// 企业租户查询公共技能详情（只读）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowCommonSkill(request *model.ShowCommonSkillRequest) (*model.ShowCommonSkillResponse, error) {
	requestDef := GenReqDefForShowCommonSkill()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowCommonSkillResponse), nil
	}
}

// ShowCommonSkillInvoker 查询公共技能详情（只读）
func (c *WorkspaceClient) ShowCommonSkillInvoker(request *model.ShowCommonSkillRequest) *ShowCommonSkillInvoker {
	requestDef := GenReqDefForShowCommonSkill()
	return &ShowCommonSkillInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// Deprecated: This function is deprecated and will be removed in the future versions.
// ExportUserLoginInfoNew 导出连接记录(待废弃)
//
// 该接口用于导出连接记录，待废弃。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserLoginInfoNew(request *model.ExportUserLoginInfoNewRequest) (*model.ExportUserLoginInfoNewResponse, error) {
	requestDef := GenReqDefForExportUserLoginInfoNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserLoginInfoNewResponse), nil
	}
}

// Deprecated: This function is deprecated and will be removed in the future versions.
// ExportUserLoginInfoNewInvoker 导出连接记录(待废弃)
func (c *WorkspaceClient) ExportUserLoginInfoNewInvoker(request *model.ExportUserLoginInfoNewRequest) *ExportUserLoginInfoNewInvoker {
	requestDef := GenReqDefForExportUserLoginInfoNew()
	return &ExportUserLoginInfoNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHistoryOnlineInfoNew 查询登录人数
//
// 该接口用于查询登录人数，注意查询参数不可全空。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListHistoryOnlineInfoNew(request *model.ListHistoryOnlineInfoNewRequest) (*model.ListHistoryOnlineInfoNewResponse, error) {
	requestDef := GenReqDefForListHistoryOnlineInfoNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHistoryOnlineInfoNewResponse), nil
	}
}

// ListHistoryOnlineInfoNewInvoker 查询登录人数
func (c *WorkspaceClient) ListHistoryOnlineInfoNewInvoker(request *model.ListHistoryOnlineInfoNewRequest) *ListHistoryOnlineInfoNewInvoker {
	requestDef := GenReqDefForListHistoryOnlineInfoNew()
	return &ListHistoryOnlineInfoNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstancesStatus 查询桌面登录状态
//
// 该接口用于查询桌面登录状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInstancesStatus(request *model.ListInstancesStatusRequest) (*model.ListInstancesStatusResponse, error) {
	requestDef := GenReqDefForListInstancesStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesStatusResponse), nil
	}
}

// ListInstancesStatusInvoker 查询桌面登录状态
func (c *WorkspaceClient) ListInstancesStatusInvoker(request *model.ListInstancesStatusRequest) *ListInstancesStatusInvoker {
	requestDef := GenReqDefForListInstancesStatus()
	return &ListInstancesStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListLoginRecordsNew 查询登录信息
//
// 该接口用于查询登录信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListLoginRecordsNew(request *model.ListLoginRecordsNewRequest) (*model.ListLoginRecordsNewResponse, error) {
	requestDef := GenReqDefForListLoginRecordsNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListLoginRecordsNewResponse), nil
	}
}

// ListLoginRecordsNewInvoker 查询登录信息
func (c *WorkspaceClient) ListLoginRecordsNewInvoker(request *model.ListLoginRecordsNewRequest) *ListLoginRecordsNewInvoker {
	requestDef := GenReqDefForListLoginRecordsNew()
	return &ListLoginRecordsNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserConnectionNew 导出连接记录
//
// 该接口用于导出连接记录;
// 最多导出30天内的数据;
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserConnectionNew(request *model.ExportUserConnectionNewRequest) (*model.ExportUserConnectionNewResponse, error) {
	requestDef := GenReqDefForExportUserConnectionNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserConnectionNewResponse), nil
	}
}

// ExportUserConnectionNewInvoker 导出连接记录
func (c *WorkspaceClient) ExportUserConnectionNewInvoker(request *model.ExportUserConnectionNewRequest) *ExportUserConnectionNewInvoker {
	requestDef := GenReqDefForExportUserConnectionNew()
	return &ExportUserConnectionNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AttachInstances 分配用户
//
// 将桌面分配给用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AttachInstances(request *model.AttachInstancesRequest) (*model.AttachInstancesResponse, error) {
	requestDef := GenReqDefForAttachInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AttachInstancesResponse), nil
	}
}

// AttachInstancesInvoker 分配用户
func (c *WorkspaceClient) AttachInstancesInvoker(request *model.AttachInstancesRequest) *AttachInstancesInvoker {
	requestDef := GenReqDefForAttachInstances()
	return &AttachInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchAssociateInstances 预批量分配用户
//
// 预批量将桌面分配给用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchAssociateInstances(request *model.BatchAssociateInstancesRequest) (*model.BatchAssociateInstancesResponse, error) {
	requestDef := GenReqDefForBatchAssociateInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchAssociateInstancesResponse), nil
	}
}

// BatchAssociateInstancesInvoker 预批量分配用户
func (c *WorkspaceClient) BatchAssociateInstancesInvoker(request *model.BatchAssociateInstancesRequest) *BatchAssociateInstancesInvoker {
	requestDef := GenReqDefForBatchAssociateInstances()
	return &BatchAssociateInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchAttachInstances 批量分配用户
//
// 批量分配桌面给用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchAttachInstances(request *model.BatchAttachInstancesRequest) (*model.BatchAttachInstancesResponse, error) {
	requestDef := GenReqDefForBatchAttachInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchAttachInstancesResponse), nil
	}
}

// BatchAttachInstancesInvoker 批量分配用户
func (c *WorkspaceClient) BatchAttachInstancesInvoker(request *model.BatchAttachInstancesRequest) *BatchAttachInstancesInvoker {
	requestDef := GenReqDefForBatchAttachInstances()
	return &BatchAttachInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchChangeDesktopNetwork 批量切换桌面网络
//
// 批量切换桌面vpc、子网、ip、安全组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchChangeDesktopNetwork(request *model.BatchChangeDesktopNetworkRequest) (*model.BatchChangeDesktopNetworkResponse, error) {
	requestDef := GenReqDefForBatchChangeDesktopNetwork()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchChangeDesktopNetworkResponse), nil
	}
}

// BatchChangeDesktopNetworkInvoker 批量切换桌面网络
func (c *WorkspaceClient) BatchChangeDesktopNetworkInvoker(request *model.BatchChangeDesktopNetworkRequest) *BatchChangeDesktopNetworkInvoker {
	requestDef := GenReqDefForBatchChangeDesktopNetwork()
	return &BatchChangeDesktopNetworkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteDesktops 批量删除桌面
//
// 批量删除桌面，删除后无法恢复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteDesktops(request *model.BatchDeleteDesktopsRequest) (*model.BatchDeleteDesktopsResponse, error) {
	requestDef := GenReqDefForBatchDeleteDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteDesktopsResponse), nil
	}
}

// BatchDeleteDesktopsInvoker 批量删除桌面
func (c *WorkspaceClient) BatchDeleteDesktopsInvoker(request *model.BatchDeleteDesktopsRequest) *BatchDeleteDesktopsInvoker {
	requestDef := GenReqDefForBatchDeleteDesktops()
	return &BatchDeleteDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDetachInstances 批量解绑用户
//
// 批量将桌面和用户解绑。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDetachInstances(request *model.BatchDetachInstancesRequest) (*model.BatchDetachInstancesResponse, error) {
	requestDef := GenReqDefForBatchDetachInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDetachInstancesResponse), nil
	}
}

// BatchDetachInstancesInvoker 批量解绑用户
func (c *WorkspaceClient) BatchDetachInstancesInvoker(request *model.BatchDetachInstancesRequest) *BatchDetachInstancesInvoker {
	requestDef := GenReqDefForBatchDetachInstances()
	return &BatchDetachInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchInstallAgent 安装监控插件
//
// 批量为桌面安装监控插件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchInstallAgent(request *model.BatchInstallAgentRequest) (*model.BatchInstallAgentResponse, error) {
	requestDef := GenReqDefForBatchInstallAgent()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchInstallAgentResponse), nil
	}
}

// BatchInstallAgentInvoker 安装监控插件
func (c *WorkspaceClient) BatchInstallAgentInvoker(request *model.BatchInstallAgentRequest) *BatchInstallAgentInvoker {
	requestDef := GenReqDefForBatchInstallAgent()
	return &BatchInstallAgentInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchLogoffDesktops 批量注销桌面
//
// 批量注销桌面。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchLogoffDesktops(request *model.BatchLogoffDesktopsRequest) (*model.BatchLogoffDesktopsResponse, error) {
	requestDef := GenReqDefForBatchLogoffDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchLogoffDesktopsResponse), nil
	}
}

// BatchLogoffDesktopsInvoker 批量注销桌面
func (c *WorkspaceClient) BatchLogoffDesktopsInvoker(request *model.BatchLogoffDesktopsRequest) *BatchLogoffDesktopsInvoker {
	requestDef := GenReqDefForBatchLogoffDesktops()
	return &BatchLogoffDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchMoveDesktops 调整桌面归属
//
// 调整桌面归属。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchMoveDesktops(request *model.BatchMoveDesktopsRequest) (*model.BatchMoveDesktopsResponse, error) {
	requestDef := GenReqDefForBatchMoveDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchMoveDesktopsResponse), nil
	}
}

// BatchMoveDesktopsInvoker 调整桌面归属
func (c *WorkspaceClient) BatchMoveDesktopsInvoker(request *model.BatchMoveDesktopsRequest) *BatchMoveDesktopsInvoker {
	requestDef := GenReqDefForBatchMoveDesktops()
	return &BatchMoveDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRebuildDesktopsSystemDisk 重建桌面
//
// 批量重建桌面系统盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchRebuildDesktopsSystemDisk(request *model.BatchRebuildDesktopsSystemDiskRequest) (*model.BatchRebuildDesktopsSystemDiskResponse, error) {
	requestDef := GenReqDefForBatchRebuildDesktopsSystemDisk()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRebuildDesktopsSystemDiskResponse), nil
	}
}

// BatchRebuildDesktopsSystemDiskInvoker 重建桌面
func (c *WorkspaceClient) BatchRebuildDesktopsSystemDiskInvoker(request *model.BatchRebuildDesktopsSystemDiskRequest) *BatchRebuildDesktopsSystemDiskInvoker {
	requestDef := GenReqDefForBatchRebuildDesktopsSystemDisk()
	return &BatchRebuildDesktopsSystemDiskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRunDesktops 操作桌面
//
// 批量操作桌面，用于批量开机、关机、休眠和重启。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchRunDesktops(request *model.BatchRunDesktopsRequest) (*model.BatchRunDesktopsResponse, error) {
	requestDef := GenReqDefForBatchRunDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRunDesktopsResponse), nil
	}
}

// BatchRunDesktopsInvoker 操作桌面
func (c *WorkspaceClient) BatchRunDesktopsInvoker(request *model.BatchRunDesktopsRequest) *BatchRunDesktopsInvoker {
	requestDef := GenReqDefForBatchRunDesktops()
	return &BatchRunDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchStopDesktopProcesses 批量终止桌面进程
//
// 批量终止指定桌面上的进程。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchStopDesktopProcesses(request *model.BatchStopDesktopProcessesRequest) (*model.BatchStopDesktopProcessesResponse, error) {
	requestDef := GenReqDefForBatchStopDesktopProcesses()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchStopDesktopProcessesResponse), nil
	}
}

// BatchStopDesktopProcessesInvoker 批量终止桌面进程
func (c *WorkspaceClient) BatchStopDesktopProcessesInvoker(request *model.BatchStopDesktopProcessesRequest) *BatchStopDesktopProcessesInvoker {
	requestDef := GenReqDefForBatchStopDesktopProcesses()
	return &BatchStopDesktopProcessesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchUpdateDesktopDomain 批量重新加入AD域
//
// 该接口用于Windows桌面批量重新加入AD域，一般用于解决桌面脱域的情况使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchUpdateDesktopDomain(request *model.BatchUpdateDesktopDomainRequest) (*model.BatchUpdateDesktopDomainResponse, error) {
	requestDef := GenReqDefForBatchUpdateDesktopDomain()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchUpdateDesktopDomainResponse), nil
	}
}

// BatchUpdateDesktopDomainInvoker 批量重新加入AD域
func (c *WorkspaceClient) BatchUpdateDesktopDomainInvoker(request *model.BatchUpdateDesktopDomainRequest) *BatchUpdateDesktopDomainInvoker {
	requestDef := GenReqDefForBatchUpdateDesktopDomain()
	return &BatchUpdateDesktopDomainInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CancelRemoteAssistance 取消远程协助
//
// 取消远程协助。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CancelRemoteAssistance(request *model.CancelRemoteAssistanceRequest) (*model.CancelRemoteAssistanceResponse, error) {
	requestDef := GenReqDefForCancelRemoteAssistance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CancelRemoteAssistanceResponse), nil
	}
}

// CancelRemoteAssistanceInvoker 取消远程协助
func (c *WorkspaceClient) CancelRemoteAssistanceInvoker(request *model.CancelRemoteAssistanceRequest) *CancelRemoteAssistanceInvoker {
	requestDef := GenReqDefForCancelRemoteAssistance()
	return &CancelRemoteAssistanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeDesktopNetwork 切换桌面网络
//
// 切换桌面vpc、子网、ip、安全组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ChangeDesktopNetwork(request *model.ChangeDesktopNetworkRequest) (*model.ChangeDesktopNetworkResponse, error) {
	requestDef := GenReqDefForChangeDesktopNetwork()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeDesktopNetworkResponse), nil
	}
}

// ChangeDesktopNetworkInvoker 切换桌面网络
func (c *WorkspaceClient) ChangeDesktopNetworkInvoker(request *model.ChangeDesktopNetworkRequest) *ChangeDesktopNetworkInvoker {
	requestDef := GenReqDefForChangeDesktopNetwork()
	return &ChangeDesktopNetworkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeDesktopToImage 桌面转镜像
//
// 桌面转镜像。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ChangeDesktopToImage(request *model.ChangeDesktopToImageRequest) (*model.ChangeDesktopToImageResponse, error) {
	requestDef := GenReqDefForChangeDesktopToImage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeDesktopToImageResponse), nil
	}
}

// ChangeDesktopToImageInvoker 桌面转镜像
func (c *WorkspaceClient) ChangeDesktopToImageInvoker(request *model.ChangeDesktopToImageRequest) *ChangeDesktopToImageInvoker {
	requestDef := GenReqDefForChangeDesktopToImage()
	return &ChangeDesktopToImageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeUserPrivilegeGroup 批量修改用户权限组
//
// 批量修改用户权限组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ChangeUserPrivilegeGroup(request *model.ChangeUserPrivilegeGroupRequest) (*model.ChangeUserPrivilegeGroupResponse, error) {
	requestDef := GenReqDefForChangeUserPrivilegeGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeUserPrivilegeGroupResponse), nil
	}
}

// ChangeUserPrivilegeGroupInvoker 批量修改用户权限组
func (c *WorkspaceClient) ChangeUserPrivilegeGroupInvoker(request *model.ChangeUserPrivilegeGroupRequest) *ChangeUserPrivilegeGroupInvoker {
	requestDef := GenReqDefForChangeUserPrivilegeGroup()
	return &ChangeUserPrivilegeGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktop 创建桌面
//
// 创建桌面，并将此桌面分配给用户，当桌面创建成功后用户可以登录使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktop(request *model.CreateDesktopRequest) (*model.CreateDesktopResponse, error) {
	requestDef := GenReqDefForCreateDesktop()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopResponse), nil
	}
}

// CreateDesktopInvoker 创建桌面
func (c *WorkspaceClient) CreateDesktopInvoker(request *model.CreateDesktopRequest) *CreateDesktopInvoker {
	requestDef := GenReqDefForCreateDesktop()
	return &CreateDesktopInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateRemoteAssistance 创建远程协助
//
// 创建远程协助。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateRemoteAssistance(request *model.CreateRemoteAssistanceRequest) (*model.CreateRemoteAssistanceResponse, error) {
	requestDef := GenReqDefForCreateRemoteAssistance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateRemoteAssistanceResponse), nil
	}
}

// CreateRemoteAssistanceInvoker 创建远程协助
func (c *WorkspaceClient) CreateRemoteAssistanceInvoker(request *model.CreateRemoteAssistanceRequest) *CreateRemoteAssistanceInvoker {
	requestDef := GenReqDefForCreateRemoteAssistance()
	return &CreateRemoteAssistanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDesktop 删除单个桌面
//
// 删除单个桌面，删除后无法恢复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteDesktop(request *model.DeleteDesktopRequest) (*model.DeleteDesktopResponse, error) {
	requestDef := GenReqDefForDeleteDesktop()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDesktopResponse), nil
	}
}

// DeleteDesktopInvoker 删除单个桌面
func (c *WorkspaceClient) DeleteDesktopInvoker(request *model.DeleteDesktopRequest) *DeleteDesktopInvoker {
	requestDef := GenReqDefForDeleteDesktop()
	return &DeleteDesktopInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DetachInstances 解绑用户
//
// 将桌面和用户解绑。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DetachInstances(request *model.DetachInstancesRequest) (*model.DetachInstancesResponse, error) {
	requestDef := GenReqDefForDetachInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DetachInstancesResponse), nil
	}
}

// DetachInstancesInvoker 解绑用户
func (c *WorkspaceClient) DetachInstancesInvoker(request *model.DetachInstancesRequest) *DetachInstancesInvoker {
	requestDef := GenReqDefForDetachInstances()
	return &DetachInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportDesktopVersionList 导出该版本的桌面列表
//
// 根据agent版本号、操作系统类型、桌面名称、用户名等条件导出桌面版本列表的Excel文件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportDesktopVersionList(request *model.ExportDesktopVersionListRequest) (*model.ExportDesktopVersionListResponse, error) {
	requestDef := GenReqDefForExportDesktopVersionList()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportDesktopVersionListResponse), nil
	}
}

// ExportDesktopVersionListInvoker 导出该版本的桌面列表
func (c *WorkspaceClient) ExportDesktopVersionListInvoker(request *model.ExportDesktopVersionListRequest) *ExportDesktopVersionListInvoker {
	requestDef := GenReqDefForExportDesktopVersionList()
	return &ExportDesktopVersionListInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAgentsInstallCondition 查询桌面安装监控插件详情
//
// 展示桌面安装监控插件详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAgentsInstallCondition(request *model.ListAgentsInstallConditionRequest) (*model.ListAgentsInstallConditionResponse, error) {
	requestDef := GenReqDefForListAgentsInstallCondition()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAgentsInstallConditionResponse), nil
	}
}

// ListAgentsInstallConditionInvoker 查询桌面安装监控插件详情
func (c *WorkspaceClient) ListAgentsInstallConditionInvoker(request *model.ListAgentsInstallConditionRequest) *ListAgentsInstallConditionInvoker {
	requestDef := GenReqDefForListAgentsInstallCondition()
	return &ListAgentsInstallConditionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopActions 查询桌面开关机信息
//
// 获取桌面开关机信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopActions(request *model.ListDesktopActionsRequest) (*model.ListDesktopActionsResponse, error) {
	requestDef := GenReqDefForListDesktopActions()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopActionsResponse), nil
	}
}

// ListDesktopActionsInvoker 查询桌面开关机信息
func (c *WorkspaceClient) ListDesktopActionsInvoker(request *model.ListDesktopActionsRequest) *ListDesktopActionsInvoker {
	requestDef := GenReqDefForListDesktopActions()
	return &ListDesktopActionsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopDetachInfo 查询桌面解绑信息
//
// 查询桌面解绑信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopDetachInfo(request *model.ListDesktopDetachInfoRequest) (*model.ListDesktopDetachInfoResponse, error) {
	requestDef := GenReqDefForListDesktopDetachInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopDetachInfoResponse), nil
	}
}

// ListDesktopDetachInfoInvoker 查询桌面解绑信息
func (c *WorkspaceClient) ListDesktopDetachInfoInvoker(request *model.ListDesktopDetachInfoRequest) *ListDesktopDetachInfoInvoker {
	requestDef := GenReqDefForListDesktopDetachInfo()
	return &ListDesktopDetachInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopProcesses 获取桌面实时进程列表
//
// 获取指定桌面的实时进程详细信息列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopProcesses(request *model.ListDesktopProcessesRequest) (*model.ListDesktopProcessesResponse, error) {
	requestDef := GenReqDefForListDesktopProcesses()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopProcessesResponse), nil
	}
}

// ListDesktopProcessesInvoker 获取桌面实时进程列表
func (c *WorkspaceClient) ListDesktopProcessesInvoker(request *model.ListDesktopProcessesRequest) *ListDesktopProcessesInvoker {
	requestDef := GenReqDefForListDesktopProcesses()
	return &ListDesktopProcessesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopStatisticsByVersion 查询桌面版本统计信息
//
// 查询每个桌面版本下的桌面数量统计信息，支持按版本号过滤。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopStatisticsByVersion(request *model.ListDesktopStatisticsByVersionRequest) (*model.ListDesktopStatisticsByVersionResponse, error) {
	requestDef := GenReqDefForListDesktopStatisticsByVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopStatisticsByVersionResponse), nil
	}
}

// ListDesktopStatisticsByVersionInvoker 查询桌面版本统计信息
func (c *WorkspaceClient) ListDesktopStatisticsByVersionInvoker(request *model.ListDesktopStatisticsByVersionRequest) *ListDesktopStatisticsByVersionInvoker {
	requestDef := GenReqDefForListDesktopStatisticsByVersion()
	return &ListDesktopStatisticsByVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopVersion 查询该版本的桌面列表
//
// 根据agent版本号、操作系统类型、桌面名称、用户名等条件查询桌面版本信息列表，支持分页查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopVersion(request *model.ListDesktopVersionRequest) (*model.ListDesktopVersionResponse, error) {
	requestDef := GenReqDefForListDesktopVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopVersionResponse), nil
	}
}

// ListDesktopVersionInvoker 查询该版本的桌面列表
func (c *WorkspaceClient) ListDesktopVersionInvoker(request *model.ListDesktopVersionRequest) *ListDesktopVersionInvoker {
	requestDef := GenReqDefForListDesktopVersion()
	return &ListDesktopVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktops 查询桌面列表
//
// 该接口用于查询桌面虚拟机列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktops(request *model.ListDesktopsRequest) (*model.ListDesktopsResponse, error) {
	requestDef := GenReqDefForListDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsResponse), nil
	}
}

// ListDesktopsInvoker 查询桌面列表
func (c *WorkspaceClient) ListDesktopsInvoker(request *model.ListDesktopsRequest) *ListDesktopsInvoker {
	requestDef := GenReqDefForListDesktops()
	return &ListDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopsConnectStatus 查询桌面连接状态列表
//
// 查询桌面连接状态列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopsConnectStatus(request *model.ListDesktopsConnectStatusRequest) (*model.ListDesktopsConnectStatusResponse, error) {
	requestDef := GenReqDefForListDesktopsConnectStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsConnectStatusResponse), nil
	}
}

// ListDesktopsConnectStatusInvoker 查询桌面连接状态列表
func (c *WorkspaceClient) ListDesktopsConnectStatusInvoker(request *model.ListDesktopsConnectStatusRequest) *ListDesktopsConnectStatusInvoker {
	requestDef := GenReqDefForListDesktopsConnectStatus()
	return &ListDesktopsConnectStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopsDetail 查询桌面详情列表
//
// 查询桌面详情信息列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopsDetail(request *model.ListDesktopsDetailRequest) (*model.ListDesktopsDetailResponse, error) {
	requestDef := GenReqDefForListDesktopsDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsDetailResponse), nil
	}
}

// ListDesktopsDetailInvoker 查询桌面详情列表
func (c *WorkspaceClient) ListDesktopsDetailInvoker(request *model.ListDesktopsDetailRequest) *ListDesktopsDetailInvoker {
	requestDef := GenReqDefForListDesktopsDetail()
	return &ListDesktopsDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RegisterDomain 重新加入AD域
//
// 该接口用于Windows桌面重新加入AD域，一般用于解决桌面脱域的情况使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RegisterDomain(request *model.RegisterDomainRequest) (*model.RegisterDomainResponse, error) {
	requestDef := GenReqDefForRegisterDomain()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RegisterDomainResponse), nil
	}
}

// RegisterDomainInvoker 重新加入AD域
func (c *WorkspaceClient) RegisterDomainInvoker(request *model.RegisterDomainRequest) *RegisterDomainInvoker {
	requestDef := GenReqDefForRegisterDomain()
	return &RegisterDomainInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResizeDesktop 变更规格
//
// 变更云桌面规格，只支持变更CPU和内存，不支持变更磁盘，不支持同规格互相变更。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ResizeDesktop(request *model.ResizeDesktopRequest) (*model.ResizeDesktopResponse, error) {
	requestDef := GenReqDefForResizeDesktop()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResizeDesktopResponse), nil
	}
}

// ResizeDesktopInvoker 变更规格
func (c *WorkspaceClient) ResizeDesktopInvoker(request *model.ResizeDesktopRequest) *ResizeDesktopInvoker {
	requestDef := GenReqDefForResizeDesktop()
	return &ResizeDesktopInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SendNotifications 发送消息通知
//
// 用于管理员向桌面发送消息通知。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SendNotifications(request *model.SendNotificationsRequest) (*model.SendNotificationsResponse, error) {
	requestDef := GenReqDefForSendNotifications()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SendNotificationsResponse), nil
	}
}

// SendNotificationsInvoker 发送消息通知
func (c *WorkspaceClient) SendNotificationsInvoker(request *model.SendNotificationsRequest) *SendNotificationsInvoker {
	requestDef := GenReqDefForSendNotifications()
	return &SendNotificationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetMaintenanceMode 批量设置桌面维护模式
//
// 批量设置桌面管理员维护模式。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SetMaintenanceMode(request *model.SetMaintenanceModeRequest) (*model.SetMaintenanceModeResponse, error) {
	requestDef := GenReqDefForSetMaintenanceMode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetMaintenanceModeResponse), nil
	}
}

// SetMaintenanceModeInvoker 批量设置桌面维护模式
func (c *WorkspaceClient) SetMaintenanceModeInvoker(request *model.SetMaintenanceModeRequest) *SetMaintenanceModeInvoker {
	requestDef := GenReqDefForSetMaintenanceMode()
	return &SetMaintenanceModeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopDetail 查询单个桌面详情
//
// 指定桌面Id查询详细信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopDetail(request *model.ShowDesktopDetailRequest) (*model.ShowDesktopDetailResponse, error) {
	requestDef := GenReqDefForShowDesktopDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopDetailResponse), nil
	}
}

// ShowDesktopDetailInvoker 查询单个桌面详情
func (c *WorkspaceClient) ShowDesktopDetailInvoker(request *model.ShowDesktopDetailRequest) *ShowDesktopDetailInvoker {
	requestDef := GenReqDefForShowDesktopDetail()
	return &ShowDesktopDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopMonitorData 查询桌面监控信息
//
// 该接口可获取某一计算机在一段时间段(范围：1小时到30天)的数据信息（例如CPU占用率、内存占用率、用户的在线时间段等），最长数据保存时间不能超过180天。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopMonitorData(request *model.ShowDesktopMonitorDataRequest) (*model.ShowDesktopMonitorDataResponse, error) {
	requestDef := GenReqDefForShowDesktopMonitorData()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopMonitorDataResponse), nil
	}
}

// ShowDesktopMonitorDataInvoker 查询桌面监控信息
func (c *WorkspaceClient) ShowDesktopMonitorDataInvoker(request *model.ShowDesktopMonitorDataRequest) *ShowDesktopMonitorDataInvoker {
	requestDef := GenReqDefForShowDesktopMonitorData()
	return &ShowDesktopMonitorDataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopNetwork 查询桌面网络
//
// 查询桌面vpc、子网、privateIp、EIP、安全组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopNetwork(request *model.ShowDesktopNetworkRequest) (*model.ShowDesktopNetworkResponse, error) {
	requestDef := GenReqDefForShowDesktopNetwork()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopNetworkResponse), nil
	}
}

// ShowDesktopNetworkInvoker 查询桌面网络
func (c *WorkspaceClient) ShowDesktopNetworkInvoker(request *model.ShowDesktopNetworkRequest) *ShowDesktopNetworkInvoker {
	requestDef := GenReqDefForShowDesktopNetwork()
	return &ShowDesktopNetworkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopNetworks 批量查询桌面网络
//
// 查询桌面vpc、子网、privateIp、EIP、安全组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopNetworks(request *model.ShowDesktopNetworksRequest) (*model.ShowDesktopNetworksResponse, error) {
	requestDef := GenReqDefForShowDesktopNetworks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopNetworksResponse), nil
	}
}

// ShowDesktopNetworksInvoker 批量查询桌面网络
func (c *WorkspaceClient) ShowDesktopNetworksInvoker(request *model.ShowDesktopNetworksRequest) *ShowDesktopNetworksInvoker {
	requestDef := GenReqDefForShowDesktopNetworks()
	return &ShowDesktopNetworksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopRemoteAssistanceInfo 根据桌面id查询远程协助信息
//
// 根据桌面id查询远程协助信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopRemoteAssistanceInfo(request *model.ShowDesktopRemoteAssistanceInfoRequest) (*model.ShowDesktopRemoteAssistanceInfoResponse, error) {
	requestDef := GenReqDefForShowDesktopRemoteAssistanceInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopRemoteAssistanceInfoResponse), nil
	}
}

// ShowDesktopRemoteAssistanceInfoInvoker 根据桌面id查询远程协助信息
func (c *WorkspaceClient) ShowDesktopRemoteAssistanceInfoInvoker(request *model.ShowDesktopRemoteAssistanceInfoRequest) *ShowDesktopRemoteAssistanceInfoInvoker {
	requestDef := GenReqDefForShowDesktopRemoteAssistanceInfo()
	return &ShowDesktopRemoteAssistanceInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRemoteConsoleAddress 远程登录控制台
//
// 用于直接获取远程登录控制台地址。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowRemoteConsoleAddress(request *model.ShowRemoteConsoleAddressRequest) (*model.ShowRemoteConsoleAddressResponse, error) {
	requestDef := GenReqDefForShowRemoteConsoleAddress()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRemoteConsoleAddressResponse), nil
	}
}

// ShowRemoteConsoleAddressInvoker 远程登录控制台
func (c *WorkspaceClient) ShowRemoteConsoleAddressInvoker(request *model.ShowRemoteConsoleAddressRequest) *ShowRemoteConsoleAddressInvoker {
	requestDef := GenReqDefForShowRemoteConsoleAddress()
	return &ShowRemoteConsoleAddressInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSysprepInfo 查询sysprep版本信息
//
// 查询sysprep版本信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowSysprepInfo(request *model.ShowSysprepInfoRequest) (*model.ShowSysprepInfoResponse, error) {
	requestDef := GenReqDefForShowSysprepInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSysprepInfoResponse), nil
	}
}

// ShowSysprepInfoInvoker 查询sysprep版本信息
func (c *WorkspaceClient) ShowSysprepInfoInvoker(request *model.ShowSysprepInfoRequest) *ShowSysprepInfoInvoker {
	requestDef := GenReqDefForShowSysprepInfo()
	return &ShowSysprepInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDesktop 修改桌面属性
//
// 修改桌面属性。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDesktop(request *model.UpdateDesktopRequest) (*model.UpdateDesktopResponse, error) {
	requestDef := GenReqDefForUpdateDesktop()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDesktopResponse), nil
	}
}

// UpdateDesktopInvoker 修改桌面属性
func (c *WorkspaceClient) UpdateDesktopInvoker(request *model.UpdateDesktopRequest) *UpdateDesktopInvoker {
	requestDef := GenReqDefForUpdateDesktop()
	return &UpdateDesktopInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDesktopSids 更新桌面SID
//
// 该接口用于桌面sid和WindowsAD中的SID不同时，更新桌面SID使其与AD中的SID保持一致，一般用于解决桌面脱域的情况使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDesktopSids(request *model.UpdateDesktopSidsRequest) (*model.UpdateDesktopSidsResponse, error) {
	requestDef := GenReqDefForUpdateDesktopSids()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDesktopSidsResponse), nil
	}
}

// UpdateDesktopSidsInvoker 更新桌面SID
func (c *WorkspaceClient) UpdateDesktopSidsInvoker(request *model.UpdateDesktopSidsRequest) *UpdateDesktopSidsInvoker {
	requestDef := GenReqDefForUpdateDesktopSids()
	return &UpdateDesktopSidsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDesktopUsername AD场景支持桌面更换关联用户名
//
// AD场景支持桌面更换关联用户名。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDesktopUsername(request *model.UpdateDesktopUsernameRequest) (*model.UpdateDesktopUsernameResponse, error) {
	requestDef := GenReqDefForUpdateDesktopUsername()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDesktopUsernameResponse), nil
	}
}

// UpdateDesktopUsernameInvoker AD场景支持桌面更换关联用户名
func (c *WorkspaceClient) UpdateDesktopUsernameInvoker(request *model.UpdateDesktopUsernameRequest) *UpdateDesktopUsernameInvoker {
	requestDef := GenReqDefForUpdateDesktopUsername()
	return &UpdateDesktopUsernameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteDesktopNamePolicy 批量删除桌面名称策略
//
// 批量删除桌面名称策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteDesktopNamePolicy(request *model.BatchDeleteDesktopNamePolicyRequest) (*model.BatchDeleteDesktopNamePolicyResponse, error) {
	requestDef := GenReqDefForBatchDeleteDesktopNamePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteDesktopNamePolicyResponse), nil
	}
}

// BatchDeleteDesktopNamePolicyInvoker 批量删除桌面名称策略
func (c *WorkspaceClient) BatchDeleteDesktopNamePolicyInvoker(request *model.BatchDeleteDesktopNamePolicyRequest) *BatchDeleteDesktopNamePolicyInvoker {
	requestDef := GenReqDefForBatchDeleteDesktopNamePolicy()
	return &BatchDeleteDesktopNamePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopNamePolicy 创建桌面名称策略
//
// 创建桌面名称策略，用于自动生成桌面名称。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopNamePolicy(request *model.CreateDesktopNamePolicyRequest) (*model.CreateDesktopNamePolicyResponse, error) {
	requestDef := GenReqDefForCreateDesktopNamePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopNamePolicyResponse), nil
	}
}

// CreateDesktopNamePolicyInvoker 创建桌面名称策略
func (c *WorkspaceClient) CreateDesktopNamePolicyInvoker(request *model.CreateDesktopNamePolicyRequest) *CreateDesktopNamePolicyInvoker {
	requestDef := GenReqDefForCreateDesktopNamePolicy()
	return &CreateDesktopNamePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopNamePolicy 获取桌面名称策略
//
// 获取桌面名称策略，用于自动生成桌面名称。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopNamePolicy(request *model.ListDesktopNamePolicyRequest) (*model.ListDesktopNamePolicyResponse, error) {
	requestDef := GenReqDefForListDesktopNamePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopNamePolicyResponse), nil
	}
}

// ListDesktopNamePolicyInvoker 获取桌面名称策略
func (c *WorkspaceClient) ListDesktopNamePolicyInvoker(request *model.ListDesktopNamePolicyRequest) *ListDesktopNamePolicyInvoker {
	requestDef := GenReqDefForListDesktopNamePolicy()
	return &ListDesktopNamePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDesktopNamePolicy 更新桌面名称策略
//
// 更新桌面名称策略，用于自动生成桌面名称。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDesktopNamePolicy(request *model.UpdateDesktopNamePolicyRequest) (*model.UpdateDesktopNamePolicyResponse, error) {
	requestDef := GenReqDefForUpdateDesktopNamePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDesktopNamePolicyResponse), nil
	}
}

// UpdateDesktopNamePolicyInvoker 更新桌面名称策略
func (c *WorkspaceClient) UpdateDesktopNamePolicyInvoker(request *model.UpdateDesktopNamePolicyRequest) *UpdateDesktopNamePolicyInvoker {
	requestDef := GenReqDefForUpdateDesktopNamePolicy()
	return &UpdateDesktopNamePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddDesktopPoolVolumes 桌面池批量添加磁盘
//
// 桌面池批量添加磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddDesktopPoolVolumes(request *model.AddDesktopPoolVolumesRequest) (*model.AddDesktopPoolVolumesResponse, error) {
	requestDef := GenReqDefForAddDesktopPoolVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddDesktopPoolVolumesResponse), nil
	}
}

// AddDesktopPoolVolumesInvoker 桌面池批量添加磁盘
func (c *WorkspaceClient) AddDesktopPoolVolumesInvoker(request *model.AddDesktopPoolVolumesRequest) *AddDesktopPoolVolumesInvoker {
	requestDef := GenReqDefForAddDesktopPoolVolumes()
	return &AddDesktopPoolVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AttachDesktopPoolUser 桌面池绑定用户
//
// 将用户绑定到桌面池。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AttachDesktopPoolUser(request *model.AttachDesktopPoolUserRequest) (*model.AttachDesktopPoolUserResponse, error) {
	requestDef := GenReqDefForAttachDesktopPoolUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AttachDesktopPoolUserResponse), nil
	}
}

// AttachDesktopPoolUserInvoker 桌面池绑定用户
func (c *WorkspaceClient) AttachDesktopPoolUserInvoker(request *model.AttachDesktopPoolUserRequest) *AttachDesktopPoolUserInvoker {
	requestDef := GenReqDefForAttachDesktopPoolUser()
	return &AttachDesktopPoolUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopPool 创建桌面池
//
// 创建桌面池，可将此桌面池分配给用户、用户组，用户登录时会绑定其中一个桌面。
// 注:需通过开通委托功能接口先对云服务进行授权才可以使用该功能
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopPool(request *model.CreateDesktopPoolRequest) (*model.CreateDesktopPoolResponse, error) {
	requestDef := GenReqDefForCreateDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopPoolResponse), nil
	}
}

// CreateDesktopPoolInvoker 创建桌面池
func (c *WorkspaceClient) CreateDesktopPoolInvoker(request *model.CreateDesktopPoolRequest) *CreateDesktopPoolInvoker {
	requestDef := GenReqDefForCreateDesktopPool()
	return &CreateDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopPoolAuthorizedObjects 桌面池授权用户、用户组
//
// 该接口用于桌面池授权用户、用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopPoolAuthorizedObjects(request *model.CreateDesktopPoolAuthorizedObjectsRequest) (*model.CreateDesktopPoolAuthorizedObjectsResponse, error) {
	requestDef := GenReqDefForCreateDesktopPoolAuthorizedObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopPoolAuthorizedObjectsResponse), nil
	}
}

// CreateDesktopPoolAuthorizedObjectsInvoker 桌面池授权用户、用户组
func (c *WorkspaceClient) CreateDesktopPoolAuthorizedObjectsInvoker(request *model.CreateDesktopPoolAuthorizedObjectsRequest) *CreateDesktopPoolAuthorizedObjectsInvoker {
	requestDef := GenReqDefForCreateDesktopPoolAuthorizedObjects()
	return &CreateDesktopPoolAuthorizedObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDesktopPool 删除桌面池
//
// 当桌面池内无桌面时可删除桌面池，桌面池删除后无法恢复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteDesktopPool(request *model.DeleteDesktopPoolRequest) (*model.DeleteDesktopPoolResponse, error) {
	requestDef := GenReqDefForDeleteDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDesktopPoolResponse), nil
	}
}

// DeleteDesktopPoolInvoker 删除桌面池
func (c *WorkspaceClient) DeleteDesktopPoolInvoker(request *model.DeleteDesktopPoolRequest) *DeleteDesktopPoolInvoker {
	requestDef := GenReqDefForDeleteDesktopPool()
	return &DeleteDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDesktopPoolVolumes 桌面池批量删除磁盘
//
// 桌面池批量删除磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteDesktopPoolVolumes(request *model.DeleteDesktopPoolVolumesRequest) (*model.DeleteDesktopPoolVolumesResponse, error) {
	requestDef := GenReqDefForDeleteDesktopPoolVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDesktopPoolVolumesResponse), nil
	}
}

// DeleteDesktopPoolVolumesInvoker 桌面池批量删除磁盘
func (c *WorkspaceClient) DeleteDesktopPoolVolumesInvoker(request *model.DeleteDesktopPoolVolumesRequest) *DeleteDesktopPoolVolumesInvoker {
	requestDef := GenReqDefForDeleteDesktopPoolVolumes()
	return &DeleteDesktopPoolVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteDesktopPoolAction 操作桌面池
//
// 操作桌面池，用于桌面池里面的桌面批量开机、关机、重启和休眠。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExecuteDesktopPoolAction(request *model.ExecuteDesktopPoolActionRequest) (*model.ExecuteDesktopPoolActionResponse, error) {
	requestDef := GenReqDefForExecuteDesktopPoolAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteDesktopPoolActionResponse), nil
	}
}

// ExecuteDesktopPoolActionInvoker 操作桌面池
func (c *WorkspaceClient) ExecuteDesktopPoolActionInvoker(request *model.ExecuteDesktopPoolActionRequest) *ExecuteDesktopPoolActionInvoker {
	requestDef := GenReqDefForExecuteDesktopPoolAction()
	return &ExecuteDesktopPoolActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteDesktopPoolScript 桌面池批量执行脚本
//
// 桌面池批量执行脚本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExecuteDesktopPoolScript(request *model.ExecuteDesktopPoolScriptRequest) (*model.ExecuteDesktopPoolScriptResponse, error) {
	requestDef := GenReqDefForExecuteDesktopPoolScript()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteDesktopPoolScriptResponse), nil
	}
}

// ExecuteDesktopPoolScriptInvoker 桌面池批量执行脚本
func (c *WorkspaceClient) ExecuteDesktopPoolScriptInvoker(request *model.ExecuteDesktopPoolScriptRequest) *ExecuteDesktopPoolScriptInvoker {
	requestDef := GenReqDefForExecuteDesktopPoolScript()
	return &ExecuteDesktopPoolScriptInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandDesktopPool 扩容桌面池
//
// 扩容桌面池。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExpandDesktopPool(request *model.ExpandDesktopPoolRequest) (*model.ExpandDesktopPoolResponse, error) {
	requestDef := GenReqDefForExpandDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandDesktopPoolResponse), nil
	}
}

// ExpandDesktopPoolInvoker 扩容桌面池
func (c *WorkspaceClient) ExpandDesktopPoolInvoker(request *model.ExpandDesktopPoolRequest) *ExpandDesktopPoolInvoker {
	requestDef := GenReqDefForExpandDesktopPool()
	return &ExpandDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandDesktopPoolVolumes 桌面池批量扩容磁盘
//
// 桌面池批量扩容磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExpandDesktopPoolVolumes(request *model.ExpandDesktopPoolVolumesRequest) (*model.ExpandDesktopPoolVolumesResponse, error) {
	requestDef := GenReqDefForExpandDesktopPoolVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandDesktopPoolVolumesResponse), nil
	}
}

// ExpandDesktopPoolVolumesInvoker 桌面池批量扩容磁盘
func (c *WorkspaceClient) ExpandDesktopPoolVolumesInvoker(request *model.ExpandDesktopPoolVolumesRequest) *ExpandDesktopPoolVolumesInvoker {
	requestDef := GenReqDefForExpandDesktopPoolVolumes()
	return &ExpandDesktopPoolVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopPoolAuthorizedObjects 查询桌面池授权的用户、用户组
//
// 该接口用于查询指定桌面池授权的用户、用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopPoolAuthorizedObjects(request *model.ListDesktopPoolAuthorizedObjectsRequest) (*model.ListDesktopPoolAuthorizedObjectsResponse, error) {
	requestDef := GenReqDefForListDesktopPoolAuthorizedObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopPoolAuthorizedObjectsResponse), nil
	}
}

// ListDesktopPoolAuthorizedObjectsInvoker 查询桌面池授权的用户、用户组
func (c *WorkspaceClient) ListDesktopPoolAuthorizedObjectsInvoker(request *model.ListDesktopPoolAuthorizedObjectsRequest) *ListDesktopPoolAuthorizedObjectsInvoker {
	requestDef := GenReqDefForListDesktopPoolAuthorizedObjects()
	return &ListDesktopPoolAuthorizedObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopPools 查询桌面池列表
//
// 该接口用于查询桌面池列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopPools(request *model.ListDesktopPoolsRequest) (*model.ListDesktopPoolsResponse, error) {
	requestDef := GenReqDefForListDesktopPools()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopPoolsResponse), nil
	}
}

// ListDesktopPoolsInvoker 查询桌面池列表
func (c *WorkspaceClient) ListDesktopPoolsInvoker(request *model.ListDesktopPoolsRequest) *ListDesktopPoolsInvoker {
	requestDef := GenReqDefForListDesktopPools()
	return &ListDesktopPoolsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopPoolsByUsers 查询用户所关联的桌面池列表
//
// 该接口用于查询用户所关联的桌面池列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopPoolsByUsers(request *model.ListDesktopPoolsByUsersRequest) (*model.ListDesktopPoolsByUsersResponse, error) {
	requestDef := GenReqDefForListDesktopPoolsByUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopPoolsByUsersResponse), nil
	}
}

// ListDesktopPoolsByUsersInvoker 查询用户所关联的桌面池列表
func (c *WorkspaceClient) ListDesktopPoolsByUsersInvoker(request *model.ListDesktopPoolsByUsersRequest) *ListDesktopPoolsByUsersInvoker {
	requestDef := GenReqDefForListDesktopPoolsByUsers()
	return &ListDesktopPoolsByUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInconsistentStatics 查询桌面池中差异统计
//
// 该接口用于查询桌面池中差异统计
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInconsistentStatics(request *model.ListInconsistentStaticsRequest) (*model.ListInconsistentStaticsResponse, error) {
	requestDef := GenReqDefForListInconsistentStatics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInconsistentStaticsResponse), nil
	}
}

// ListInconsistentStaticsInvoker 查询桌面池中差异统计
func (c *WorkspaceClient) ListInconsistentStaticsInvoker(request *model.ListInconsistentStaticsRequest) *ListInconsistentStaticsInvoker {
	requestDef := GenReqDefForListInconsistentStatics()
	return &ListInconsistentStaticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPoolDesktopsDetail 查询桌面池下的桌面信息
//
// 该接口用于查询桌面池下的桌面信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPoolDesktopsDetail(request *model.ListPoolDesktopsDetailRequest) (*model.ListPoolDesktopsDetailResponse, error) {
	requestDef := GenReqDefForListPoolDesktopsDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPoolDesktopsDetailResponse), nil
	}
}

// ListPoolDesktopsDetailInvoker 查询桌面池下的桌面信息
func (c *WorkspaceClient) ListPoolDesktopsDetailInvoker(request *model.ListPoolDesktopsDetailRequest) *ListPoolDesktopsDetailInvoker {
	requestDef := GenReqDefForListPoolDesktopsDetail()
	return &ListPoolDesktopsDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RebuildDesktopPool 桌面池重建系统盘
//
// 桌面池重建系统盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RebuildDesktopPool(request *model.RebuildDesktopPoolRequest) (*model.RebuildDesktopPoolResponse, error) {
	requestDef := GenReqDefForRebuildDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RebuildDesktopPoolResponse), nil
	}
}

// RebuildDesktopPoolInvoker 桌面池重建系统盘
func (c *WorkspaceClient) RebuildDesktopPoolInvoker(request *model.RebuildDesktopPoolRequest) *RebuildDesktopPoolInvoker {
	requestDef := GenReqDefForRebuildDesktopPool()
	return &RebuildDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResizeDesktopPool 桌面池变更规格
//
// 桌面池变更规格。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ResizeDesktopPool(request *model.ResizeDesktopPoolRequest) (*model.ResizeDesktopPoolResponse, error) {
	requestDef := GenReqDefForResizeDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResizeDesktopPoolResponse), nil
	}
}

// ResizeDesktopPoolInvoker 桌面池变更规格
func (c *WorkspaceClient) ResizeDesktopPoolInvoker(request *model.ResizeDesktopPoolRequest) *ResizeDesktopPoolInvoker {
	requestDef := GenReqDefForResizeDesktopPool()
	return &ResizeDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SendDesktopPoolNotifications 发送消息通知
//
// 用于管理员向桌面发送消息通知。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SendDesktopPoolNotifications(request *model.SendDesktopPoolNotificationsRequest) (*model.SendDesktopPoolNotificationsResponse, error) {
	requestDef := GenReqDefForSendDesktopPoolNotifications()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SendDesktopPoolNotificationsResponse), nil
	}
}

// SendDesktopPoolNotificationsInvoker 发送消息通知
func (c *WorkspaceClient) SendDesktopPoolNotificationsInvoker(request *model.SendDesktopPoolNotificationsRequest) *SendDesktopPoolNotificationsInvoker {
	requestDef := GenReqDefForSendDesktopPoolNotifications()
	return &SendDesktopPoolNotificationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopPoolDetail 查询桌面池详情
//
// 指定桌面池Id查询详细信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopPoolDetail(request *model.ShowDesktopPoolDetailRequest) (*model.ShowDesktopPoolDetailResponse, error) {
	requestDef := GenReqDefForShowDesktopPoolDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopPoolDetailResponse), nil
	}
}

// ShowDesktopPoolDetailInvoker 查询桌面池详情
func (c *WorkspaceClient) ShowDesktopPoolDetailInvoker(request *model.ShowDesktopPoolDetailRequest) *ShowDesktopPoolDetailInvoker {
	requestDef := GenReqDefForShowDesktopPoolDetail()
	return &ShowDesktopPoolDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDesktopPoolsScriptExecTasks 查询桌面池的脚本执行任务列表
//
// 桌面池的脚本执行任务列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDesktopPoolsScriptExecTasks(request *model.ShowDesktopPoolsScriptExecTasksRequest) (*model.ShowDesktopPoolsScriptExecTasksResponse, error) {
	requestDef := GenReqDefForShowDesktopPoolsScriptExecTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDesktopPoolsScriptExecTasksResponse), nil
	}
}

// ShowDesktopPoolsScriptExecTasksInvoker 查询桌面池的脚本执行任务列表
func (c *WorkspaceClient) ShowDesktopPoolsScriptExecTasksInvoker(request *model.ShowDesktopPoolsScriptExecTasksRequest) *ShowDesktopPoolsScriptExecTasksInvoker {
	requestDef := GenReqDefForShowDesktopPoolsScriptExecTasks()
	return &ShowDesktopPoolsScriptExecTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDesktopPool 修改桌面池属性
//
// 修改桌面池属性。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDesktopPool(request *model.UpdateDesktopPoolRequest) (*model.UpdateDesktopPoolResponse, error) {
	requestDef := GenReqDefForUpdateDesktopPool()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDesktopPoolResponse), nil
	}
}

// UpdateDesktopPoolInvoker 修改桌面池属性
func (c *WorkspaceClient) UpdateDesktopPoolInvoker(request *model.UpdateDesktopPoolRequest) *UpdateDesktopPoolInvoker {
	requestDef := GenReqDefForUpdateDesktopPool()
	return &UpdateDesktopPoolInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchAddDesktopsTags 批量添加多个桌面标签
//
// 同时对多个桌面批量添加标签，如果创建的标签已经存在（key相同）则覆，最大支持100个桌面，每个桌面最大20个标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchAddDesktopsTags(request *model.BatchAddDesktopsTagsRequest) (*model.BatchAddDesktopsTagsResponse, error) {
	requestDef := GenReqDefForBatchAddDesktopsTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchAddDesktopsTagsResponse), nil
	}
}

// BatchAddDesktopsTagsInvoker 批量添加多个桌面标签
func (c *WorkspaceClient) BatchAddDesktopsTagsInvoker(request *model.BatchAddDesktopsTagsRequest) *BatchAddDesktopsTagsInvoker {
	requestDef := GenReqDefForBatchAddDesktopsTags()
	return &BatchAddDesktopsTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchChangeTags 批量添加或删除标签
//
// 为指定桌面批量添加或删除标签。创建时，如果创建的标签已经存在（key相同），则覆盖。删除时，如果删除的标签不存在，默认处理成功。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchChangeTags(request *model.BatchChangeTagsRequest) (*model.BatchChangeTagsResponse, error) {
	requestDef := GenReqDefForBatchChangeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchChangeTagsResponse), nil
	}
}

// BatchChangeTagsInvoker 批量添加或删除标签
func (c *WorkspaceClient) BatchChangeTagsInvoker(request *model.BatchChangeTagsRequest) *BatchChangeTagsInvoker {
	requestDef := GenReqDefForBatchChangeTags()
	return &BatchChangeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteDesktopsTags 批量删除多个桌面标签
//
// 同时对多个桌面批量添加标签，删除时，如果删除的标签不存在默认处理成功，最大支持100个桌面，每个桌面最大20个标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteDesktopsTags(request *model.BatchDeleteDesktopsTagsRequest) (*model.BatchDeleteDesktopsTagsResponse, error) {
	requestDef := GenReqDefForBatchDeleteDesktopsTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteDesktopsTagsResponse), nil
	}
}

// BatchDeleteDesktopsTagsInvoker 批量删除多个桌面标签
func (c *WorkspaceClient) BatchDeleteDesktopsTagsInvoker(request *model.BatchDeleteDesktopsTagsRequest) *BatchDeleteDesktopsTagsInvoker {
	requestDef := GenReqDefForBatchDeleteDesktopsTags()
	return &BatchDeleteDesktopsTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateTag 创建桌面标签
//
// 该接口用于为桌面创建标签，一个桌面上最多有10个标签。创建时，如果创建的标签已经存在（key相同），则覆盖。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateTag(request *model.CreateTagRequest) (*model.CreateTagResponse, error) {
	requestDef := GenReqDefForCreateTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateTagResponse), nil
	}
}

// CreateTagInvoker 创建桌面标签
func (c *WorkspaceClient) CreateTagInvoker(request *model.CreateTagRequest) *CreateTagInvoker {
	requestDef := GenReqDefForCreateTag()
	return &CreateTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteTag 删除桌面标签
//
// 该接口用于删除桌面标签。删除时，如果删除的标签不存在，默认处理成功。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteTag(request *model.DeleteTagRequest) (*model.DeleteTagResponse, error) {
	requestDef := GenReqDefForDeleteTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteTagResponse), nil
	}
}

// DeleteTagInvoker 删除桌面标签
func (c *WorkspaceClient) DeleteTagInvoker(request *model.DeleteTagRequest) *DeleteTagInvoker {
	requestDef := GenReqDefForDeleteTag()
	return &DeleteTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// Deprecated: This function is deprecated and will be removed in the future versions.
// ListDesktopByTags 使用标签过滤桌面（已废弃）
//
// 使用标签过滤桌面。该接口已废弃，请使用post /v2/{project_id}/desktops/resource-instances/action
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopByTags(request *model.ListDesktopByTagsRequest) (*model.ListDesktopByTagsResponse, error) {
	requestDef := GenReqDefForListDesktopByTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopByTagsResponse), nil
	}
}

// Deprecated: This function is deprecated and will be removed in the future versions.
// ListDesktopByTagsInvoker 使用标签过滤桌面（已废弃）
func (c *WorkspaceClient) ListDesktopByTagsInvoker(request *model.ListDesktopByTagsRequest) *ListDesktopByTagsInvoker {
	requestDef := GenReqDefForListDesktopByTags()
	return &ListDesktopByTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopsByTags 使用标签过滤桌面
//
// 使用标签过滤桌面。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopsByTags(request *model.ListDesktopsByTagsRequest) (*model.ListDesktopsByTagsResponse, error) {
	requestDef := GenReqDefForListDesktopsByTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsByTagsResponse), nil
	}
}

// ListDesktopsByTagsInvoker 使用标签过滤桌面
func (c *WorkspaceClient) ListDesktopsByTagsInvoker(request *model.ListDesktopsByTagsRequest) *ListDesktopsByTagsInvoker {
	requestDef := GenReqDefForListDesktopsByTags()
	return &ListDesktopsByTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProjectTags 查询项目标签
//
// 查询租户的所有标签集合。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListProjectTags(request *model.ListProjectTagsRequest) (*model.ListProjectTagsResponse, error) {
	requestDef := GenReqDefForListProjectTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProjectTagsResponse), nil
	}
}

// ListProjectTagsInvoker 查询项目标签
func (c *WorkspaceClient) ListProjectTagsInvoker(request *model.ListProjectTagsRequest) *ListProjectTagsInvoker {
	requestDef := GenReqDefForListProjectTags()
	return &ListProjectTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTagByDesktopId 查询桌面标签
//
// 查询指定桌面的标签信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowTagByDesktopId(request *model.ShowTagByDesktopIdRequest) (*model.ShowTagByDesktopIdResponse, error) {
	requestDef := GenReqDefForShowTagByDesktopId()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTagByDesktopIdResponse), nil
	}
}

// ShowTagByDesktopIdInvoker 查询桌面标签
func (c *WorkspaceClient) ShowTagByDesktopIdInvoker(request *model.ShowTagByDesktopIdRequest) *ShowTagByDesktopIdInvoker {
	requestDef := GenReqDefForShowTagByDesktopId()
	return &ShowTagByDesktopIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHibernateType 查询休眠类型
//
// 查询休眠类型
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowHibernateType(request *model.ShowHibernateTypeRequest) (*model.ShowHibernateTypeResponse, error) {
	requestDef := GenReqDefForShowHibernateType()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHibernateTypeResponse), nil
	}
}

// ShowHibernateTypeInvoker 查询休眠类型
func (c *WorkspaceClient) ShowHibernateTypeInvoker(request *model.ShowHibernateTypeRequest) *ShowHibernateTypeInvoker {
	requestDef := GenReqDefForShowHibernateType()
	return &ShowHibernateTypeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteExportTasks 批量删除导出任务记录
//
// 批量删除导出任务记录。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteExportTasks(request *model.DeleteExportTasksRequest) (*model.DeleteExportTasksResponse, error) {
	requestDef := GenReqDefForDeleteExportTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteExportTasksResponse), nil
	}
}

// DeleteExportTasksInvoker 批量删除导出任务记录
func (c *WorkspaceClient) DeleteExportTasksInvoker(request *model.DeleteExportTasksRequest) *DeleteExportTasksInvoker {
	requestDef := GenReqDefForDeleteExportTasks()
	return &DeleteExportTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DownloadExportFile 下载导出的文件
//
// 下载导出的文件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DownloadExportFile(request *model.DownloadExportFileRequest) (*model.DownloadExportFileResponse, error) {
	requestDef := GenReqDefForDownloadExportFile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DownloadExportFileResponse), nil
	}
}

// DownloadExportFileInvoker 下载导出的文件
func (c *WorkspaceClient) DownloadExportFileInvoker(request *model.DownloadExportFileRequest) *DownloadExportFileInvoker {
	requestDef := GenReqDefForDownloadExportFile()
	return &DownloadExportFileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListExportTasks 查询导出任务列表
//
// 查询导出任务列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListExportTasks(request *model.ListExportTasksRequest) (*model.ListExportTasksResponse, error) {
	requestDef := GenReqDefForListExportTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListExportTasksResponse), nil
	}
}

// ListExportTasksInvoker 查询导出任务列表
func (c *WorkspaceClient) ListExportTasksInvoker(request *model.ListExportTasksRequest) *ListExportTasksInvoker {
	requestDef := GenReqDefForListExportTasks()
	return &ListExportTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteUserGroups 批量删除用户组
//
// 该接口用于批量删除用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteUserGroups(request *model.BatchDeleteUserGroupsRequest) (*model.BatchDeleteUserGroupsResponse, error) {
	requestDef := GenReqDefForBatchDeleteUserGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteUserGroupsResponse), nil
	}
}

// BatchDeleteUserGroupsInvoker 批量删除用户组
func (c *WorkspaceClient) BatchDeleteUserGroupsInvoker(request *model.BatchDeleteUserGroupsRequest) *BatchDeleteUserGroupsInvoker {
	requestDef := GenReqDefForBatchDeleteUserGroups()
	return &BatchDeleteUserGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateUserGroup 创建用户组
//
// 该接口用于创建用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateUserGroup(request *model.CreateUserGroupRequest) (*model.CreateUserGroupResponse, error) {
	requestDef := GenReqDefForCreateUserGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateUserGroupResponse), nil
	}
}

// CreateUserGroupInvoker 创建用户组
func (c *WorkspaceClient) CreateUserGroupInvoker(request *model.CreateUserGroupRequest) *CreateUserGroupInvoker {
	requestDef := GenReqDefForCreateUserGroup()
	return &CreateUserGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteUserGroup 删除用户组
//
// 删除用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteUserGroup(request *model.DeleteUserGroupRequest) (*model.DeleteUserGroupResponse, error) {
	requestDef := GenReqDefForDeleteUserGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteUserGroupResponse), nil
	}
}

// DeleteUserGroupInvoker 删除用户组
func (c *WorkspaceClient) DeleteUserGroupInvoker(request *model.DeleteUserGroupRequest) *DeleteUserGroupInvoker {
	requestDef := GenReqDefForDeleteUserGroup()
	return &DeleteUserGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserGroups 导出用户组
//
// 以excel文件形式导出用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserGroups(request *model.ExportUserGroupsRequest) (*model.ExportUserGroupsResponse, error) {
	requestDef := GenReqDefForExportUserGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserGroupsResponse), nil
	}
}

// ExportUserGroupsInvoker 导出用户组
func (c *WorkspaceClient) ExportUserGroupsInvoker(request *model.ExportUserGroupsRequest) *ExportUserGroupsInvoker {
	requestDef := GenReqDefForExportUserGroups()
	return &ExportUserGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUserGroups 查询用户组列表
//
// 查询用户组列表，支持分页。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUserGroups(request *model.ListUserGroupsRequest) (*model.ListUserGroupsResponse, error) {
	requestDef := GenReqDefForListUserGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUserGroupsResponse), nil
	}
}

// ListUserGroupsInvoker 查询用户组列表
func (c *WorkspaceClient) ListUserGroupsInvoker(request *model.ListUserGroupsRequest) *ListUserGroupsInvoker {
	requestDef := GenReqDefForListUserGroups()
	return &ListUserGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUsersOfGroup 查询用户组中的用户
//
// 该接口用于查询用户组中的用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUsersOfGroup(request *model.ListUsersOfGroupRequest) (*model.ListUsersOfGroupResponse, error) {
	requestDef := GenReqDefForListUsersOfGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUsersOfGroupResponse), nil
	}
}

// ListUsersOfGroupInvoker 查询用户组中的用户
func (c *WorkspaceClient) ListUsersOfGroupInvoker(request *model.ListUsersOfGroupRequest) *ListUsersOfGroupInvoker {
	requestDef := GenReqDefForListUsersOfGroup()
	return &ListUsersOfGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RunActionsOnGroup 操作用户组
//
// 操作用户组，如添加用户、删除用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RunActionsOnGroup(request *model.RunActionsOnGroupRequest) (*model.RunActionsOnGroupResponse, error) {
	requestDef := GenReqDefForRunActionsOnGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RunActionsOnGroupResponse), nil
	}
}

// RunActionsOnGroupInvoker 操作用户组
func (c *WorkspaceClient) RunActionsOnGroupInvoker(request *model.RunActionsOnGroupRequest) *RunActionsOnGroupInvoker {
	requestDef := GenReqDefForRunActionsOnGroup()
	return &RunActionsOnGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateUserGroup 修改用户组信息
//
// 该接口用于修改用户组信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateUserGroup(request *model.UpdateUserGroupRequest) (*model.UpdateUserGroupResponse, error) {
	requestDef := GenReqDefForUpdateUserGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateUserGroupResponse), nil
	}
}

// UpdateUserGroupInvoker 修改用户组信息
func (c *WorkspaceClient) UpdateUserGroupInvoker(request *model.UpdateUserGroupRequest) *UpdateUserGroupInvoker {
	requestDef := GenReqDefForUpdateUserGroup()
	return &UpdateUserGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserGroupUsersNew 导出用户组的用户
//
// 以excel文件形式导出用户组用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserGroupUsersNew(request *model.ExportUserGroupUsersNewRequest) (*model.ExportUserGroupUsersNewResponse, error) {
	requestDef := GenReqDefForExportUserGroupUsersNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserGroupUsersNewResponse), nil
	}
}

// ExportUserGroupUsersNewInvoker 导出用户组的用户
func (c *WorkspaceClient) ExportUserGroupUsersNewInvoker(request *model.ExportUserGroupUsersNewRequest) *ExportUserGroupUsersNewInvoker {
	requestDef := GenReqDefForExportUserGroupUsersNew()
	return &ExportUserGroupUsersNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportHostsDetail 导出云办公主机列表
//
// 导出云办公主机列表的详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportHostsDetail(request *model.ExportHostsDetailRequest) (*model.ExportHostsDetailResponse, error) {
	requestDef := GenReqDefForExportHostsDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportHostsDetailResponse), nil
	}
}

// ExportHostsDetailInvoker 导出云办公主机列表
func (c *WorkspaceClient) ExportHostsDetailInvoker(request *model.ExportHostsDetailRequest) *ExportHostsDetailInvoker {
	requestDef := GenReqDefForExportHostsDetail()
	return &ExportHostsDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHostsDetail 查询云办公主机列表
//
// 展示云办公主机列表的详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListHostsDetail(request *model.ListHostsDetailRequest) (*model.ListHostsDetailResponse, error) {
	requestDef := GenReqDefForListHostsDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHostsDetailResponse), nil
	}
}

// ListHostsDetailInvoker 查询云办公主机列表
func (c *WorkspaceClient) ListHostsDetailInvoker(request *model.ListHostsDetailRequest) *ListHostsDetailInvoker {
	requestDef := GenReqDefForListHostsDetail()
	return &ListHostsDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListServersByHostId 查询云办公主机包含桌面信息
//
// 查询云办公主机包含桌面信息，提供给console使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListServersByHostId(request *model.ListServersByHostIdRequest) (*model.ListServersByHostIdResponse, error) {
	requestDef := GenReqDefForListServersByHostId()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListServersByHostIdResponse), nil
	}
}

// ListServersByHostIdInvoker 查询云办公主机包含桌面信息
func (c *WorkspaceClient) ListServersByHostIdInvoker(request *model.ListServersByHostIdRequest) *ListServersByHostIdInvoker {
	requestDef := GenReqDefForListServersByHostId()
	return &ListServersByHostIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateHosts 更新云办公主机信息
//
// 通过云办公主机的id更新云办公主机的信息，提供给console、赞齐使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateHosts(request *model.UpdateHostsRequest) (*model.UpdateHostsResponse, error) {
	requestDef := GenReqDefForUpdateHosts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateHostsResponse), nil
	}
}

// UpdateHostsInvoker 更新云办公主机信息
func (c *WorkspaceClient) UpdateHostsInvoker(request *model.UpdateHostsRequest) *UpdateHostsInvoker {
	requestDef := GenReqDefForUpdateHosts()
	return &UpdateHostsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteImChannel 删除 IM 通道配置
//
// 删除指定 Agent 实例上某个平台的 IM 通道配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteImChannel(request *model.DeleteImChannelRequest) (*model.DeleteImChannelResponse, error) {
	requestDef := GenReqDefForDeleteImChannel()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteImChannelResponse), nil
	}
}

// DeleteImChannelInvoker 删除 IM 通道配置
func (c *WorkspaceClient) DeleteImChannelInvoker(request *model.DeleteImChannelRequest) *DeleteImChannelInvoker {
	requestDef := GenReqDefForDeleteImChannel()
	return &DeleteImChannelInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListImChannels 查询 IM 通道配置列表
//
// 根据 Agent 实例主键 ID 查询其配置的 IM 通道列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListImChannels(request *model.ListImChannelsRequest) (*model.ListImChannelsResponse, error) {
	requestDef := GenReqDefForListImChannels()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListImChannelsResponse), nil
	}
}

// ListImChannelsInvoker 查询 IM 通道配置列表
func (c *WorkspaceClient) ListImChannelsInvoker(request *model.ListImChannelsRequest) *ListImChannelsInvoker {
	requestDef := GenReqDefForListImChannels()
	return &ListImChannelsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SaveImChannels 下发 IM 通道配置
//
// 配置 IM 通道（钉钉/企业微信/飞书/wework）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SaveImChannels(request *model.SaveImChannelsRequest) (*model.SaveImChannelsResponse, error) {
	requestDef := GenReqDefForSaveImChannels()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SaveImChannelsResponse), nil
	}
}

// SaveImChannelsInvoker 下发 IM 通道配置
func (c *WorkspaceClient) SaveImChannelsInvoker(request *model.SaveImChannelsRequest) *SaveImChannelsInvoker {
	requestDef := GenReqDefForSaveImChannels()
	return &SaveImChannelsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListImages 查询产品镜像列表
//
// 该接口用于查询云桌面支持的产品镜像列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListImages(request *model.ListImagesRequest) (*model.ListImagesResponse, error) {
	requestDef := GenReqDefForListImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListImagesResponse), nil
	}
}

// ListImagesInvoker 查询产品镜像列表
func (c *WorkspaceClient) ListImagesInvoker(request *model.ListImagesRequest) *ListImagesInvoker {
	requestDef := GenReqDefForListImages()
	return &ListImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CountImagesByAgentVersionAndOsType 根据Agent版本和操作系统类型统计镜像数量
//
// 根据(agent_version, os_type)列表批量统计镜像数量。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CountImagesByAgentVersionAndOsType(request *model.CountImagesByAgentVersionAndOsTypeRequest) (*model.CountImagesByAgentVersionAndOsTypeResponse, error) {
	requestDef := GenReqDefForCountImagesByAgentVersionAndOsType()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CountImagesByAgentVersionAndOsTypeResponse), nil
	}
}

// CountImagesByAgentVersionAndOsTypeInvoker 根据Agent版本和操作系统类型统计镜像数量
func (c *WorkspaceClient) CountImagesByAgentVersionAndOsTypeInvoker(request *model.CountImagesByAgentVersionAndOsTypeRequest) *CountImagesByAgentVersionAndOsTypeInvoker {
	requestDef := GenReqDefForCountImagesByAgentVersionAndOsType()
	return &CountImagesByAgentVersionAndOsTypeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportImages 导出镜像列表
//
// 根据筛选条件导出镜像列表Excel，返回导出任务ID。支持按agent_version筛选。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportImages(request *model.ExportImagesRequest) (*model.ExportImagesResponse, error) {
	requestDef := GenReqDefForExportImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportImagesResponse), nil
	}
}

// ExportImagesInvoker 导出镜像列表
func (c *WorkspaceClient) ExportImagesInvoker(request *model.ExportImagesRequest) *ExportImagesInvoker {
	requestDef := GenReqDefForExportImages()
	return &ExportImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMarketImages 获取云市场镜像列表
//
// 获取云市场镜像列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListMarketImages(request *model.ListMarketImagesRequest) (*model.ListMarketImagesResponse, error) {
	requestDef := GenReqDefForListMarketImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMarketImagesResponse), nil
	}
}

// ListMarketImagesInvoker 获取云市场镜像列表
func (c *WorkspaceClient) ListMarketImagesInvoker(request *model.ListMarketImagesRequest) *ListMarketImagesInvoker {
	requestDef := GenReqDefForListMarketImages()
	return &ListMarketImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateAddResources 包周期桌面增配变更批量询价
//
// 包周期桌面增配变更批量询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateAddResources(request *model.EstimateAddResourcesRequest) (*model.EstimateAddResourcesResponse, error) {
	requestDef := GenReqDefForEstimateAddResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateAddResourcesResponse), nil
	}
}

// EstimateAddResourcesInvoker 包周期桌面增配变更批量询价
func (c *WorkspaceClient) EstimateAddResourcesInvoker(request *model.EstimateAddResourcesRequest) *EstimateAddResourcesInvoker {
	requestDef := GenReqDefForEstimateAddResources()
	return &EstimateAddResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateChangeImages 批量包周期桌面切换镜像询价
//
// 批量包周期桌面切换镜像(由不收费镜像变更至收费镜像)询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateChangeImages(request *model.EstimateChangeImagesRequest) (*model.EstimateChangeImagesResponse, error) {
	requestDef := GenReqDefForEstimateChangeImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateChangeImagesResponse), nil
	}
}

// EstimateChangeImagesInvoker 批量包周期桌面切换镜像询价
func (c *WorkspaceClient) EstimateChangeImagesInvoker(request *model.EstimateChangeImagesRequest) *EstimateChangeImagesInvoker {
	requestDef := GenReqDefForEstimateChangeImages()
	return &EstimateChangeImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateDesktopPoolAddVolume 包周期桌面池添加单个磁盘批量询价
//
// 包周期桌面池添加单个磁盘批量询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateDesktopPoolAddVolume(request *model.EstimateDesktopPoolAddVolumeRequest) (*model.EstimateDesktopPoolAddVolumeResponse, error) {
	requestDef := GenReqDefForEstimateDesktopPoolAddVolume()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateDesktopPoolAddVolumeResponse), nil
	}
}

// EstimateDesktopPoolAddVolumeInvoker 包周期桌面池添加单个磁盘批量询价
func (c *WorkspaceClient) EstimateDesktopPoolAddVolumeInvoker(request *model.EstimateDesktopPoolAddVolumeRequest) *EstimateDesktopPoolAddVolumeInvoker {
	requestDef := GenReqDefForEstimateDesktopPoolAddVolume()
	return &EstimateDesktopPoolAddVolumeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateDesktopPoolChangeImage 包周期桌面池切换镜像批量询价
//
// 包周期桌面池切换镜像(由不收费镜像变更至收费镜像)批量询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateDesktopPoolChangeImage(request *model.EstimateDesktopPoolChangeImageRequest) (*model.EstimateDesktopPoolChangeImageResponse, error) {
	requestDef := GenReqDefForEstimateDesktopPoolChangeImage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateDesktopPoolChangeImageResponse), nil
	}
}

// EstimateDesktopPoolChangeImageInvoker 包周期桌面池切换镜像批量询价
func (c *WorkspaceClient) EstimateDesktopPoolChangeImageInvoker(request *model.EstimateDesktopPoolChangeImageRequest) *EstimateDesktopPoolChangeImageInvoker {
	requestDef := GenReqDefForEstimateDesktopPoolChangeImage()
	return &EstimateDesktopPoolChangeImageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateDesktopPoolExtendVolume 包周期桌面池扩容磁盘批量询价
//
// 包周期桌面池扩容磁盘批量询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateDesktopPoolExtendVolume(request *model.EstimateDesktopPoolExtendVolumeRequest) (*model.EstimateDesktopPoolExtendVolumeResponse, error) {
	requestDef := GenReqDefForEstimateDesktopPoolExtendVolume()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateDesktopPoolExtendVolumeResponse), nil
	}
}

// EstimateDesktopPoolExtendVolumeInvoker 包周期桌面池扩容磁盘批量询价
func (c *WorkspaceClient) EstimateDesktopPoolExtendVolumeInvoker(request *model.EstimateDesktopPoolExtendVolumeRequest) *EstimateDesktopPoolExtendVolumeInvoker {
	requestDef := GenReqDefForEstimateDesktopPoolExtendVolume()
	return &EstimateDesktopPoolExtendVolumeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EstimateDesktopPoolResize 包周期桌面池变更规格批量询价
//
// 包周期桌面池变更规格批量询价。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) EstimateDesktopPoolResize(request *model.EstimateDesktopPoolResizeRequest) (*model.EstimateDesktopPoolResizeResponse, error) {
	requestDef := GenReqDefForEstimateDesktopPoolResize()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EstimateDesktopPoolResizeResponse), nil
	}
}

// EstimateDesktopPoolResizeInvoker 包周期桌面池变更规格批量询价
func (c *WorkspaceClient) EstimateDesktopPoolResizeInvoker(request *model.EstimateDesktopPoolResizeRequest) *EstimateDesktopPoolResizeInvoker {
	requestDef := GenReqDefForEstimateDesktopPoolResize()
	return &EstimateDesktopPoolResizeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RunActionsOnWorkspaceJob 重试任务
//
// 该接口用来对失败的任务进行重试，当前仅支持开户和销户的任务重试。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RunActionsOnWorkspaceJob(request *model.RunActionsOnWorkspaceJobRequest) (*model.RunActionsOnWorkspaceJobResponse, error) {
	requestDef := GenReqDefForRunActionsOnWorkspaceJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RunActionsOnWorkspaceJobResponse), nil
	}
}

// RunActionsOnWorkspaceJobInvoker 重试任务
func (c *WorkspaceClient) RunActionsOnWorkspaceJobInvoker(request *model.RunActionsOnWorkspaceJobRequest) *RunActionsOnWorkspaceJobInvoker {
	requestDef := GenReqDefForRunActionsOnWorkspaceJob()
	return &RunActionsOnWorkspaceJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteSubJobs 删除子任务
//
// 该接口用于删除子任务，changeAccessVpc，cancelWorkspace，applyWorkspace类型任务不支持删除。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteSubJobs(request *model.BatchDeleteSubJobsRequest) (*model.BatchDeleteSubJobsResponse, error) {
	requestDef := GenReqDefForBatchDeleteSubJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteSubJobsResponse), nil
	}
}

// BatchDeleteSubJobsInvoker 删除子任务
func (c *WorkspaceClient) BatchDeleteSubJobsInvoker(request *model.BatchDeleteSubJobsRequest) *BatchDeleteSubJobsInvoker {
	requestDef := GenReqDefForBatchDeleteSubJobs()
	return &BatchDeleteSubJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListItaSubJobs 子任务查询
//
// 该接口用于查询异步任务执行情况，比如查询创建桌面的执行状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListItaSubJobs(request *model.ListItaSubJobsRequest) (*model.ListItaSubJobsResponse, error) {
	requestDef := GenReqDefForListItaSubJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListItaSubJobsResponse), nil
	}
}

// ListItaSubJobsInvoker 子任务查询
func (c *WorkspaceClient) ListItaSubJobsInvoker(request *model.ListItaSubJobsRequest) *ListItaSubJobsInvoker {
	requestDef := GenReqDefForListItaSubJobs()
	return &ListItaSubJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowJob 查询任务详情
//
// 该接口用于查询异步任务的执行情况，比如查询创建桌面任务的执行状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowJob(request *model.ShowJobRequest) (*model.ShowJobResponse, error) {
	requestDef := GenReqDefForShowJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowJobResponse), nil
	}
}

// ShowJobInvoker 查询任务详情
func (c *WorkspaceClient) ShowJobInvoker(request *model.ShowJobRequest) *ShowJobInvoker {
	requestDef := GenReqDefForShowJob()
	return &ShowJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplyModelConfig 批量关联模型分组与资源（桌面/桌面标签）
//
// 批量关联模型分组与资源。支持根据模型分组关联桌面/桌面标签，也支持根据桌面/桌面标签关联模型分组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ApplyModelConfig(request *model.ApplyModelConfigRequest) (*model.ApplyModelConfigResponse, error) {
	requestDef := GenReqDefForApplyModelConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplyModelConfigResponse), nil
	}
}

// ApplyModelConfigInvoker 批量关联模型分组与资源（桌面/桌面标签）
func (c *WorkspaceClient) ApplyModelConfigInvoker(request *model.ApplyModelConfigRequest) *ApplyModelConfigInvoker {
	requestDef := GenReqDefForApplyModelConfig()
	return &ApplyModelConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RemoveModelConfig 批量移除模型分组与资源的关联
//
// 批量移除模型分组与资源（桌面/桌面标签）的关联。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RemoveModelConfig(request *model.RemoveModelConfigRequest) (*model.RemoveModelConfigResponse, error) {
	requestDef := GenReqDefForRemoveModelConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RemoveModelConfigResponse), nil
	}
}

// RemoveModelConfigInvoker 批量移除模型分组与资源的关联
func (c *WorkspaceClient) RemoveModelConfigInvoker(request *model.RemoveModelConfigRequest) *RemoveModelConfigInvoker {
	requestDef := GenReqDefForRemoveModelConfig()
	return &RemoveModelConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchBindProviders 批量绑定供应商到模型组
//
// 批量添加供应商关联到指定模型分组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchBindProviders(request *model.BatchBindProvidersRequest) (*model.BatchBindProvidersResponse, error) {
	requestDef := GenReqDefForBatchBindProviders()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchBindProvidersResponse), nil
	}
}

// BatchBindProvidersInvoker 批量绑定供应商到模型组
func (c *WorkspaceClient) BatchBindProvidersInvoker(request *model.BatchBindProvidersRequest) *BatchBindProvidersInvoker {
	requestDef := GenReqDefForBatchBindProviders()
	return &BatchBindProvidersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteProviders 批量解绑供应商从模型组
//
// 批量移除供应商关联，当全部成功时返回200，部分成功时返回207。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteProviders(request *model.BatchDeleteProvidersRequest) (*model.BatchDeleteProvidersResponse, error) {
	requestDef := GenReqDefForBatchDeleteProviders()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteProvidersResponse), nil
	}
}

// BatchDeleteProvidersInvoker 批量解绑供应商从模型组
func (c *WorkspaceClient) BatchDeleteProvidersInvoker(request *model.BatchDeleteProvidersRequest) *BatchDeleteProvidersInvoker {
	requestDef := GenReqDefForBatchDeleteProviders()
	return &BatchDeleteProvidersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateModelGroup 新增模型组
//
// 新增模型组，支持同时关联供应商。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateModelGroup(request *model.CreateModelGroupRequest) (*model.CreateModelGroupResponse, error) {
	requestDef := GenReqDefForCreateModelGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateModelGroupResponse), nil
	}
}

// CreateModelGroupInvoker 新增模型组
func (c *WorkspaceClient) CreateModelGroupInvoker(request *model.CreateModelGroupRequest) *CreateModelGroupInvoker {
	requestDef := GenReqDefForCreateModelGroup()
	return &CreateModelGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteModelGroup 删除模型组
//
// 删除模型组。如果模型组已被Agent实例或桌面标签授权绑定，禁止删除，返回422错误。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteModelGroup(request *model.DeleteModelGroupRequest) (*model.DeleteModelGroupResponse, error) {
	requestDef := GenReqDefForDeleteModelGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteModelGroupResponse), nil
	}
}

// DeleteModelGroupInvoker 删除模型组
func (c *WorkspaceClient) DeleteModelGroupInvoker(request *model.DeleteModelGroupRequest) *DeleteModelGroupInvoker {
	requestDef := GenReqDefForDeleteModelGroup()
	return &DeleteModelGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListModelGroupProviders 查询模型组关联的供应商列表
//
// 分页查询模型组关联的供应商。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListModelGroupProviders(request *model.ListModelGroupProvidersRequest) (*model.ListModelGroupProvidersResponse, error) {
	requestDef := GenReqDefForListModelGroupProviders()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListModelGroupProvidersResponse), nil
	}
}

// ListModelGroupProvidersInvoker 查询模型组关联的供应商列表
func (c *WorkspaceClient) ListModelGroupProvidersInvoker(request *model.ListModelGroupProvidersRequest) *ListModelGroupProvidersInvoker {
	requestDef := GenReqDefForListModelGroupProviders()
	return &ListModelGroupProvidersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListModelGroupResources 查询模型分组关联的应用对象列表
//
// 分页查询模型分组关联的应用对象（Agent实例或桌面标签）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListModelGroupResources(request *model.ListModelGroupResourcesRequest) (*model.ListModelGroupResourcesResponse, error) {
	requestDef := GenReqDefForListModelGroupResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListModelGroupResourcesResponse), nil
	}
}

// ListModelGroupResourcesInvoker 查询模型分组关联的应用对象列表
func (c *WorkspaceClient) ListModelGroupResourcesInvoker(request *model.ListModelGroupResourcesRequest) *ListModelGroupResourcesInvoker {
	requestDef := GenReqDefForListModelGroupResources()
	return &ListModelGroupResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListModelGroups 查询模型组列表
//
// 查询模型组列表，支持模糊搜索。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListModelGroups(request *model.ListModelGroupsRequest) (*model.ListModelGroupsResponse, error) {
	requestDef := GenReqDefForListModelGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListModelGroupsResponse), nil
	}
}

// ListModelGroupsInvoker 查询模型组列表
func (c *WorkspaceClient) ListModelGroupsInvoker(request *model.ListModelGroupsRequest) *ListModelGroupsInvoker {
	requestDef := GenReqDefForListModelGroups()
	return &ListModelGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowModelGroup 查询模型组详情
//
// 查询模型组详情，包含关联的供应商简化信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowModelGroup(request *model.ShowModelGroupRequest) (*model.ShowModelGroupResponse, error) {
	requestDef := GenReqDefForShowModelGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowModelGroupResponse), nil
	}
}

// ShowModelGroupInvoker 查询模型组详情
func (c *WorkspaceClient) ShowModelGroupInvoker(request *model.ShowModelGroupRequest) *ShowModelGroupInvoker {
	requestDef := GenReqDefForShowModelGroup()
	return &ShowModelGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateModelGroup 更新模型组
//
// 更新模型组信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateModelGroup(request *model.UpdateModelGroupRequest) (*model.UpdateModelGroupResponse, error) {
	requestDef := GenReqDefForUpdateModelGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateModelGroupResponse), nil
	}
}

// UpdateModelGroupInvoker 更新模型组
func (c *WorkspaceClient) UpdateModelGroupInvoker(request *model.UpdateModelGroupRequest) *UpdateModelGroupInvoker {
	requestDef := GenReqDefForUpdateModelGroup()
	return &UpdateModelGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchCreateModel 批量新增模型
//
// 批量创建模型（供应商已存在后追加新增模型）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchCreateModel(request *model.BatchCreateModelRequest) (*model.BatchCreateModelResponse, error) {
	requestDef := GenReqDefForBatchCreateModel()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchCreateModelResponse), nil
	}
}

// BatchCreateModelInvoker 批量新增模型
func (c *WorkspaceClient) BatchCreateModelInvoker(request *model.BatchCreateModelRequest) *BatchCreateModelInvoker {
	requestDef := GenReqDefForBatchCreateModel()
	return &BatchCreateModelInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteModel 批量删除模型
//
// 批量删除模型（支持部分失败）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteModel(request *model.BatchDeleteModelRequest) (*model.BatchDeleteModelResponse, error) {
	requestDef := GenReqDefForBatchDeleteModel()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteModelResponse), nil
	}
}

// BatchDeleteModelInvoker 批量删除模型
func (c *WorkspaceClient) BatchDeleteModelInvoker(request *model.BatchDeleteModelRequest) *BatchDeleteModelInvoker {
	requestDef := GenReqDefForBatchDeleteModel()
	return &BatchDeleteModelInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListModels 查询模型列表
//
// 获取指定供应商下的模型列表，支持分页。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListModels(request *model.ListModelsRequest) (*model.ListModelsResponse, error) {
	requestDef := GenReqDefForListModels()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListModelsResponse), nil
	}
}

// ListModelsInvoker 查询模型列表
func (c *WorkspaceClient) ListModelsInvoker(request *model.ListModelsRequest) *ListModelsInvoker {
	requestDef := GenReqDefForListModels()
	return &ListModelsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowModel 查询模型详情
//
// 获取模型详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowModel(request *model.ShowModelRequest) (*model.ShowModelResponse, error) {
	requestDef := GenReqDefForShowModel()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowModelResponse), nil
	}
}

// ShowModelInvoker 查询模型详情
func (c *WorkspaceClient) ShowModelInvoker(request *model.ShowModelRequest) *ShowModelInvoker {
	requestDef := GenReqDefForShowModel()
	return &ShowModelInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateModel 更新模型
//
// 更新模型信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateModel(request *model.UpdateModelRequest) (*model.UpdateModelResponse, error) {
	requestDef := GenReqDefForUpdateModel()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateModelResponse), nil
	}
}

// UpdateModelInvoker 更新模型
func (c *WorkspaceClient) UpdateModelInvoker(request *model.UpdateModelRequest) *UpdateModelInvoker {
	requestDef := GenReqDefForUpdateModel()
	return &UpdateModelInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNatMappingConfigs 查询租户的NAT映射配置项
//
// 查询租户的NAT映射配置项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListNatMappingConfigs(request *model.ListNatMappingConfigsRequest) (*model.ListNatMappingConfigsResponse, error) {
	requestDef := GenReqDefForListNatMappingConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNatMappingConfigsResponse), nil
	}
}

// ListNatMappingConfigsInvoker 查询租户的NAT映射配置项
func (c *WorkspaceClient) ListNatMappingConfigsInvoker(request *model.ListNatMappingConfigsRequest) *ListNatMappingConfigsInvoker {
	requestDef := GenReqDefForListNatMappingConfigs()
	return &ListNatMappingConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateNatMappingConfigs 修改租户的NAT映射配置项
//
// 修改租户的NAT映射配置项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateNatMappingConfigs(request *model.UpdateNatMappingConfigsRequest) (*model.UpdateNatMappingConfigsResponse, error) {
	requestDef := GenReqDefForUpdateNatMappingConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateNatMappingConfigsResponse), nil
	}
}

// UpdateNatMappingConfigsInvoker 修改租户的NAT映射配置项
func (c *WorkspaceClient) UpdateNatMappingConfigsInvoker(request *model.UpdateNatMappingConfigsRequest) *UpdateNatMappingConfigsInvoker {
	requestDef := GenReqDefForUpdateNatMappingConfigs()
	return &UpdateNatMappingConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplyDesktopsInternet 开通桌面上网功能
//
// 开通桌面上网功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ApplyDesktopsInternet(request *model.ApplyDesktopsInternetRequest) (*model.ApplyDesktopsInternetResponse, error) {
	requestDef := GenReqDefForApplyDesktopsInternet()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplyDesktopsInternetResponse), nil
	}
}

// ApplyDesktopsInternetInvoker 开通桌面上网功能
func (c *WorkspaceClient) ApplyDesktopsInternetInvoker(request *model.ApplyDesktopsInternetRequest) *ApplyDesktopsInternetInvoker {
	requestDef := GenReqDefForApplyDesktopsInternet()
	return &ApplyDesktopsInternetInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplyInternet 开通上网功能
//
// 开通上网功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ApplyInternet(request *model.ApplyInternetRequest) (*model.ApplyInternetResponse, error) {
	requestDef := GenReqDefForApplyInternet()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplyInternetResponse), nil
	}
}

// ApplyInternetInvoker 开通上网功能
func (c *WorkspaceClient) ApplyInternetInvoker(request *model.ApplyInternetRequest) *ApplyInternetInvoker {
	requestDef := GenReqDefForApplyInternet()
	return &ApplyInternetInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplySubnetBandwidth 创建云办公带宽
//
// 创建按需云办公带宽。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ApplySubnetBandwidth(request *model.ApplySubnetBandwidthRequest) (*model.ApplySubnetBandwidthResponse, error) {
	requestDef := GenReqDefForApplySubnetBandwidth()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplySubnetBandwidthResponse), nil
	}
}

// ApplySubnetBandwidthInvoker 创建云办公带宽
func (c *WorkspaceClient) ApplySubnetBandwidthInvoker(request *model.ApplySubnetBandwidthRequest) *ApplySubnetBandwidthInvoker {
	requestDef := GenReqDefForApplySubnetBandwidth()
	return &ApplySubnetBandwidthInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AssociateDesktopsEip 桌面绑定EIP
//
// 桌面绑定EIP。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AssociateDesktopsEip(request *model.AssociateDesktopsEipRequest) (*model.AssociateDesktopsEipResponse, error) {
	requestDef := GenReqDefForAssociateDesktopsEip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AssociateDesktopsEipResponse), nil
	}
}

// AssociateDesktopsEipInvoker 桌面绑定EIP
func (c *WorkspaceClient) AssociateDesktopsEipInvoker(request *model.AssociateDesktopsEipRequest) *AssociateDesktopsEipInvoker {
	requestDef := GenReqDefForAssociateDesktopsEip()
	return &AssociateDesktopsEipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDisassociateDesktopsEip 批量桌面解绑EIP
//
// 批量桌面解绑EIP。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDisassociateDesktopsEip(request *model.BatchDisassociateDesktopsEipRequest) (*model.BatchDisassociateDesktopsEipResponse, error) {
	requestDef := GenReqDefForBatchDisassociateDesktopsEip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDisassociateDesktopsEipResponse), nil
	}
}

// BatchDisassociateDesktopsEipInvoker 批量桌面解绑EIP
func (c *WorkspaceClient) BatchDisassociateDesktopsEipInvoker(request *model.BatchDisassociateDesktopsEipRequest) *BatchDisassociateDesktopsEipInvoker {
	requestDef := GenReqDefForBatchDisassociateDesktopsEip()
	return &BatchDisassociateDesktopsEipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckCidr 校验租户冲突网段
//
// 该接口用于校验租户网段是否冲突,返回冲突网段列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckCidr(request *model.CheckCidrRequest) (*model.CheckCidrResponse, error) {
	requestDef := GenReqDefForCheckCidr()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckCidrResponse), nil
	}
}

// CheckCidrInvoker 校验租户冲突网段
func (c *WorkspaceClient) CheckCidrInvoker(request *model.CheckCidrRequest) *CheckCidrInvoker {
	requestDef := GenReqDefForCheckCidr()
	return &CheckCidrInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSubnetBandwidth 删除云办公带宽
//
// 删除云办公带宽。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteSubnetBandwidth(request *model.DeleteSubnetBandwidthRequest) (*model.DeleteSubnetBandwidthResponse, error) {
	requestDef := GenReqDefForDeleteSubnetBandwidth()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSubnetBandwidthResponse), nil
	}
}

// DeleteSubnetBandwidthInvoker 删除云办公带宽
func (c *WorkspaceClient) DeleteSubnetBandwidthInvoker(request *model.DeleteSubnetBandwidthRequest) *DeleteSubnetBandwidthInvoker {
	requestDef := GenReqDefForDeleteSubnetBandwidth()
	return &DeleteSubnetBandwidthInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopsEips 查询已绑定桌面和未绑定的EIP
//
// 查询已绑定桌面和未绑定的EIP。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopsEips(request *model.ListDesktopsEipsRequest) (*model.ListDesktopsEipsResponse, error) {
	requestDef := GenReqDefForListDesktopsEips()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsEipsResponse), nil
	}
}

// ListDesktopsEipsInvoker 查询已绑定桌面和未绑定的EIP
func (c *WorkspaceClient) ListDesktopsEipsInvoker(request *model.ListDesktopsEipsRequest) *ListDesktopsEipsInvoker {
	requestDef := GenReqDefForListDesktopsEips()
	return &ListDesktopsEipsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInternet 查询上网功能
//
// 查询上网功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInternet(request *model.ListInternetRequest) (*model.ListInternetResponse, error) {
	requestDef := GenReqDefForListInternet()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInternetResponse), nil
	}
}

// ListInternetInvoker 查询上网功能
func (c *WorkspaceClient) ListInternetInvoker(request *model.ListInternetRequest) *ListInternetInvoker {
	requestDef := GenReqDefForListInternet()
	return &ListInternetInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNatGateways 查询NAT网关列表
//
// 查询NAT网关列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListNatGateways(request *model.ListNatGatewaysRequest) (*model.ListNatGatewaysResponse, error) {
	requestDef := GenReqDefForListNatGateways()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNatGatewaysResponse), nil
	}
}

// ListNatGatewaysInvoker 查询NAT网关列表
func (c *WorkspaceClient) ListNatGatewaysInvoker(request *model.ListNatGatewaysRequest) *ListNatGatewaysInvoker {
	requestDef := GenReqDefForListNatGateways()
	return &ListNatGatewaysInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPorts 查询端口列表
//
// 查询端口列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPorts(request *model.ListPortsRequest) (*model.ListPortsResponse, error) {
	requestDef := GenReqDefForListPorts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPortsResponse), nil
	}
}

// ListPortsInvoker 查询端口列表
func (c *WorkspaceClient) ListPortsInvoker(request *model.ListPortsRequest) *ListPortsInvoker {
	requestDef := GenReqDefForListPorts()
	return &ListPortsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSecurityGroups 查询安全组列表
//
// 该接口查询安全组列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSecurityGroups(request *model.ListSecurityGroupsRequest) (*model.ListSecurityGroupsResponse, error) {
	requestDef := GenReqDefForListSecurityGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSecurityGroupsResponse), nil
	}
}

// ListSecurityGroupsInvoker 查询安全组列表
func (c *WorkspaceClient) ListSecurityGroupsInvoker(request *model.ListSecurityGroupsRequest) *ListSecurityGroupsInvoker {
	requestDef := GenReqDefForListSecurityGroups()
	return &ListSecurityGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSubnetBandwidths 查询云办公带宽列表
//
// 查询云办公带宽列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSubnetBandwidths(request *model.ListSubnetBandwidthsRequest) (*model.ListSubnetBandwidthsResponse, error) {
	requestDef := GenReqDefForListSubnetBandwidths()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSubnetBandwidthsResponse), nil
	}
}

// ListSubnetBandwidthsInvoker 查询云办公带宽列表
func (c *WorkspaceClient) ListSubnetBandwidthsInvoker(request *model.ListSubnetBandwidthsRequest) *ListSubnetBandwidthsInvoker {
	requestDef := GenReqDefForListSubnetBandwidths()
	return &ListSubnetBandwidthsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSubnets 查询子网列表
//
// 查询子网列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSubnets(request *model.ListSubnetsRequest) (*model.ListSubnetsResponse, error) {
	requestDef := GenReqDefForListSubnets()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSubnetsResponse), nil
	}
}

// ListSubnetsInvoker 查询子网列表
func (c *WorkspaceClient) ListSubnetsInvoker(request *model.ListSubnetsRequest) *ListSubnetsInvoker {
	requestDef := GenReqDefForListSubnets()
	return &ListSubnetsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListVpcInfo 查询vpc
//
// 查询vpc。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListVpcInfo(request *model.ListVpcInfoRequest) (*model.ListVpcInfoResponse, error) {
	requestDef := GenReqDefForListVpcInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListVpcInfoResponse), nil
	}
}

// ListVpcInfoInvoker 查询vpc
func (c *WorkspaceClient) ListVpcInfoInvoker(request *model.ListVpcInfoRequest) *ListVpcInfoInvoker {
	requestDef := GenReqDefForListVpcInfo()
	return &ListVpcInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSubnetBandwidthControlList 查询云办公带宽的控制配置
//
// 查询云办公带宽的控制配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowSubnetBandwidthControlList(request *model.ShowSubnetBandwidthControlListRequest) (*model.ShowSubnetBandwidthControlListResponse, error) {
	requestDef := GenReqDefForShowSubnetBandwidthControlList()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSubnetBandwidthControlListResponse), nil
	}
}

// ShowSubnetBandwidthControlListInvoker 查询云办公带宽的控制配置
func (c *WorkspaceClient) ShowSubnetBandwidthControlListInvoker(request *model.ShowSubnetBandwidthControlListRequest) *ShowSubnetBandwidthControlListInvoker {
	requestDef := GenReqDefForShowSubnetBandwidthControlList()
	return &ShowSubnetBandwidthControlListInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowUsingSubnets 查询正在被使用的子网id列表
//
// 根据子网id列表查询正在被桌面使用的子网id，并且返回subnetId列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowUsingSubnets(request *model.ShowUsingSubnetsRequest) (*model.ShowUsingSubnetsResponse, error) {
	requestDef := GenReqDefForShowUsingSubnets()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowUsingSubnetsResponse), nil
	}
}

// ShowUsingSubnetsInvoker 查询正在被使用的子网id列表
func (c *WorkspaceClient) ShowUsingSubnetsInvoker(request *model.ShowUsingSubnetsRequest) *ShowUsingSubnetsInvoker {
	requestDef := GenReqDefForShowUsingSubnets()
	return &ShowUsingSubnetsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSubnetBandwidth 修改云办公带宽
//
// 修改云办公带宽。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSubnetBandwidth(request *model.UpdateSubnetBandwidthRequest) (*model.UpdateSubnetBandwidthResponse, error) {
	requestDef := GenReqDefForUpdateSubnetBandwidth()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSubnetBandwidthResponse), nil
	}
}

// UpdateSubnetBandwidthInvoker 修改云办公带宽
func (c *WorkspaceClient) UpdateSubnetBandwidthInvoker(request *model.UpdateSubnetBandwidthRequest) *UpdateSubnetBandwidthInvoker {
	requestDef := GenReqDefForUpdateSubnetBandwidth()
	return &UpdateSubnetBandwidthInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSubnetBandwidthControlList 修改云办公带宽的控制配置
//
// 修改云办公带宽的控制配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSubnetBandwidthControlList(request *model.UpdateSubnetBandwidthControlListRequest) (*model.UpdateSubnetBandwidthControlListResponse, error) {
	requestDef := GenReqDefForUpdateSubnetBandwidthControlList()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSubnetBandwidthControlListResponse), nil
	}
}

// UpdateSubnetBandwidthControlListInvoker 修改云办公带宽的控制配置
func (c *WorkspaceClient) UpdateSubnetBandwidthControlListInvoker(request *model.UpdateSubnetBandwidthControlListRequest) *UpdateSubnetBandwidthControlListInvoker {
	requestDef := GenReqDefForUpdateSubnetBandwidthControlList()
	return &UpdateSubnetBandwidthControlListInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateChangeOrder 创建变更订单
//
// 变更规格、扩容磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateChangeOrder(request *model.CreateChangeOrderRequest) (*model.CreateChangeOrderResponse, error) {
	requestDef := GenReqDefForCreateChangeOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateChangeOrderResponse), nil
	}
}

// CreateChangeOrderInvoker 创建变更订单
func (c *WorkspaceClient) CreateChangeOrderInvoker(request *model.CreateChangeOrderRequest) *CreateChangeOrderInvoker {
	requestDef := GenReqDefForCreateChangeOrder()
	return &CreateChangeOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopBatchOrder 包周期桌面批量变更下单
//
// 包周期桌面批量变更下单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopBatchOrder(request *model.CreateDesktopBatchOrderRequest) (*model.CreateDesktopBatchOrderResponse, error) {
	requestDef := GenReqDefForCreateDesktopBatchOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopBatchOrderResponse), nil
	}
}

// CreateDesktopBatchOrderInvoker 包周期桌面批量变更下单
func (c *WorkspaceClient) CreateDesktopBatchOrderInvoker(request *model.CreateDesktopBatchOrderRequest) *CreateDesktopBatchOrderInvoker {
	requestDef := GenReqDefForCreateDesktopBatchOrder()
	return &CreateDesktopBatchOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopOrder 创建桌面订单
//
// 创建桌面订单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopOrder(request *model.CreateDesktopOrderRequest) (*model.CreateDesktopOrderResponse, error) {
	requestDef := GenReqDefForCreateDesktopOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopOrderResponse), nil
	}
}

// CreateDesktopOrderInvoker 创建桌面订单
func (c *WorkspaceClient) CreateDesktopOrderInvoker(request *model.CreateDesktopOrderRequest) *CreateDesktopOrderInvoker {
	requestDef := GenReqDefForCreateDesktopOrder()
	return &CreateDesktopOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopPoolChangeOrder 包周期桌面池批量变更下单
//
// 包周期桌面池批量变更下单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopPoolChangeOrder(request *model.CreateDesktopPoolChangeOrderRequest) (*model.CreateDesktopPoolChangeOrderResponse, error) {
	requestDef := GenReqDefForCreateDesktopPoolChangeOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopPoolChangeOrderResponse), nil
	}
}

// CreateDesktopPoolChangeOrderInvoker 包周期桌面池批量变更下单
func (c *WorkspaceClient) CreateDesktopPoolChangeOrderInvoker(request *model.CreateDesktopPoolChangeOrderRequest) *CreateDesktopPoolChangeOrderInvoker {
	requestDef := GenReqDefForCreateDesktopPoolChangeOrder()
	return &CreateDesktopPoolChangeOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateOrder 包周期下单
//
// 包周期资源（桌面、磁盘）下订单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateOrder(request *model.CreateOrderRequest) (*model.CreateOrderResponse, error) {
	requestDef := GenReqDefForCreateOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateOrderResponse), nil
	}
}

// CreateOrderInvoker 包周期下单
func (c *WorkspaceClient) CreateOrderInvoker(request *model.CreateOrderRequest) *CreateOrderInvoker {
	requestDef := GenReqDefForCreateOrder()
	return &CreateOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateResourcePackagesOrder 创建资源包订单
//
// 创建资源包订单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateResourcePackagesOrder(request *model.CreateResourcePackagesOrderRequest) (*model.CreateResourcePackagesOrderResponse, error) {
	requestDef := GenReqDefForCreateResourcePackagesOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateResourcePackagesOrderResponse), nil
	}
}

// CreateResourcePackagesOrderInvoker 创建资源包订单
func (c *WorkspaceClient) CreateResourcePackagesOrderInvoker(request *model.CreateResourcePackagesOrderRequest) *CreateResourcePackagesOrderInvoker {
	requestDef := GenReqDefForCreateResourcePackagesOrder()
	return &CreateResourcePackagesOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSubnetBandwidthChangeOrder 包周期云办公带宽变更下单
//
// 包周期云办公带宽变更下单。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateSubnetBandwidthChangeOrder(request *model.CreateSubnetBandwidthChangeOrderRequest) (*model.CreateSubnetBandwidthChangeOrderResponse, error) {
	requestDef := GenReqDefForCreateSubnetBandwidthChangeOrder()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSubnetBandwidthChangeOrderResponse), nil
	}
}

// CreateSubnetBandwidthChangeOrderInvoker 包周期云办公带宽变更下单
func (c *WorkspaceClient) CreateSubnetBandwidthChangeOrderInvoker(request *model.CreateSubnetBandwidthChangeOrderRequest) *CreateSubnetBandwidthChangeOrderInvoker {
	requestDef := GenReqDefForCreateSubnetBandwidthChangeOrder()
	return &CreateSubnetBandwidthChangeOrderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddOu 新增OU信息
//
// 该接口用于创建OU。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddOu(request *model.AddOuRequest) (*model.AddOuResponse, error) {
	requestDef := GenReqDefForAddOu()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddOuResponse), nil
	}
}

// AddOuInvoker 新增OU信息
func (c *WorkspaceClient) AddOuInvoker(request *model.AddOuRequest) *AddOuInvoker {
	requestDef := GenReqDefForAddOu()
	return &AddOuInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteOu 删除OU信息
//
// 该接口用于删除OU信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteOu(request *model.DeleteOuRequest) (*model.DeleteOuResponse, error) {
	requestDef := GenReqDefForDeleteOu()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteOuResponse), nil
	}
}

// DeleteOuInvoker 删除OU信息
func (c *WorkspaceClient) DeleteOuInvoker(request *model.DeleteOuRequest) *DeleteOuInvoker {
	requestDef := GenReqDefForDeleteOu()
	return &DeleteOuInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAdOuUsers 查询OU下用户信息
//
// 查询OU下用户信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAdOuUsers(request *model.ListAdOuUsersRequest) (*model.ListAdOuUsersResponse, error) {
	requestDef := GenReqDefForListAdOuUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAdOuUsersResponse), nil
	}
}

// ListAdOuUsersInvoker 查询OU下用户信息
func (c *WorkspaceClient) ListAdOuUsersInvoker(request *model.ListAdOuUsersRequest) *ListAdOuUsersInvoker {
	requestDef := GenReqDefForListAdOuUsers()
	return &ListAdOuUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAdOus 查询AD里的OU列表
//
// 查询AD里的OU列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAdOus(request *model.ListAdOusRequest) (*model.ListAdOusResponse, error) {
	requestDef := GenReqDefForListAdOus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAdOusResponse), nil
	}
}

// ListAdOusInvoker 查询AD里的OU列表
func (c *WorkspaceClient) ListAdOusInvoker(request *model.ListAdOusRequest) *ListAdOusInvoker {
	requestDef := GenReqDefForListAdOus()
	return &ListAdOusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOuDetails 查询OU列表
//
// 查询OU列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListOuDetails(request *model.ListOuDetailsRequest) (*model.ListOuDetailsResponse, error) {
	requestDef := GenReqDefForListOuDetails()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOuDetailsResponse), nil
	}
}

// ListOuDetailsInvoker 查询OU列表
func (c *WorkspaceClient) ListOuDetailsInvoker(request *model.ListOuDetailsRequest) *ListOuDetailsInvoker {
	requestDef := GenReqDefForListOuDetails()
	return &ListOuDetailsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateOuInfo 更新OU信息
//
// 更新OU信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateOuInfo(request *model.UpdateOuInfoRequest) (*model.UpdateOuInfoResponse, error) {
	requestDef := GenReqDefForUpdateOuInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateOuInfoResponse), nil
	}
}

// UpdateOuInfoInvoker 更新OU信息
func (c *WorkspaceClient) UpdateOuInfoInvoker(request *model.UpdateOuInfoRequest) *UpdateOuInfoInvoker {
	requestDef := GenReqDefForUpdateOuInfo()
	return &UpdateOuInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchUpdateTargetOfPolicyGroup 修改策略组应用对象
//
// 批量增加、删除应用对象到指定策略组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchUpdateTargetOfPolicyGroup(request *model.BatchUpdateTargetOfPolicyGroupRequest) (*model.BatchUpdateTargetOfPolicyGroupResponse, error) {
	requestDef := GenReqDefForBatchUpdateTargetOfPolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchUpdateTargetOfPolicyGroupResponse), nil
	}
}

// BatchUpdateTargetOfPolicyGroupInvoker 修改策略组应用对象
func (c *WorkspaceClient) BatchUpdateTargetOfPolicyGroupInvoker(request *model.BatchUpdateTargetOfPolicyGroupRequest) *BatchUpdateTargetOfPolicyGroupInvoker {
	requestDef := GenReqDefForBatchUpdateTargetOfPolicyGroup()
	return &BatchUpdateTargetOfPolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePolicyGroup 新增策略组
//
// 新增策略组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreatePolicyGroup(request *model.CreatePolicyGroupRequest) (*model.CreatePolicyGroupResponse, error) {
	requestDef := GenReqDefForCreatePolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePolicyGroupResponse), nil
	}
}

// CreatePolicyGroupInvoker 新增策略组
func (c *WorkspaceClient) CreatePolicyGroupInvoker(request *model.CreatePolicyGroupRequest) *CreatePolicyGroupInvoker {
	requestDef := GenReqDefForCreatePolicyGroup()
	return &CreatePolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePolicyTemplate 创建策略模板
//
// 创建策略模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreatePolicyTemplate(request *model.CreatePolicyTemplateRequest) (*model.CreatePolicyTemplateResponse, error) {
	requestDef := GenReqDefForCreatePolicyTemplate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePolicyTemplateResponse), nil
	}
}

// CreatePolicyTemplateInvoker 创建策略模板
func (c *WorkspaceClient) CreatePolicyTemplateInvoker(request *model.CreatePolicyTemplateRequest) *CreatePolicyTemplateInvoker {
	requestDef := GenReqDefForCreatePolicyTemplate()
	return &CreatePolicyTemplateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePolicyGroup 删除策略组
//
// 删除指定策略组，包含策略组对应的策略信息以及应用对象信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeletePolicyGroup(request *model.DeletePolicyGroupRequest) (*model.DeletePolicyGroupResponse, error) {
	requestDef := GenReqDefForDeletePolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePolicyGroupResponse), nil
	}
}

// DeletePolicyGroupInvoker 删除策略组
func (c *WorkspaceClient) DeletePolicyGroupInvoker(request *model.DeletePolicyGroupRequest) *DeletePolicyGroupInvoker {
	requestDef := GenReqDefForDeletePolicyGroup()
	return &DeletePolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportPolicyGroups 导出策略组
//
// 导出xml文件形式的策略组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportPolicyGroups(request *model.ExportPolicyGroupsRequest) (*model.ExportPolicyGroupsResponse, error) {
	requestDef := GenReqDefForExportPolicyGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportPolicyGroupsResponse), nil
	}
}

// ExportPolicyGroupsInvoker 导出策略组
func (c *WorkspaceClient) ExportPolicyGroupsInvoker(request *model.ExportPolicyGroupsRequest) *ExportPolicyGroupsInvoker {
	requestDef := GenReqDefForExportPolicyGroups()
	return &ExportPolicyGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ImportPolicyGroups 导入策略组
//
// 以xml文件形式导入策略组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ImportPolicyGroups(request *model.ImportPolicyGroupsRequest) (*model.ImportPolicyGroupsResponse, error) {
	requestDef := GenReqDefForImportPolicyGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ImportPolicyGroupsResponse), nil
	}
}

// ImportPolicyGroupsInvoker 导入策略组
func (c *WorkspaceClient) ImportPolicyGroupsInvoker(request *model.ImportPolicyGroupsRequest) *ImportPolicyGroupsInvoker {
	requestDef := GenReqDefForImportPolicyGroups()
	return &ImportPolicyGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOriginalPolicyInfo 查询初始策略项
//
// 查询初始策略项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListOriginalPolicyInfo(request *model.ListOriginalPolicyInfoRequest) (*model.ListOriginalPolicyInfoResponse, error) {
	requestDef := GenReqDefForListOriginalPolicyInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOriginalPolicyInfoResponse), nil
	}
}

// ListOriginalPolicyInfoInvoker 查询初始策略项
func (c *WorkspaceClient) ListOriginalPolicyInfoInvoker(request *model.ListOriginalPolicyInfoRequest) *ListOriginalPolicyInfoInvoker {
	requestDef := GenReqDefForListOriginalPolicyInfo()
	return &ListOriginalPolicyInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPoliciesOfPolicyGroup 查询策略组中的策略项
//
// 查询指定策略组内的策略项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPoliciesOfPolicyGroup(request *model.ListPoliciesOfPolicyGroupRequest) (*model.ListPoliciesOfPolicyGroupResponse, error) {
	requestDef := GenReqDefForListPoliciesOfPolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPoliciesOfPolicyGroupResponse), nil
	}
}

// ListPoliciesOfPolicyGroupInvoker 查询策略组中的策略项
func (c *WorkspaceClient) ListPoliciesOfPolicyGroupInvoker(request *model.ListPoliciesOfPolicyGroupRequest) *ListPoliciesOfPolicyGroupInvoker {
	requestDef := GenReqDefForListPoliciesOfPolicyGroup()
	return &ListPoliciesOfPolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPolicyDetailInfoById 查询策略组
//
// 根据策略组ID查询策略组详细信息，包含策略信息以及应用对象信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPolicyDetailInfoById(request *model.ListPolicyDetailInfoByIdRequest) (*model.ListPolicyDetailInfoByIdResponse, error) {
	requestDef := GenReqDefForListPolicyDetailInfoById()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPolicyDetailInfoByIdResponse), nil
	}
}

// ListPolicyDetailInfoByIdInvoker 查询策略组
func (c *WorkspaceClient) ListPolicyDetailInfoByIdInvoker(request *model.ListPolicyDetailInfoByIdRequest) *ListPolicyDetailInfoByIdInvoker {
	requestDef := GenReqDefForListPolicyDetailInfoById()
	return &ListPolicyDetailInfoByIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPolicyGroup 查询策略组列表
//
// 查询策略组概要信息列表，不包含策略信息以及应用对象信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPolicyGroup(request *model.ListPolicyGroupRequest) (*model.ListPolicyGroupResponse, error) {
	requestDef := GenReqDefForListPolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPolicyGroupResponse), nil
	}
}

// ListPolicyGroupInvoker 查询策略组列表
func (c *WorkspaceClient) ListPolicyGroupInvoker(request *model.ListPolicyGroupRequest) *ListPolicyGroupInvoker {
	requestDef := GenReqDefForListPolicyGroup()
	return &ListPolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPolicyGroupInfo 查询策略组详情列表
//
// 包含策略信息以及应用对象的信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListPolicyGroupInfo(request *model.ListPolicyGroupInfoRequest) (*model.ListPolicyGroupInfoResponse, error) {
	requestDef := GenReqDefForListPolicyGroupInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPolicyGroupInfoResponse), nil
	}
}

// ListPolicyGroupInfoInvoker 查询策略组详情列表
func (c *WorkspaceClient) ListPolicyGroupInfoInvoker(request *model.ListPolicyGroupInfoRequest) *ListPolicyGroupInfoInvoker {
	requestDef := GenReqDefForListPolicyGroupInfo()
	return &ListPolicyGroupInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTargetOfPolicyGroup 查询策略组应用对象
//
// 查询指定策略组所应用的对象。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTargetOfPolicyGroup(request *model.ListTargetOfPolicyGroupRequest) (*model.ListTargetOfPolicyGroupResponse, error) {
	requestDef := GenReqDefForListTargetOfPolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTargetOfPolicyGroupResponse), nil
	}
}

// ListTargetOfPolicyGroupInvoker 查询策略组应用对象
func (c *WorkspaceClient) ListTargetOfPolicyGroupInvoker(request *model.ListTargetOfPolicyGroupRequest) *ListTargetOfPolicyGroupInvoker {
	requestDef := GenReqDefForListTargetOfPolicyGroup()
	return &ListTargetOfPolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePoliciesOfPolicyGroup 修改策略组中的策略项
//
// 修改一个策略组的部分或者所有策略项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdatePoliciesOfPolicyGroup(request *model.UpdatePoliciesOfPolicyGroupRequest) (*model.UpdatePoliciesOfPolicyGroupResponse, error) {
	requestDef := GenReqDefForUpdatePoliciesOfPolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePoliciesOfPolicyGroupResponse), nil
	}
}

// UpdatePoliciesOfPolicyGroupInvoker 修改策略组中的策略项
func (c *WorkspaceClient) UpdatePoliciesOfPolicyGroupInvoker(request *model.UpdatePoliciesOfPolicyGroupRequest) *UpdatePoliciesOfPolicyGroupInvoker {
	requestDef := GenReqDefForUpdatePoliciesOfPolicyGroup()
	return &UpdatePoliciesOfPolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePolicyGroup 修改策略组
//
// 修改指定策略组的信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdatePolicyGroup(request *model.UpdatePolicyGroupRequest) (*model.UpdatePolicyGroupResponse, error) {
	requestDef := GenReqDefForUpdatePolicyGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePolicyGroupResponse), nil
	}
}

// UpdatePolicyGroupInvoker 修改策略组
func (c *WorkspaceClient) UpdatePolicyGroupInvoker(request *model.UpdatePolicyGroupRequest) *UpdatePolicyGroupInvoker {
	requestDef := GenReqDefForUpdatePolicyGroup()
	return &UpdatePolicyGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHourPackagesType 查询可订购小时包类型
//
// 该接口用于查询可订购小时包类型。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListHourPackagesType(request *model.ListHourPackagesTypeRequest) (*model.ListHourPackagesTypeResponse, error) {
	requestDef := GenReqDefForListHourPackagesType()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHourPackagesTypeResponse), nil
	}
}

// ListHourPackagesTypeInvoker 查询可订购小时包类型
func (c *WorkspaceClient) ListHourPackagesTypeInvoker(request *model.ListHourPackagesTypeRequest) *ListHourPackagesTypeInvoker {
	requestDef := GenReqDefForListHourPackagesType()
	return &ListHourPackagesTypeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProducts 查询产品套餐列表
//
// 该接口用于查询云桌面支持的产品套餐列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListProducts(request *model.ListProductsRequest) (*model.ListProductsResponse, error) {
	requestDef := GenReqDefForListProducts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProductsResponse), nil
	}
}

// ListProductsInvoker 查询产品套餐列表
func (c *WorkspaceClient) ListProductsInvoker(request *model.ListProductsRequest) *ListProductsInvoker {
	requestDef := GenReqDefForListProducts()
	return &ListProductsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListResourcePackages 查询按需资源包列表
//
// 该接口用于查询按需资源包列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListResourcePackages(request *model.ListResourcePackagesRequest) (*model.ListResourcePackagesResponse, error) {
	requestDef := GenReqDefForListResourcePackages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListResourcePackagesResponse), nil
	}
}

// ListResourcePackagesInvoker 查询按需资源包列表
func (c *WorkspaceClient) ListResourcePackagesInvoker(request *model.ListResourcePackagesRequest) *ListResourcePackagesInvoker {
	requestDef := GenReqDefForListResourcePackages()
	return &ListResourcePackagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSharerProducts 查询协同套餐列表
//
// 该接口用于查询协同套餐列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSharerProducts(request *model.ListSharerProductsRequest) (*model.ListSharerProductsResponse, error) {
	requestDef := GenReqDefForListSharerProducts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSharerProductsResponse), nil
	}
}

// ListSharerProductsInvoker 查询协同套餐列表
func (c *WorkspaceClient) ListSharerProductsInvoker(request *model.ListSharerProductsRequest) *ListSharerProductsInvoker {
	requestDef := GenReqDefForListSharerProducts()
	return &ListSharerProductsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTenantProfiles 查询租户功能状态
//
// 查询租户功能状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTenantProfiles(request *model.ListTenantProfilesRequest) (*model.ListTenantProfilesResponse, error) {
	requestDef := GenReqDefForListTenantProfiles()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTenantProfilesResponse), nil
	}
}

// ListTenantProfilesInvoker 查询租户功能状态
func (c *WorkspaceClient) ListTenantProfilesInvoker(request *model.ListTenantProfilesRequest) *ListTenantProfilesInvoker {
	requestDef := GenReqDefForListTenantProfiles()
	return &ListTenantProfilesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTenantProfile 启禁用租户功能
//
// 启禁用租户功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateTenantProfile(request *model.UpdateTenantProfileRequest) (*model.UpdateTenantProfileResponse, error) {
	requestDef := GenReqDefForUpdateTenantProfile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTenantProfileResponse), nil
	}
}

// UpdateTenantProfileInvoker 启禁用租户功能
func (c *WorkspaceClient) UpdateTenantProfileInvoker(request *model.UpdateTenantProfileRequest) *UpdateTenantProfileInvoker {
	requestDef := GenReqDefForUpdateTenantProfile()
	return &UpdateTenantProfileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateProvider 新增供应商配置
//
// 创建供应商，支持同时批量创建关联的模型。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateProvider(request *model.CreateProviderRequest) (*model.CreateProviderResponse, error) {
	requestDef := GenReqDefForCreateProvider()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateProviderResponse), nil
	}
}

// CreateProviderInvoker 新增供应商配置
func (c *WorkspaceClient) CreateProviderInvoker(request *model.CreateProviderRequest) *CreateProviderInvoker {
	requestDef := GenReqDefForCreateProvider()
	return &CreateProviderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteProvider 删除供应商配置
//
// 删除供应商。删除成功后自动删除下属所有模型记录；触发模型重新下发事件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteProvider(request *model.DeleteProviderRequest) (*model.DeleteProviderResponse, error) {
	requestDef := GenReqDefForDeleteProvider()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteProviderResponse), nil
	}
}

// DeleteProviderInvoker 删除供应商配置
func (c *WorkspaceClient) DeleteProviderInvoker(request *model.DeleteProviderRequest) *DeleteProviderInvoker {
	requestDef := GenReqDefForDeleteProvider()
	return &DeleteProviderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProviderTemplates 查询供应商模板列表
//
// 获取内置供应商模板列表（hw_maas、deepseek）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListProviderTemplates(request *model.ListProviderTemplatesRequest) (*model.ListProviderTemplatesResponse, error) {
	requestDef := GenReqDefForListProviderTemplates()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProviderTemplatesResponse), nil
	}
}

// ListProviderTemplatesInvoker 查询供应商模板列表
func (c *WorkspaceClient) ListProviderTemplatesInvoker(request *model.ListProviderTemplatesRequest) *ListProviderTemplatesInvoker {
	requestDef := GenReqDefForListProviderTemplates()
	return &ListProviderTemplatesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProviders 查询供应商配置列表
//
// 获取供应商列表，支持分页和多维度筛选。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListProviders(request *model.ListProvidersRequest) (*model.ListProvidersResponse, error) {
	requestDef := GenReqDefForListProviders()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProvidersResponse), nil
	}
}

// ListProvidersInvoker 查询供应商配置列表
func (c *WorkspaceClient) ListProvidersInvoker(request *model.ListProvidersRequest) *ListProvidersInvoker {
	requestDef := GenReqDefForListProviders()
	return &ListProvidersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRemoteProviderModels 查询供应商远程模型列表
//
// 根据供应商配置查询第三方平台的可用模型列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListRemoteProviderModels(request *model.ListRemoteProviderModelsRequest) (*model.ListRemoteProviderModelsResponse, error) {
	requestDef := GenReqDefForListRemoteProviderModels()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRemoteProviderModelsResponse), nil
	}
}

// ListRemoteProviderModelsInvoker 查询供应商远程模型列表
func (c *WorkspaceClient) ListRemoteProviderModelsInvoker(request *model.ListRemoteProviderModelsRequest) *ListRemoteProviderModelsInvoker {
	requestDef := GenReqDefForListRemoteProviderModels()
	return &ListRemoteProviderModelsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowProvider 查询供应商详情
//
// 获取供应商详情，包含关联的分组列表和下属模型列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowProvider(request *model.ShowProviderRequest) (*model.ShowProviderResponse, error) {
	requestDef := GenReqDefForShowProvider()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowProviderResponse), nil
	}
}

// ShowProviderInvoker 查询供应商详情
func (c *WorkspaceClient) ShowProviderInvoker(request *model.ShowProviderRequest) *ShowProviderInvoker {
	requestDef := GenReqDefForShowProvider()
	return &ShowProviderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateProvider 更新供应商配置
//
// 更新供应商信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateProvider(request *model.UpdateProviderRequest) (*model.UpdateProviderResponse, error) {
	requestDef := GenReqDefForUpdateProvider()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateProviderResponse), nil
	}
}

// UpdateProviderInvoker 更新供应商配置
func (c *WorkspaceClient) UpdateProviderInvoker(request *model.UpdateProviderRequest) *UpdateProviderInvoker {
	requestDef := GenReqDefForUpdateProvider()
	return &UpdateProviderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// VerifyProvider 验证供应商配置
//
// 验证供应商连通性和 API Key 有效性。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) VerifyProvider(request *model.VerifyProviderRequest) (*model.VerifyProviderResponse, error) {
	requestDef := GenReqDefForVerifyProvider()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.VerifyProviderResponse), nil
	}
}

// VerifyProviderInvoker 验证供应商配置
func (c *WorkspaceClient) VerifyProviderInvoker(request *model.VerifyProviderRequest) *VerifyProviderInvoker {
	requestDef := GenReqDefForVerifyProvider()
	return &VerifyProviderInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowQuotaDetails 查询租户单个站点配额详情
//
// 查询租户单个站点配额详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowQuotaDetails(request *model.ShowQuotaDetailsRequest) (*model.ShowQuotaDetailsResponse, error) {
	requestDef := GenReqDefForShowQuotaDetails()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowQuotaDetailsResponse), nil
	}
}

// ShowQuotaDetailsInvoker 查询租户单个站点配额详情
func (c *WorkspaceClient) ShowQuotaDetailsInvoker(request *model.ShowQuotaDetailsRequest) *ShowQuotaDetailsInvoker {
	requestDef := GenReqDefForShowQuotaDetails()
	return &ShowQuotaDetailsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowQuotas 查询租户配额
//
// Console Framework和WKSDesktopManager调用该接口查询租户配额。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowQuotas(request *model.ShowQuotasRequest) (*model.ShowQuotasResponse, error) {
	requestDef := GenReqDefForShowQuotas()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowQuotasResponse), nil
	}
}

// ShowQuotasInvoker 查询租户配额
func (c *WorkspaceClient) ShowQuotasInvoker(request *model.ShowQuotasRequest) *ShowQuotasInvoker {
	requestDef := GenReqDefForShowQuotas()
	return &ShowQuotasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteScheduledTasks 批量删除定时任务
//
// 批量删除定时任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteScheduledTasks(request *model.BatchDeleteScheduledTasksRequest) (*model.BatchDeleteScheduledTasksResponse, error) {
	requestDef := GenReqDefForBatchDeleteScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteScheduledTasksResponse), nil
	}
}

// BatchDeleteScheduledTasksInvoker 批量删除定时任务
func (c *WorkspaceClient) BatchDeleteScheduledTasksInvoker(request *model.BatchDeleteScheduledTasksRequest) *BatchDeleteScheduledTasksInvoker {
	requestDef := GenReqDefForBatchDeleteScheduledTasks()
	return &BatchDeleteScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateScheduledTasks 创建定时任务
//
// 创建定时任务。
// 注:需通过开通委托功能接口先对云服务进行授权才可以使用该功能
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateScheduledTasks(request *model.CreateScheduledTasksRequest) (*model.CreateScheduledTasksResponse, error) {
	requestDef := GenReqDefForCreateScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateScheduledTasksResponse), nil
	}
}

// CreateScheduledTasksInvoker 创建定时任务
func (c *WorkspaceClient) CreateScheduledTasksInvoker(request *model.CreateScheduledTasksRequest) *CreateScheduledTasksInvoker {
	requestDef := GenReqDefForCreateScheduledTasks()
	return &CreateScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteScheduledTasks 删除定时任务
//
// 删除定时任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteScheduledTasks(request *model.DeleteScheduledTasksRequest) (*model.DeleteScheduledTasksResponse, error) {
	requestDef := GenReqDefForDeleteScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteScheduledTasksResponse), nil
	}
}

// DeleteScheduledTasksInvoker 删除定时任务
func (c *WorkspaceClient) DeleteScheduledTasksInvoker(request *model.DeleteScheduledTasksRequest) *DeleteScheduledTasksInvoker {
	requestDef := GenReqDefForDeleteScheduledTasks()
	return &DeleteScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportScheduledTasksRecords 导出定时任务记录及执行详情
//
// 导出定时任务记录及执行详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportScheduledTasksRecords(request *model.ExportScheduledTasksRecordsRequest) (*model.ExportScheduledTasksRecordsResponse, error) {
	requestDef := GenReqDefForExportScheduledTasksRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportScheduledTasksRecordsResponse), nil
	}
}

// ExportScheduledTasksRecordsInvoker 导出定时任务记录及执行详情
func (c *WorkspaceClient) ExportScheduledTasksRecordsInvoker(request *model.ExportScheduledTasksRecordsRequest) *ExportScheduledTasksRecordsInvoker {
	requestDef := GenReqDefForExportScheduledTasksRecords()
	return &ExportScheduledTasksRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListFutureExecutions 未来执行的具体时间列表
//
// 未来执行的具体时间列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListFutureExecutions(request *model.ListFutureExecutionsRequest) (*model.ListFutureExecutionsResponse, error) {
	requestDef := GenReqDefForListFutureExecutions()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListFutureExecutionsResponse), nil
	}
}

// ListFutureExecutionsInvoker 未来执行的具体时间列表
func (c *WorkspaceClient) ListFutureExecutionsInvoker(request *model.ListFutureExecutionsRequest) *ListFutureExecutionsInvoker {
	requestDef := GenReqDefForListFutureExecutions()
	return &ListFutureExecutionsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListLifeCycleTypeConfigurations 查询生命周期类型配置
//
// 根据type查询Apollo配置项life.cycle.type.action，获取对应的配置信息。不传type时返回所有配置项。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListLifeCycleTypeConfigurations(request *model.ListLifeCycleTypeConfigurationsRequest) (*model.ListLifeCycleTypeConfigurationsResponse, error) {
	requestDef := GenReqDefForListLifeCycleTypeConfigurations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListLifeCycleTypeConfigurationsResponse), nil
	}
}

// ListLifeCycleTypeConfigurationsInvoker 查询生命周期类型配置
func (c *WorkspaceClient) ListLifeCycleTypeConfigurationsInvoker(request *model.ListLifeCycleTypeConfigurationsRequest) *ListLifeCycleTypeConfigurationsInvoker {
	requestDef := GenReqDefForListLifeCycleTypeConfigurations()
	return &ListLifeCycleTypeConfigurationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduledTasks 查询定时任务列表
//
// 查询定时任务列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScheduledTasks(request *model.ListScheduledTasksRequest) (*model.ListScheduledTasksResponse, error) {
	requestDef := GenReqDefForListScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduledTasksResponse), nil
	}
}

// ListScheduledTasksInvoker 查询定时任务列表
func (c *WorkspaceClient) ListScheduledTasksInvoker(request *model.ListScheduledTasksRequest) *ListScheduledTasksInvoker {
	requestDef := GenReqDefForListScheduledTasks()
	return &ListScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduledTasksRecords 查询定时任务执行记录
//
// 查询定时任务执行记录。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScheduledTasksRecords(request *model.ListScheduledTasksRecordsRequest) (*model.ListScheduledTasksRecordsResponse, error) {
	requestDef := GenReqDefForListScheduledTasksRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduledTasksRecordsResponse), nil
	}
}

// ListScheduledTasksRecordsInvoker 查询定时任务执行记录
func (c *WorkspaceClient) ListScheduledTasksRecordsInvoker(request *model.ListScheduledTasksRecordsRequest) *ListScheduledTasksRecordsInvoker {
	requestDef := GenReqDefForListScheduledTasksRecords()
	return &ListScheduledTasksRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduledTasksRecordsDetails 查询定时任务执行记录详情
//
// 查询定时任务执行记录详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScheduledTasksRecordsDetails(request *model.ListScheduledTasksRecordsDetailsRequest) (*model.ListScheduledTasksRecordsDetailsResponse, error) {
	requestDef := GenReqDefForListScheduledTasksRecordsDetails()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduledTasksRecordsDetailsResponse), nil
	}
}

// ListScheduledTasksRecordsDetailsInvoker 查询定时任务执行记录详情
func (c *WorkspaceClient) ListScheduledTasksRecordsDetailsInvoker(request *model.ListScheduledTasksRecordsDetailsRequest) *ListScheduledTasksRecordsDetailsInvoker {
	requestDef := GenReqDefForListScheduledTasksRecordsDetails()
	return &ListScheduledTasksRecordsDetailsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTimeZones 获取时区配置
//
// 获取时区配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTimeZones(request *model.ListTimeZonesRequest) (*model.ListTimeZonesResponse, error) {
	requestDef := GenReqDefForListTimeZones()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTimeZonesResponse), nil
	}
}

// ListTimeZonesInvoker 获取时区配置
func (c *WorkspaceClient) ListTimeZonesInvoker(request *model.ListTimeZonesRequest) *ListTimeZonesInvoker {
	requestDef := GenReqDefForListTimeZones()
	return &ListTimeZonesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowScheduledTasks 查询定时任务详情
//
// 查询定时任务详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowScheduledTasks(request *model.ShowScheduledTasksRequest) (*model.ShowScheduledTasksResponse, error) {
	requestDef := GenReqDefForShowScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowScheduledTasksResponse), nil
	}
}

// ShowScheduledTasksInvoker 查询定时任务详情
func (c *WorkspaceClient) ShowScheduledTasksInvoker(request *model.ShowScheduledTasksRequest) *ShowScheduledTasksInvoker {
	requestDef := GenReqDefForShowScheduledTasks()
	return &ShowScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateScheduledTasks 修改定时任务
//
// 修改定时任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateScheduledTasks(request *model.UpdateScheduledTasksRequest) (*model.UpdateScheduledTasksResponse, error) {
	requestDef := GenReqDefForUpdateScheduledTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateScheduledTasksResponse), nil
	}
}

// UpdateScheduledTasksInvoker 修改定时任务
func (c *WorkspaceClient) UpdateScheduledTasksInvoker(request *model.UpdateScheduledTasksRequest) *UpdateScheduledTasksInvoker {
	requestDef := GenReqDefForUpdateScheduledTasks()
	return &UpdateScheduledTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateUpgradeScheduleTask 创建升级定时任务
//
// 创建升级任务，支持配置定时任务、执行策略、灰度策略、应用对象等。
// - 任务名称在当前项目下唯一
// - 创建后默认按配置的定时规则执行
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateUpgradeScheduleTask(request *model.CreateUpgradeScheduleTaskRequest) (*model.CreateUpgradeScheduleTaskResponse, error) {
	requestDef := GenReqDefForCreateUpgradeScheduleTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateUpgradeScheduleTaskResponse), nil
	}
}

// CreateUpgradeScheduleTaskInvoker 创建升级定时任务
func (c *WorkspaceClient) CreateUpgradeScheduleTaskInvoker(request *model.CreateUpgradeScheduleTaskRequest) *CreateUpgradeScheduleTaskInvoker {
	requestDef := GenReqDefForCreateUpgradeScheduleTask()
	return &CreateUpgradeScheduleTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteUpgradeTask 批量删除升级任务
//
// 批量删除指定的升级任务。
// - 同时删除任务关联的应用对象信息
// - 删除后不可恢复
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteUpgradeTask(request *model.DeleteUpgradeTaskRequest) (*model.DeleteUpgradeTaskResponse, error) {
	requestDef := GenReqDefForDeleteUpgradeTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteUpgradeTaskResponse), nil
	}
}

// DeleteUpgradeTaskInvoker 批量删除升级任务
func (c *WorkspaceClient) DeleteUpgradeTaskInvoker(request *model.DeleteUpgradeTaskRequest) *DeleteUpgradeTaskInvoker {
	requestDef := GenReqDefForDeleteUpgradeTask()
	return &DeleteUpgradeTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteTriggerUpgrade 触发升级任务
//
// 根据配置参数触发桌面升级任务。
// - 支持强制升级、版本指定、超时控制及通知功能
// - 触发后立即执行，不受定时任务调度
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExecuteTriggerUpgrade(request *model.ExecuteTriggerUpgradeRequest) (*model.ExecuteTriggerUpgradeResponse, error) {
	requestDef := GenReqDefForExecuteTriggerUpgrade()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteTriggerUpgradeResponse), nil
	}
}

// ExecuteTriggerUpgradeInvoker 触发升级任务
func (c *WorkspaceClient) ExecuteTriggerUpgradeInvoker(request *model.ExecuteTriggerUpgradeRequest) *ExecuteTriggerUpgradeInvoker {
	requestDef := GenReqDefForExecuteTriggerUpgrade()
	return &ExecuteTriggerUpgradeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTaskApplyObjects 查询升级任务应用对象列表
//
// 分页查询指定任务下的应用对象列表。
// - 支持按应用对象名称模糊匹配
// - 按任务ID精确匹配
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTaskApplyObjects(request *model.ListTaskApplyObjectsRequest) (*model.ListTaskApplyObjectsResponse, error) {
	requestDef := GenReqDefForListTaskApplyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTaskApplyObjectsResponse), nil
	}
}

// ListTaskApplyObjectsInvoker 查询升级任务应用对象列表
func (c *WorkspaceClient) ListTaskApplyObjectsInvoker(request *model.ListTaskApplyObjectsRequest) *ListTaskApplyObjectsInvoker {
	requestDef := GenReqDefForListTaskApplyObjects()
	return &ListTaskApplyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUpgradeTasks 查询升级任务列表
//
// 分页查询升级任务列表。
// - 支持按任务名称（模糊）、任务类型、执行周期类型、启用状态、上次执行状态条件查询
// - 默认按创建时间倒序排序
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUpgradeTasks(request *model.ListUpgradeTasksRequest) (*model.ListUpgradeTasksResponse, error) {
	requestDef := GenReqDefForListUpgradeTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUpgradeTasksResponse), nil
	}
}

// ListUpgradeTasksInvoker 查询升级任务列表
func (c *WorkspaceClient) ListUpgradeTasksInvoker(request *model.ListUpgradeTasksRequest) *ListUpgradeTasksInvoker {
	requestDef := GenReqDefForListUpgradeTasks()
	return &ListUpgradeTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RetryUpgradeRecordDetail 根据升级记录详情重试
//
// 根据升级记录详情重试
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RetryUpgradeRecordDetail(request *model.RetryUpgradeRecordDetailRequest) (*model.RetryUpgradeRecordDetailResponse, error) {
	requestDef := GenReqDefForRetryUpgradeRecordDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RetryUpgradeRecordDetailResponse), nil
	}
}

// RetryUpgradeRecordDetailInvoker 根据升级记录详情重试
func (c *WorkspaceClient) RetryUpgradeRecordDetailInvoker(request *model.RetryUpgradeRecordDetailRequest) *RetryUpgradeRecordDetailInvoker {
	requestDef := GenReqDefForRetryUpgradeRecordDetail()
	return &RetryUpgradeRecordDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowUpgradeTaskDetail 查询升级任务详情
//
// 根据任务ID查询升级任务详情。
// - 包括定时配置、执行策略、灰度配置、应用对象等完整信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowUpgradeTaskDetail(request *model.ShowUpgradeTaskDetailRequest) (*model.ShowUpgradeTaskDetailResponse, error) {
	requestDef := GenReqDefForShowUpgradeTaskDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowUpgradeTaskDetailResponse), nil
	}
}

// ShowUpgradeTaskDetailInvoker 查询升级任务详情
func (c *WorkspaceClient) ShowUpgradeTaskDetailInvoker(request *model.ShowUpgradeTaskDetailRequest) *ShowUpgradeTaskDetailInvoker {
	requestDef := GenReqDefForShowUpgradeTaskDetail()
	return &ShowUpgradeTaskDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateUpgradeTask 修改升级任务
//
// 修改升级任务配置。
// - 仅传入的字段会被更新，未传入的字段保持不变
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateUpgradeTask(request *model.UpdateUpgradeTaskRequest) (*model.UpdateUpgradeTaskResponse, error) {
	requestDef := GenReqDefForUpdateUpgradeTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateUpgradeTaskResponse), nil
	}
}

// UpdateUpgradeTaskInvoker 修改升级任务
func (c *WorkspaceClient) UpdateUpgradeTaskInvoker(request *model.UpdateUpgradeTaskRequest) *UpdateUpgradeTaskInvoker {
	requestDef := GenReqDefForUpdateUpgradeTask()
	return &UpdateUpgradeTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteScreenRecords 批量删除录屏记录
//
// 批量删除录屏记录。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteScreenRecords(request *model.BatchDeleteScreenRecordsRequest) (*model.BatchDeleteScreenRecordsResponse, error) {
	requestDef := GenReqDefForBatchDeleteScreenRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteScreenRecordsResponse), nil
	}
}

// BatchDeleteScreenRecordsInvoker 批量删除录屏记录
func (c *WorkspaceClient) BatchDeleteScreenRecordsInvoker(request *model.BatchDeleteScreenRecordsRequest) *BatchDeleteScreenRecordsInvoker {
	requestDef := GenReqDefForBatchDeleteScreenRecords()
	return &BatchDeleteScreenRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopOperations 查询桌面关键事件列表
//
// 查询桌面关键事件列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopOperations(request *model.ListDesktopOperationsRequest) (*model.ListDesktopOperationsResponse, error) {
	requestDef := GenReqDefForListDesktopOperations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopOperationsResponse), nil
	}
}

// ListDesktopOperationsInvoker 查询桌面关键事件列表
func (c *WorkspaceClient) ListDesktopOperationsInvoker(request *model.ListDesktopOperationsRequest) *ListDesktopOperationsInvoker {
	requestDef := GenReqDefForListDesktopOperations()
	return &ListDesktopOperationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDownloadAddress 查询下载地址列表
//
// 查询下载地址列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDownloadAddress(request *model.ListDownloadAddressRequest) (*model.ListDownloadAddressResponse, error) {
	requestDef := GenReqDefForListDownloadAddress()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDownloadAddressResponse), nil
	}
}

// ListDownloadAddressInvoker 查询下载地址列表
func (c *WorkspaceClient) ListDownloadAddressInvoker(request *model.ListDownloadAddressRequest) *ListDownloadAddressInvoker {
	requestDef := GenReqDefForListDownloadAddress()
	return &ListDownloadAddressInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScreenRecords 查询录屏记录列表
//
// 查询录屏记录列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScreenRecords(request *model.ListScreenRecordsRequest) (*model.ListScreenRecordsResponse, error) {
	requestDef := GenReqDefForListScreenRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScreenRecordsResponse), nil
	}
}

// ListScreenRecordsInvoker 查询录屏记录列表
func (c *WorkspaceClient) ListScreenRecordsInvoker(request *model.ListScreenRecordsRequest) *ListScreenRecordsInvoker {
	requestDef := GenReqDefForListScreenRecords()
	return &ListScreenRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScreenRecordsTrafficLimitConfig 查询站点录屏限速配置
//
// 查询站点录屏限速配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScreenRecordsTrafficLimitConfig(request *model.ListScreenRecordsTrafficLimitConfigRequest) (*model.ListScreenRecordsTrafficLimitConfigResponse, error) {
	requestDef := GenReqDefForListScreenRecordsTrafficLimitConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScreenRecordsTrafficLimitConfigResponse), nil
	}
}

// ListScreenRecordsTrafficLimitConfigInvoker 查询站点录屏限速配置
func (c *WorkspaceClient) ListScreenRecordsTrafficLimitConfigInvoker(request *model.ListScreenRecordsTrafficLimitConfigRequest) *ListScreenRecordsTrafficLimitConfigInvoker {
	requestDef := GenReqDefForListScreenRecordsTrafficLimitConfig()
	return &ListScreenRecordsTrafficLimitConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowScreenRecord 查询录屏详情
//
// 查询录屏详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowScreenRecord(request *model.ShowScreenRecordRequest) (*model.ShowScreenRecordResponse, error) {
	requestDef := GenReqDefForShowScreenRecord()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowScreenRecordResponse), nil
	}
}

// ShowScreenRecordInvoker 查询录屏详情
func (c *WorkspaceClient) ShowScreenRecordInvoker(request *model.ShowScreenRecordRequest) *ShowScreenRecordInvoker {
	requestDef := GenReqDefForShowScreenRecord()
	return &ShowScreenRecordInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateScreenRecords 更新录屏全速上传详情
//
// 更新录屏全速上传详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateScreenRecords(request *model.UpdateScreenRecordsRequest) (*model.UpdateScreenRecordsResponse, error) {
	requestDef := GenReqDefForUpdateScreenRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateScreenRecordsResponse), nil
	}
}

// UpdateScreenRecordsInvoker 更新录屏全速上传详情
func (c *WorkspaceClient) UpdateScreenRecordsInvoker(request *model.UpdateScreenRecordsRequest) *UpdateScreenRecordsInvoker {
	requestDef := GenReqDefForUpdateScreenRecords()
	return &UpdateScreenRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateScreenRecordsTrafficLimitConfig 更新站点录屏限速配置
//
// 更新站点录屏限速配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateScreenRecordsTrafficLimitConfig(request *model.UpdateScreenRecordsTrafficLimitConfigRequest) (*model.UpdateScreenRecordsTrafficLimitConfigResponse, error) {
	requestDef := GenReqDefForUpdateScreenRecordsTrafficLimitConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateScreenRecordsTrafficLimitConfigResponse), nil
	}
}

// UpdateScreenRecordsTrafficLimitConfigInvoker 更新站点录屏限速配置
func (c *WorkspaceClient) UpdateScreenRecordsTrafficLimitConfigInvoker(request *model.UpdateScreenRecordsTrafficLimitConfigRequest) *UpdateScreenRecordsTrafficLimitConfigInvoker {
	requestDef := GenReqDefForUpdateScreenRecordsTrafficLimitConfig()
	return &UpdateScreenRecordsTrafficLimitConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateScript 新增脚本
//
// 新增脚本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateScript(request *model.CreateScriptRequest) (*model.CreateScriptResponse, error) {
	requestDef := GenReqDefForCreateScript()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateScriptResponse), nil
	}
}

// CreateScriptInvoker 新增脚本
func (c *WorkspaceClient) CreateScriptInvoker(request *model.CreateScriptRequest) *CreateScriptInvoker {
	requestDef := GenReqDefForCreateScript()
	return &CreateScriptInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteScript 删除脚本
//
// 删除脚本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteScript(request *model.DeleteScriptRequest) (*model.DeleteScriptResponse, error) {
	requestDef := GenReqDefForDeleteScript()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteScriptResponse), nil
	}
}

// DeleteScriptInvoker 删除脚本
func (c *WorkspaceClient) DeleteScriptInvoker(request *model.DeleteScriptRequest) *DeleteScriptInvoker {
	requestDef := GenReqDefForDeleteScript()
	return &DeleteScriptInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteScriptByDesktopTag 按桌面标签下发执行脚本或命令
//
// 按桌面标签下发执行脚本或命令。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExecuteScriptByDesktopTag(request *model.ExecuteScriptByDesktopTagRequest) (*model.ExecuteScriptByDesktopTagResponse, error) {
	requestDef := GenReqDefForExecuteScriptByDesktopTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteScriptByDesktopTagResponse), nil
	}
}

// ExecuteScriptByDesktopTagInvoker 按桌面标签下发执行脚本或命令
func (c *WorkspaceClient) ExecuteScriptByDesktopTagInvoker(request *model.ExecuteScriptByDesktopTagRequest) *ExecuteScriptByDesktopTagInvoker {
	requestDef := GenReqDefForExecuteScriptByDesktopTag()
	return &ExecuteScriptByDesktopTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteScriptOrCommand 批量执行脚本或命令
//
// 批量执行脚本或命令。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExecuteScriptOrCommand(request *model.ExecuteScriptOrCommandRequest) (*model.ExecuteScriptOrCommandResponse, error) {
	requestDef := GenReqDefForExecuteScriptOrCommand()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteScriptOrCommandResponse), nil
	}
}

// ExecuteScriptOrCommandInvoker 批量执行脚本或命令
func (c *WorkspaceClient) ExecuteScriptOrCommandInvoker(request *model.ExecuteScriptOrCommandRequest) *ExecuteScriptOrCommandInvoker {
	requestDef := GenReqDefForExecuteScriptOrCommand()
	return &ExecuteScriptOrCommandInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScriptRecords 查询脚本执行记录列表
//
// 查询脚本执行记录列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScriptRecords(request *model.ListScriptRecordsRequest) (*model.ListScriptRecordsResponse, error) {
	requestDef := GenReqDefForListScriptRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScriptRecordsResponse), nil
	}
}

// ListScriptRecordsInvoker 查询脚本执行记录列表
func (c *WorkspaceClient) ListScriptRecordsInvoker(request *model.ListScriptRecordsRequest) *ListScriptRecordsInvoker {
	requestDef := GenReqDefForListScriptRecords()
	return &ListScriptRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScriptTasks 查询脚本任务列表
//
// 查询脚本任务列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScriptTasks(request *model.ListScriptTasksRequest) (*model.ListScriptTasksResponse, error) {
	requestDef := GenReqDefForListScriptTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScriptTasksResponse), nil
	}
}

// ListScriptTasksInvoker 查询脚本任务列表
func (c *WorkspaceClient) ListScriptTasksInvoker(request *model.ListScriptTasksRequest) *ListScriptTasksInvoker {
	requestDef := GenReqDefForListScriptTasks()
	return &ListScriptTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScripts 查询脚本列表
//
// 查询脚本列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListScripts(request *model.ListScriptsRequest) (*model.ListScriptsResponse, error) {
	requestDef := GenReqDefForListScripts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScriptsResponse), nil
	}
}

// ListScriptsInvoker 查询脚本列表
func (c *WorkspaceClient) ListScriptsInvoker(request *model.ListScriptsRequest) *ListScriptsInvoker {
	requestDef := GenReqDefForListScripts()
	return &ListScriptsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RetryScriptExecution 重试脚本或执行脚本失败的任务
//
// 重试脚本或执行脚本失败的任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RetryScriptExecution(request *model.RetryScriptExecutionRequest) (*model.RetryScriptExecutionResponse, error) {
	requestDef := GenReqDefForRetryScriptExecution()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RetryScriptExecutionResponse), nil
	}
}

// RetryScriptExecutionInvoker 重试脚本或执行脚本失败的任务
func (c *WorkspaceClient) RetryScriptExecutionInvoker(request *model.RetryScriptExecutionRequest) *RetryScriptExecutionInvoker {
	requestDef := GenReqDefForRetryScriptExecution()
	return &RetryScriptExecutionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowScriptDetail 查询脚本详情
//
// 查询脚本详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowScriptDetail(request *model.ShowScriptDetailRequest) (*model.ShowScriptDetailResponse, error) {
	requestDef := GenReqDefForShowScriptDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowScriptDetailResponse), nil
	}
}

// ShowScriptDetailInvoker 查询脚本详情
func (c *WorkspaceClient) ShowScriptDetailInvoker(request *model.ShowScriptDetailRequest) *ShowScriptDetailInvoker {
	requestDef := GenReqDefForShowScriptDetail()
	return &ShowScriptDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowScriptRecordDetail 查询脚本执行记录详情
//
// 查询脚本执行记录详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowScriptRecordDetail(request *model.ShowScriptRecordDetailRequest) (*model.ShowScriptRecordDetailResponse, error) {
	requestDef := GenReqDefForShowScriptRecordDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowScriptRecordDetailResponse), nil
	}
}

// ShowScriptRecordDetailInvoker 查询脚本执行记录详情
func (c *WorkspaceClient) ShowScriptRecordDetailInvoker(request *model.ShowScriptRecordDetailRequest) *ShowScriptRecordDetailInvoker {
	requestDef := GenReqDefForShowScriptRecordDetail()
	return &ShowScriptRecordDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StopScriptExecution 停止脚本或者命令执行任务
//
// 停止脚本或者命令执行任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) StopScriptExecution(request *model.StopScriptExecutionRequest) (*model.StopScriptExecutionResponse, error) {
	requestDef := GenReqDefForStopScriptExecution()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StopScriptExecutionResponse), nil
	}
}

// StopScriptExecutionInvoker 停止脚本或者命令执行任务
func (c *WorkspaceClient) StopScriptExecutionInvoker(request *model.StopScriptExecutionRequest) *StopScriptExecutionInvoker {
	requestDef := GenReqDefForStopScriptExecution()
	return &StopScriptExecutionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateScript 更新脚本
//
// 更新脚本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateScript(request *model.UpdateScriptRequest) (*model.UpdateScriptResponse, error) {
	requestDef := GenReqDefForUpdateScript()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateScriptResponse), nil
	}
}

// UpdateScriptInvoker 更新脚本
func (c *WorkspaceClient) UpdateScriptInvoker(request *model.UpdateScriptRequest) *UpdateScriptInvoker {
	requestDef := GenReqDefForUpdateScript()
	return &UpdateScriptInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddDesktopSubResources 桌面购买附属资源
//
// 存量桌面购买附属资源。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddDesktopSubResources(request *model.AddDesktopSubResourcesRequest) (*model.AddDesktopSubResourcesResponse, error) {
	requestDef := GenReqDefForAddDesktopSubResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddDesktopSubResourcesResponse), nil
	}
}

// AddDesktopSubResourcesInvoker 桌面购买附属资源
func (c *WorkspaceClient) AddDesktopSubResourcesInvoker(request *model.AddDesktopSubResourcesRequest) *AddDesktopSubResourcesInvoker {
	requestDef := GenReqDefForAddDesktopSubResources()
	return &AddDesktopSubResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDesktopSubResources 桌面删除附属资源
//
// 桌面删除附属资源。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteDesktopSubResources(request *model.DeleteDesktopSubResourcesRequest) (*model.DeleteDesktopSubResourcesResponse, error) {
	requestDef := GenReqDefForDeleteDesktopSubResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDesktopSubResourcesResponse), nil
	}
}

// DeleteDesktopSubResourcesInvoker 桌面删除附属资源
func (c *WorkspaceClient) DeleteDesktopSubResourcesInvoker(request *model.DeleteDesktopSubResourcesRequest) *DeleteDesktopSubResourcesInvoker {
	requestDef := GenReqDefForDeleteDesktopSubResources()
	return &DeleteDesktopSubResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowShareSpaceConfig 查询协同桌面默认用户配置
//
// 查询协同桌面默认用户配置（当前功能公测中,需要使用请联系管理员申请使用）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowShareSpaceConfig(request *model.ShowShareSpaceConfigRequest) (*model.ShowShareSpaceConfigResponse, error) {
	requestDef := GenReqDefForShowShareSpaceConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowShareSpaceConfigResponse), nil
	}
}

// ShowShareSpaceConfigInvoker 查询协同桌面默认用户配置
func (c *WorkspaceClient) ShowShareSpaceConfigInvoker(request *model.ShowShareSpaceConfigRequest) *ShowShareSpaceConfigInvoker {
	requestDef := GenReqDefForShowShareSpaceConfig()
	return &ShowShareSpaceConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateShareSpaceConfig 设置协同桌面默认用户配置
//
// 设置协同桌面默认用户配置（当前功能公测中，需要使用请联系管理员申请使用）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateShareSpaceConfig(request *model.UpdateShareSpaceConfigRequest) (*model.UpdateShareSpaceConfigResponse, error) {
	requestDef := GenReqDefForUpdateShareSpaceConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateShareSpaceConfigResponse), nil
	}
}

// UpdateShareSpaceConfigInvoker 设置协同桌面默认用户配置
func (c *WorkspaceClient) UpdateShareSpaceConfigInvoker(request *model.UpdateShareSpaceConfigRequest) *UpdateShareSpaceConfigInvoker {
	requestDef := GenReqDefForUpdateShareSpaceConfig()
	return &UpdateShareSpaceConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddSite 新增站点
//
// 新增站点信息的接口。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddSite(request *model.AddSiteRequest) (*model.AddSiteResponse, error) {
	requestDef := GenReqDefForAddSite()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddSiteResponse), nil
	}
}

// AddSiteInvoker 新增站点
func (c *WorkspaceClient) AddSiteInvoker(request *model.AddSiteRequest) *AddSiteInvoker {
	requestDef := GenReqDefForAddSite()
	return &AddSiteInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckEdgeSiteResources 校验边缘站点资源
//
// 校验边缘站点资源。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckEdgeSiteResources(request *model.CheckEdgeSiteResourcesRequest) (*model.CheckEdgeSiteResourcesResponse, error) {
	requestDef := GenReqDefForCheckEdgeSiteResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckEdgeSiteResourcesResponse), nil
	}
}

// CheckEdgeSiteResourcesInvoker 校验边缘站点资源
func (c *WorkspaceClient) CheckEdgeSiteResourcesInvoker(request *model.CheckEdgeSiteResourcesRequest) *CheckEdgeSiteResourcesInvoker {
	requestDef := GenReqDefForCheckEdgeSiteResources()
	return &CheckEdgeSiteResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSite 删除站点
//
// 用于删除站点的接口。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteSite(request *model.DeleteSiteRequest) (*model.DeleteSiteResponse, error) {
	requestDef := GenReqDefForDeleteSite()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSiteResponse), nil
	}
}

// DeleteSiteInvoker 删除站点
func (c *WorkspaceClient) DeleteSiteInvoker(request *model.DeleteSiteRequest) *DeleteSiteInvoker {
	requestDef := GenReqDefForDeleteSite()
	return &DeleteSiteInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSiteConfigs 查询站点信息
//
// 用于查询站点信息的接口。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSiteConfigs(request *model.ListSiteConfigsRequest) (*model.ListSiteConfigsResponse, error) {
	requestDef := GenReqDefForListSiteConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSiteConfigsResponse), nil
	}
}

// ListSiteConfigsInvoker 查询站点信息
func (c *WorkspaceClient) ListSiteConfigsInvoker(request *model.ListSiteConfigsRequest) *ListSiteConfigsInvoker {
	requestDef := GenReqDefForListSiteConfigs()
	return &ListSiteConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListWksEdgeSites 查询边缘小站列表
//
// 查询边缘小站列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListWksEdgeSites(request *model.ListWksEdgeSitesRequest) (*model.ListWksEdgeSitesResponse, error) {
	requestDef := GenReqDefForListWksEdgeSites()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListWksEdgeSitesResponse), nil
	}
}

// ListWksEdgeSitesInvoker 查询边缘小站列表
func (c *WorkspaceClient) ListWksEdgeSitesInvoker(request *model.ListWksEdgeSitesRequest) *ListWksEdgeSitesInvoker {
	requestDef := GenReqDefForListWksEdgeSites()
	return &ListWksEdgeSitesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetSiteAuthConfig 重置站点认证信息
//
// 重置站点认证信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ResetSiteAuthConfig(request *model.ResetSiteAuthConfigRequest) (*model.ResetSiteAuthConfigResponse, error) {
	requestDef := GenReqDefForResetSiteAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetSiteAuthConfigResponse), nil
	}
}

// ResetSiteAuthConfigInvoker 重置站点认证信息
func (c *WorkspaceClient) ResetSiteAuthConfigInvoker(request *model.ResetSiteAuthConfigRequest) *ResetSiteAuthConfigInvoker {
	requestDef := GenReqDefForResetSiteAuthConfig()
	return &ResetSiteAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateAccessMode 修改站点接入方式
//
// 用于修改站点接入方式。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateAccessMode(request *model.UpdateAccessModeRequest) (*model.UpdateAccessModeResponse, error) {
	requestDef := GenReqDefForUpdateAccessMode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateAccessModeResponse), nil
	}
}

// UpdateAccessModeInvoker 修改站点接入方式
func (c *WorkspaceClient) UpdateAccessModeInvoker(request *model.UpdateAccessModeRequest) *UpdateAccessModeInvoker {
	requestDef := GenReqDefForUpdateAccessMode()
	return &UpdateAccessModeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDcVnc 修改站点专线自助维护通道
//
// 用于更新站点属性的接口。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDcVnc(request *model.UpdateDcVncRequest) (*model.UpdateDcVncResponse, error) {
	requestDef := GenReqDefForUpdateDcVnc()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDcVncResponse), nil
	}
}

// UpdateDcVncInvoker 修改站点专线自助维护通道
func (c *WorkspaceClient) UpdateDcVncInvoker(request *model.UpdateDcVncRequest) *UpdateDcVncInvoker {
	requestDef := GenReqDefForUpdateDcVnc()
	return &UpdateDcVncInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSubnetIds 修改站点业务子网
//
// 用于修改站点业务子网。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSubnetIds(request *model.UpdateSubnetIdsRequest) (*model.UpdateSubnetIdsResponse, error) {
	requestDef := GenReqDefForUpdateSubnetIds()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSubnetIdsResponse), nil
	}
}

// UpdateSubnetIdsInvoker 修改站点业务子网
func (c *WorkspaceClient) UpdateSubnetIdsInvoker(request *model.UpdateSubnetIdsRequest) *UpdateSubnetIdsInvoker {
	requestDef := GenReqDefForUpdateSubnetIds()
	return &UpdateSubnetIdsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSkillBindings 创建技能绑定
//
// 批量绑定技能到实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateSkillBindings(request *model.CreateSkillBindingsRequest) (*model.CreateSkillBindingsResponse, error) {
	requestDef := GenReqDefForCreateSkillBindings()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSkillBindingsResponse), nil
	}
}

// CreateSkillBindingsInvoker 创建技能绑定
func (c *WorkspaceClient) CreateSkillBindingsInvoker(request *model.CreateSkillBindingsRequest) *CreateSkillBindingsInvoker {
	requestDef := GenReqDefForCreateSkillBindings()
	return &CreateSkillBindingsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSkillBindings 删除技能绑定
//
// 批量解绑技能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteSkillBindings(request *model.DeleteSkillBindingsRequest) (*model.DeleteSkillBindingsResponse, error) {
	requestDef := GenReqDefForDeleteSkillBindings()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSkillBindingsResponse), nil
	}
}

// DeleteSkillBindingsInvoker 删除技能绑定
func (c *WorkspaceClient) DeleteSkillBindingsInvoker(request *model.DeleteSkillBindingsRequest) *DeleteSkillBindingsInvoker {
	requestDef := GenReqDefForDeleteSkillBindings()
	return &DeleteSkillBindingsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListCommonSkillResources 查询公共技能绑定的资源列表
//
// 查询公共技能绑定的资源列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListCommonSkillResources(request *model.ListCommonSkillResourcesRequest) (*model.ListCommonSkillResourcesResponse, error) {
	requestDef := GenReqDefForListCommonSkillResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCommonSkillResourcesResponse), nil
	}
}

// ListCommonSkillResourcesInvoker 查询公共技能绑定的资源列表
func (c *WorkspaceClient) ListCommonSkillResourcesInvoker(request *model.ListCommonSkillResourcesRequest) *ListCommonSkillResourcesInvoker {
	requestDef := GenReqDefForListCommonSkillResources()
	return &ListCommonSkillResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceSkills 查询实例绑定的技能列表
//
// 查询实例绑定的技能列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListInstanceSkills(request *model.ListInstanceSkillsRequest) (*model.ListInstanceSkillsResponse, error) {
	requestDef := GenReqDefForListInstanceSkills()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceSkillsResponse), nil
	}
}

// ListInstanceSkillsInvoker 查询实例绑定的技能列表
func (c *WorkspaceClient) ListInstanceSkillsInvoker(request *model.ListInstanceSkillsRequest) *ListInstanceSkillsInvoker {
	requestDef := GenReqDefForListInstanceSkills()
	return &ListInstanceSkillsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSecurityPolicyControlResources 查询安全策略管控资源列表
//
// 查询安全策略管控的资源列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSecurityPolicyControlResources(request *model.ListSecurityPolicyControlResourcesRequest) (*model.ListSecurityPolicyControlResourcesResponse, error) {
	requestDef := GenReqDefForListSecurityPolicyControlResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSecurityPolicyControlResourcesResponse), nil
	}
}

// ListSecurityPolicyControlResourcesInvoker 查询安全策略管控资源列表
func (c *WorkspaceClient) ListSecurityPolicyControlResourcesInvoker(request *model.ListSecurityPolicyControlResourcesRequest) *ListSecurityPolicyControlResourcesInvoker {
	requestDef := GenReqDefForListSecurityPolicyControlResources()
	return &ListSecurityPolicyControlResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSkillResources 查询企业技能绑定的资源列表
//
// 查询企业自研技能绑定的资源列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSkillResources(request *model.ListSkillResourcesRequest) (*model.ListSkillResourcesResponse, error) {
	requestDef := GenReqDefForListSkillResources()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSkillResourcesResponse), nil
	}
}

// ListSkillResourcesInvoker 查询企业技能绑定的资源列表
func (c *WorkspaceClient) ListSkillResourcesInvoker(request *model.ListSkillResourcesRequest) *ListSkillResourcesInvoker {
	requestDef := GenReqDefForListSkillResources()
	return &ListSkillResourcesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSecurityPolicyControl 更新安全策略管控
//
// 批量更新实例的安全策略管控状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSecurityPolicyControl(request *model.UpdateSecurityPolicyControlRequest) (*model.UpdateSecurityPolicyControlResponse, error) {
	requestDef := GenReqDefForUpdateSecurityPolicyControl()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSecurityPolicyControlResponse), nil
	}
}

// UpdateSecurityPolicyControlInvoker 更新安全策略管控
func (c *WorkspaceClient) UpdateSecurityPolicyControlInvoker(request *model.UpdateSecurityPolicyControlRequest) *UpdateSecurityPolicyControlInvoker {
	requestDef := GenReqDefForUpdateSecurityPolicyControl()
	return &UpdateSecurityPolicyControlInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSkillInstallationEvents 查询技能安装事件流水
//
// 查询技能安装事件流水列表（数据源：tbl_skill_installation_event 事件流水表）。
// 一次安装/升级可能经历多次尝试（失败→重试→成功），流水表完整呈现每次操作的过程与终态。
// 支持按实例、技能、技能包（匹配 from_package_id 或 to_package_id）、操作类型、操作结果、时间范围组合过滤；
// 租户隔离通过 IAM Token 隐式实现，无需显式传 domainId。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSkillInstallationEvents(request *model.ListSkillInstallationEventsRequest) (*model.ListSkillInstallationEventsResponse, error) {
	requestDef := GenReqDefForListSkillInstallationEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSkillInstallationEventsResponse), nil
	}
}

// ListSkillInstallationEventsInvoker 查询技能安装事件流水
func (c *WorkspaceClient) ListSkillInstallationEventsInvoker(request *model.ListSkillInstallationEventsRequest) *ListSkillInstallationEventsInvoker {
	requestDef := GenReqDefForListSkillInstallationEvents()
	return &ListSkillInstallationEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSkillInstallations 查询技能安装状态
//
// 查询技能安装状态列表（数据源：tbl_skill_installation 当前状态表）。
// 支持按实例、技能、技能包、安装状态、时间范围组合过滤，所有过滤条件均可选；
// 租户隔离通过 IAM Token 隐式实现，无需显式传 domainId。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSkillInstallations(request *model.ListSkillInstallationsRequest) (*model.ListSkillInstallationsResponse, error) {
	requestDef := GenReqDefForListSkillInstallations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSkillInstallationsResponse), nil
	}
}

// ListSkillInstallationsInvoker 查询技能安装状态
func (c *WorkspaceClient) ListSkillInstallationsInvoker(request *model.ListSkillInstallationsRequest) *ListSkillInstallationsInvoker {
	requestDef := GenReqDefForListSkillInstallations()
	return &ListSkillInstallationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchListSkillPackages 批量查询技能包
//
// 根据技能ID列表批量查询当前生效的技能包信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchListSkillPackages(request *model.BatchListSkillPackagesRequest) (*model.BatchListSkillPackagesResponse, error) {
	requestDef := GenReqDefForBatchListSkillPackages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchListSkillPackagesResponse), nil
	}
}

// BatchListSkillPackagesInvoker 批量查询技能包
func (c *WorkspaceClient) BatchListSkillPackagesInvoker(request *model.BatchListSkillPackagesRequest) *BatchListSkillPackagesInvoker {
	requestDef := GenReqDefForBatchListSkillPackages()
	return &BatchListSkillPackagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDownloadUrl 生成下载地址
//
// 生成企业自研技能包的OBS预签名下载地址。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDownloadUrl(request *model.CreateDownloadUrlRequest) (*model.CreateDownloadUrlResponse, error) {
	requestDef := GenReqDefForCreateDownloadUrl()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDownloadUrlResponse), nil
	}
}

// CreateDownloadUrlInvoker 生成下载地址
func (c *WorkspaceClient) CreateDownloadUrlInvoker(request *model.CreateDownloadUrlRequest) *CreateDownloadUrlInvoker {
	requestDef := GenReqDefForCreateDownloadUrl()
	return &CreateDownloadUrlInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSkillPackage 创建技能包
//
// 为企业自研技能上传新版本技能包。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateSkillPackage(request *model.CreateSkillPackageRequest) (*model.CreateSkillPackageResponse, error) {
	requestDef := GenReqDefForCreateSkillPackage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSkillPackageResponse), nil
	}
}

// CreateSkillPackageInvoker 创建技能包
func (c *WorkspaceClient) CreateSkillPackageInvoker(request *model.CreateSkillPackageRequest) *CreateSkillPackageInvoker {
	requestDef := GenReqDefForCreateSkillPackage()
	return &CreateSkillPackageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateUploadUrls 生成上传地址
//
// 生成OBS预签名上传地址，用于企业自研技能包上传。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateUploadUrls(request *model.CreateUploadUrlsRequest) (*model.CreateUploadUrlsResponse, error) {
	requestDef := GenReqDefForCreateUploadUrls()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateUploadUrlsResponse), nil
	}
}

// CreateUploadUrlsInvoker 生成上传地址
func (c *WorkspaceClient) CreateUploadUrlsInvoker(request *model.CreateUploadUrlsRequest) *CreateUploadUrlsInvoker {
	requestDef := GenReqDefForCreateUploadUrls()
	return &CreateUploadUrlsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSkillPackage 删除技能包
//
// 删除企业自研技能的技能包。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteSkillPackage(request *model.DeleteSkillPackageRequest) (*model.DeleteSkillPackageResponse, error) {
	requestDef := GenReqDefForDeleteSkillPackage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSkillPackageResponse), nil
	}
}

// DeleteSkillPackageInvoker 删除技能包
func (c *WorkspaceClient) DeleteSkillPackageInvoker(request *model.DeleteSkillPackageRequest) *DeleteSkillPackageInvoker {
	requestDef := GenReqDefForDeleteSkillPackage()
	return &DeleteSkillPackageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandSkillPackageRegion 扩展技能包区域
//
// 为企业自研技能包扩展新的OBS区域。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExpandSkillPackageRegion(request *model.ExpandSkillPackageRegionRequest) (*model.ExpandSkillPackageRegionResponse, error) {
	requestDef := GenReqDefForExpandSkillPackageRegion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandSkillPackageRegionResponse), nil
	}
}

// ExpandSkillPackageRegionInvoker 扩展技能包区域
func (c *WorkspaceClient) ExpandSkillPackageRegionInvoker(request *model.ExpandSkillPackageRegionRequest) *ExpandSkillPackageRegionInvoker {
	requestDef := GenReqDefForExpandSkillPackageRegion()
	return &ExpandSkillPackageRegionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListCommonSkillPackages 查询公共技能包列表（只读）
//
// 企业租户查询公共技能的技能包列表（只读）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListCommonSkillPackages(request *model.ListCommonSkillPackagesRequest) (*model.ListCommonSkillPackagesResponse, error) {
	requestDef := GenReqDefForListCommonSkillPackages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCommonSkillPackagesResponse), nil
	}
}

// ListCommonSkillPackagesInvoker 查询公共技能包列表（只读）
func (c *WorkspaceClient) ListCommonSkillPackagesInvoker(request *model.ListCommonSkillPackagesRequest) *ListCommonSkillPackagesInvoker {
	requestDef := GenReqDefForListCommonSkillPackages()
	return &ListCommonSkillPackagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSkillPackages 查询技能包列表
//
// 查询企业自研技能的技能包列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSkillPackages(request *model.ListSkillPackagesRequest) (*model.ListSkillPackagesResponse, error) {
	requestDef := GenReqDefForListSkillPackages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSkillPackagesResponse), nil
	}
}

// ListSkillPackagesInvoker 查询技能包列表
func (c *WorkspaceClient) ListSkillPackagesInvoker(request *model.ListSkillPackagesRequest) *ListSkillPackagesInvoker {
	requestDef := GenReqDefForListSkillPackages()
	return &ListSkillPackagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RemoveSkillPackageRegion 移除技能包区域
//
// 批量移除企业自研技能包的OBS区域。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) RemoveSkillPackageRegion(request *model.RemoveSkillPackageRegionRequest) (*model.RemoveSkillPackageRegionResponse, error) {
	requestDef := GenReqDefForRemoveSkillPackageRegion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RemoveSkillPackageRegionResponse), nil
	}
}

// RemoveSkillPackageRegionInvoker 移除技能包区域
func (c *WorkspaceClient) RemoveSkillPackageRegionInvoker(request *model.RemoveSkillPackageRegionRequest) *RemoveSkillPackageRegionInvoker {
	requestDef := GenReqDefForRemoveSkillPackageRegion()
	return &RemoveSkillPackageRegionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowCommonSkillPackage 查询公共技能包详情（只读）
//
// 企业租户查询公共技能的技能包详情（只读）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowCommonSkillPackage(request *model.ShowCommonSkillPackageRequest) (*model.ShowCommonSkillPackageResponse, error) {
	requestDef := GenReqDefForShowCommonSkillPackage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowCommonSkillPackageResponse), nil
	}
}

// ShowCommonSkillPackageInvoker 查询公共技能包详情（只读）
func (c *WorkspaceClient) ShowCommonSkillPackageInvoker(request *model.ShowCommonSkillPackageRequest) *ShowCommonSkillPackageInvoker {
	requestDef := GenReqDefForShowCommonSkillPackage()
	return &ShowCommonSkillPackageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSkillPackage 查询技能包详情
//
// 查询企业自研技能的技能包详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowSkillPackage(request *model.ShowSkillPackageRequest) (*model.ShowSkillPackageResponse, error) {
	requestDef := GenReqDefForShowSkillPackage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSkillPackageResponse), nil
	}
}

// ShowSkillPackageInvoker 查询技能包详情
func (c *WorkspaceClient) ShowSkillPackageInvoker(request *model.ShowSkillPackageRequest) *ShowSkillPackageInvoker {
	requestDef := GenReqDefForShowSkillPackage()
	return &ShowSkillPackageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSkillPackage 更新技能包
//
// 更新企业自研技能的技能包信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSkillPackage(request *model.UpdateSkillPackageRequest) (*model.UpdateSkillPackageResponse, error) {
	requestDef := GenReqDefForUpdateSkillPackage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSkillPackageResponse), nil
	}
}

// UpdateSkillPackageInvoker 更新技能包
func (c *WorkspaceClient) UpdateSkillPackageInvoker(request *model.UpdateSkillPackageRequest) *UpdateSkillPackageInvoker {
	requestDef := GenReqDefForUpdateSkillPackage()
	return &UpdateSkillPackageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSkill 创建企业自研技能
//
// 创建企业自研技能，支持同时上传技能包。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateSkill(request *model.CreateSkillRequest) (*model.CreateSkillResponse, error) {
	requestDef := GenReqDefForCreateSkill()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSkillResponse), nil
	}
}

// CreateSkillInvoker 创建企业自研技能
func (c *WorkspaceClient) CreateSkillInvoker(request *model.CreateSkillRequest) *CreateSkillInvoker {
	requestDef := GenReqDefForCreateSkill()
	return &CreateSkillInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSkill 删除企业自研技能
//
// 删除企业自研技能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteSkill(request *model.DeleteSkillRequest) (*model.DeleteSkillResponse, error) {
	requestDef := GenReqDefForDeleteSkill()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSkillResponse), nil
	}
}

// DeleteSkillInvoker 删除企业自研技能
func (c *WorkspaceClient) DeleteSkillInvoker(request *model.DeleteSkillRequest) *DeleteSkillInvoker {
	requestDef := GenReqDefForDeleteSkill()
	return &DeleteSkillInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSkills 查询企业自研技能列表
//
// 查询企业自研技能列表，支持按分类、状态过滤。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListSkills(request *model.ListSkillsRequest) (*model.ListSkillsResponse, error) {
	requestDef := GenReqDefForListSkills()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSkillsResponse), nil
	}
}

// ListSkillsInvoker 查询企业自研技能列表
func (c *WorkspaceClient) ListSkillsInvoker(request *model.ListSkillsRequest) *ListSkillsInvoker {
	requestDef := GenReqDefForListSkills()
	return &ListSkillsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSkill 查询企业自研技能详情
//
// 查询企业自研技能详情，包含技能包摘要列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowSkill(request *model.ShowSkillRequest) (*model.ShowSkillResponse, error) {
	requestDef := GenReqDefForShowSkill()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSkillResponse), nil
	}
}

// ShowSkillInvoker 查询企业自研技能详情
func (c *WorkspaceClient) ShowSkillInvoker(request *model.ShowSkillRequest) *ShowSkillInvoker {
	requestDef := GenReqDefForShowSkill()
	return &ShowSkillInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSkill 更新企业自研技能
//
// 更新企业自研技能信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSkill(request *model.UpdateSkillRequest) (*model.UpdateSkillResponse, error) {
	requestDef := GenReqDefForUpdateSkill()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSkillResponse), nil
	}
}

// UpdateSkillInvoker 更新企业自研技能
func (c *WorkspaceClient) UpdateSkillInvoker(request *model.UpdateSkillRequest) *UpdateSkillInvoker {
	requestDef := GenReqDefForUpdateSkill()
	return &UpdateSkillInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchCreateDesktopSnapshot 批量创建快照
//
// 批量创建快照。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchCreateDesktopSnapshot(request *model.BatchCreateDesktopSnapshotRequest) (*model.BatchCreateDesktopSnapshotResponse, error) {
	requestDef := GenReqDefForBatchCreateDesktopSnapshot()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchCreateDesktopSnapshotResponse), nil
	}
}

// BatchCreateDesktopSnapshotInvoker 批量创建快照
func (c *WorkspaceClient) BatchCreateDesktopSnapshotInvoker(request *model.BatchCreateDesktopSnapshotRequest) *BatchCreateDesktopSnapshotInvoker {
	requestDef := GenReqDefForBatchCreateDesktopSnapshot()
	return &BatchCreateDesktopSnapshotInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteDesktopSnapshot 批量删除快照
//
// 批量删除快照。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteDesktopSnapshot(request *model.BatchDeleteDesktopSnapshotRequest) (*model.BatchDeleteDesktopSnapshotResponse, error) {
	requestDef := GenReqDefForBatchDeleteDesktopSnapshot()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteDesktopSnapshotResponse), nil
	}
}

// BatchDeleteDesktopSnapshotInvoker 批量删除快照
func (c *WorkspaceClient) BatchDeleteDesktopSnapshotInvoker(request *model.BatchDeleteDesktopSnapshotRequest) *BatchDeleteDesktopSnapshotInvoker {
	requestDef := GenReqDefForBatchDeleteDesktopSnapshot()
	return &BatchDeleteDesktopSnapshotInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRestoreDesktopSnapshot 批量恢复快照
//
// 批量恢快照。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchRestoreDesktopSnapshot(request *model.BatchRestoreDesktopSnapshotRequest) (*model.BatchRestoreDesktopSnapshotResponse, error) {
	requestDef := GenReqDefForBatchRestoreDesktopSnapshot()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRestoreDesktopSnapshotResponse), nil
	}
}

// BatchRestoreDesktopSnapshotInvoker 批量恢复快照
func (c *WorkspaceClient) BatchRestoreDesktopSnapshotInvoker(request *model.BatchRestoreDesktopSnapshotRequest) *BatchRestoreDesktopSnapshotInvoker {
	requestDef := GenReqDefForBatchRestoreDesktopSnapshot()
	return &BatchRestoreDesktopSnapshotInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopSnapshot 查询快照列表
//
// 查询快照列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopSnapshot(request *model.ListDesktopSnapshotRequest) (*model.ListDesktopSnapshotResponse, error) {
	requestDef := GenReqDefForListDesktopSnapshot()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopSnapshotResponse), nil
	}
}

// ListDesktopSnapshotInvoker 查询快照列表
func (c *WorkspaceClient) ListDesktopSnapshotInvoker(request *model.ListDesktopSnapshotRequest) *ListDesktopSnapshotInvoker {
	requestDef := GenReqDefForListDesktopSnapshot()
	return &ListDesktopSnapshotInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSpeedLimitQuotas 查询限速配额
//
// 查询租户的限速配额信息，支持按站点过滤。未配置的站点返回默认值100MB/s。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowSpeedLimitQuotas(request *model.ShowSpeedLimitQuotasRequest) (*model.ShowSpeedLimitQuotasResponse, error) {
	requestDef := GenReqDefForShowSpeedLimitQuotas()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSpeedLimitQuotasResponse), nil
	}
}

// ShowSpeedLimitQuotasInvoker 查询限速配额
func (c *WorkspaceClient) ShowSpeedLimitQuotasInvoker(request *model.ShowSpeedLimitQuotasRequest) *ShowSpeedLimitQuotasInvoker {
	requestDef := GenReqDefForShowSpeedLimitQuotas()
	return &ShowSpeedLimitQuotasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSpeedLimitQuotas 更新限速配额
//
// 更新租户的限速配额信息，支持批量upsert操作。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateSpeedLimitQuotas(request *model.UpdateSpeedLimitQuotasRequest) (*model.UpdateSpeedLimitQuotasResponse, error) {
	requestDef := GenReqDefForUpdateSpeedLimitQuotas()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSpeedLimitQuotasResponse), nil
	}
}

// UpdateSpeedLimitQuotasInvoker 更新限速配额
func (c *WorkspaceClient) UpdateSpeedLimitQuotasInvoker(request *model.UpdateSpeedLimitQuotasRequest) *UpdateSpeedLimitQuotasInvoker {
	requestDef := GenReqDefForUpdateSpeedLimitQuotas()
	return &UpdateSpeedLimitQuotasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddMetricNotifyRule 新增通知规则
//
// 新增对应指标的通知规则;对应指标满足相应的规则条件时发送通知
// 同一指标的规则不允许重复;
// 统计指标名称，目前仅支持固定值：desktop_idle_duration
//   * &#x60;desktop_idle_duration&#x60; -  桌面空闲时长, 仅允许设置 &#39;&gt;&#x3D;&#39; 阈值
// 注：需先为云服务添加委托授权，否则无法正常发送通知到SMN
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddMetricNotifyRule(request *model.AddMetricNotifyRuleRequest) (*model.AddMetricNotifyRuleResponse, error) {
	requestDef := GenReqDefForAddMetricNotifyRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddMetricNotifyRuleResponse), nil
	}
}

// AddMetricNotifyRuleInvoker 新增通知规则
func (c *WorkspaceClient) AddMetricNotifyRuleInvoker(request *model.AddMetricNotifyRuleRequest) *AddMetricNotifyRuleInvoker {
	requestDef := GenReqDefForAddMetricNotifyRule()
	return &AddMetricNotifyRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteMetricNotifyRule 删除通知规则
//
// 删除对应指标的通知规则;对应指标满足相应的规则条件时发送通知
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteMetricNotifyRule(request *model.DeleteMetricNotifyRuleRequest) (*model.DeleteMetricNotifyRuleResponse, error) {
	requestDef := GenReqDefForDeleteMetricNotifyRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteMetricNotifyRuleResponse), nil
	}
}

// DeleteMetricNotifyRuleInvoker 删除通知规则
func (c *WorkspaceClient) DeleteMetricNotifyRuleInvoker(request *model.DeleteMetricNotifyRuleRequest) *DeleteMetricNotifyRuleInvoker {
	requestDef := GenReqDefForDeleteMetricNotifyRule()
	return &DeleteMetricNotifyRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportAppUserAccessData 导出云应用接入统计数据
//
// 创建云应用接入统计导出任务，仅能导出最近30天的数据。创建后根据taskId调用ListExportTasks查询任务状态，调用DownloadExportFile下载导出文件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportAppUserAccessData(request *model.ExportAppUserAccessDataRequest) (*model.ExportAppUserAccessDataResponse, error) {
	requestDef := GenReqDefForExportAppUserAccessData()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportAppUserAccessDataResponse), nil
	}
}

// ExportAppUserAccessDataInvoker 导出云应用接入统计数据
func (c *WorkspaceClient) ExportAppUserAccessDataInvoker(request *model.ExportAppUserAccessDataRequest) *ExportAppUserAccessDataInvoker {
	requestDef := GenReqDefForExportAppUserAccessData()
	return &ExportAppUserAccessDataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAppUserAccessData 查询云应用接入统计数据
//
// 查询云应用接入统计数据，一次最多查询30天，支持最近30天的数据查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListAppUserAccessData(request *model.ListAppUserAccessDataRequest) (*model.ListAppUserAccessDataResponse, error) {
	requestDef := GenReqDefForListAppUserAccessData()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAppUserAccessDataResponse), nil
	}
}

// ListAppUserAccessDataInvoker 查询云应用接入统计数据
func (c *WorkspaceClient) ListAppUserAccessDataInvoker(request *model.ListAppUserAccessDataRequest) *ListAppUserAccessDataInvoker {
	requestDef := GenReqDefForListAppUserAccessData()
	return &ListAppUserAccessDataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopUsageMetric 查询桌面使用情况统计数据
//
// 查询桌面使用统计信息;
// 云服务每天凌晨02:00进行聚合运算前一天00:00:00~23:59:59的使用时长,并将周期范围内的数据聚合到周期边界上
// 跨天的记录会按照统计周期进行计算
// 假设一天内桌面登录多次，09:00~12:00,13:00~21:00,22:00~01:00(次日):
// 则当天的累计使用时长数据会被汇聚到23:59:59这个点;总使用时长为 3hours(09:00~12:00)+8hours(13:00~21:00)+2hours(22:00~00:00)
// 仅能查询最近180天已进行汇聚计算的数据
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopUsageMetric(request *model.ListDesktopUsageMetricRequest) (*model.ListDesktopUsageMetricResponse, error) {
	requestDef := GenReqDefForListDesktopUsageMetric()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopUsageMetricResponse), nil
	}
}

// ListDesktopUsageMetricInvoker 查询桌面使用情况统计数据
func (c *WorkspaceClient) ListDesktopUsageMetricInvoker(request *model.ListDesktopUsageMetricRequest) *ListDesktopUsageMetricInvoker {
	requestDef := GenReqDefForListDesktopUsageMetric()
	return &ListDesktopUsageMetricInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDesktopsStatistics 桌面统计
//
// 统计租户下的普通桌面、桌面池状态，默认仅统计总数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListDesktopsStatistics(request *model.ListDesktopsStatisticsRequest) (*model.ListDesktopsStatisticsResponse, error) {
	requestDef := GenReqDefForListDesktopsStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDesktopsStatisticsResponse), nil
	}
}

// ListDesktopsStatisticsInvoker 桌面统计
func (c *WorkspaceClient) ListDesktopsStatisticsInvoker(request *model.ListDesktopsStatisticsRequest) *ListDesktopsStatisticsInvoker {
	requestDef := GenReqDefForListDesktopsStatistics()
	return &ListDesktopsStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListLoginState 登录状态统计
//
// 查询租户桌面登录状态统计。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListLoginState(request *model.ListLoginStateRequest) (*model.ListLoginStateResponse, error) {
	requestDef := GenReqDefForListLoginState()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListLoginStateResponse), nil
	}
}

// ListLoginStateInvoker 登录状态统计
func (c *WorkspaceClient) ListLoginStateInvoker(request *model.ListLoginStateRequest) *ListLoginStateInvoker {
	requestDef := GenReqDefForListLoginState()
	return &ListLoginStateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMetricNotifyRecord 查询对应指标维度是否存在满足通知规则的记录
//
// 查询对应指标维度是否存在满足通知规则的记录;
// 查询结果仅表示满足相应指标维度下对应通知规则可产生的通知记录
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListMetricNotifyRecord(request *model.ListMetricNotifyRecordRequest) (*model.ListMetricNotifyRecordResponse, error) {
	requestDef := GenReqDefForListMetricNotifyRecord()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMetricNotifyRecordResponse), nil
	}
}

// ListMetricNotifyRecordInvoker 查询对应指标维度是否存在满足通知规则的记录
func (c *WorkspaceClient) ListMetricNotifyRecordInvoker(request *model.ListMetricNotifyRecordRequest) *ListMetricNotifyRecordInvoker {
	requestDef := GenReqDefForListMetricNotifyRecord()
	return &ListMetricNotifyRecordInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMetricNotifyRule 查询通知规则
//
// 查询对应指标的通知规则;。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListMetricNotifyRule(request *model.ListMetricNotifyRuleRequest) (*model.ListMetricNotifyRuleResponse, error) {
	requestDef := GenReqDefForListMetricNotifyRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMetricNotifyRuleResponse), nil
	}
}

// ListMetricNotifyRuleInvoker 查询通知规则
func (c *WorkspaceClient) ListMetricNotifyRuleInvoker(request *model.ListMetricNotifyRuleRequest) *ListMetricNotifyRuleInvoker {
	requestDef := GenReqDefForListMetricNotifyRule()
	return &ListMetricNotifyRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMetrics 查询指标
//
// 查询指标。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListMetrics(request *model.ListMetricsRequest) (*model.ListMetricsResponse, error) {
	requestDef := GenReqDefForListMetrics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMetricsResponse), nil
	}
}

// ListMetricsInvoker 查询指标
func (c *WorkspaceClient) ListMetricsInvoker(request *model.ListMetricsRequest) *ListMetricsInvoker {
	requestDef := GenReqDefForListMetrics()
	return &ListMetricsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMetricsTrend 查询指标趋势
//
// 查询指标趋势。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListMetricsTrend(request *model.ListMetricsTrendRequest) (*model.ListMetricsTrendResponse, error) {
	requestDef := GenReqDefForListMetricsTrend()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMetricsTrendResponse), nil
	}
}

// ListMetricsTrendInvoker 查询指标趋势
func (c *WorkspaceClient) ListMetricsTrendInvoker(request *model.ListMetricsTrendRequest) *ListMetricsTrendInvoker {
	requestDef := GenReqDefForListMetricsTrend()
	return &ListMetricsTrendInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRunState 运行状态统计
//
// 租户桌面运行状态统计。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListRunState(request *model.ListRunStateRequest) (*model.ListRunStateResponse, error) {
	requestDef := GenReqDefForListRunState()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRunStateResponse), nil
	}
}

// ListRunStateInvoker 运行状态统计
func (c *WorkspaceClient) ListRunStateInvoker(request *model.ListRunStateRequest) *ListRunStateInvoker {
	requestDef := GenReqDefForListRunState()
	return &ListRunStateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUnusedDesktops 查询在指定时间段未使用的桌面
//
// 查询在指定时间段未使用的桌面。已废弃，不推荐使用。统计数据推荐使用[查询桌面使用情况统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api&#x3D;ListDesktopUsageMetric)和[查询用户使用统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api&#x3D;ListUserUsageMetric)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUnusedDesktops(request *model.ListUnusedDesktopsRequest) (*model.ListUnusedDesktopsResponse, error) {
	requestDef := GenReqDefForListUnusedDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUnusedDesktopsResponse), nil
	}
}

// ListUnusedDesktopsInvoker 查询在指定时间段未使用的桌面
func (c *WorkspaceClient) ListUnusedDesktopsInvoker(request *model.ListUnusedDesktopsRequest) *ListUnusedDesktopsInvoker {
	requestDef := GenReqDefForListUnusedDesktops()
	return &ListUnusedDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUsedDesktopInfo 查询使用桌面的时长
//
// 查询使用桌面的时长。已废弃，不推荐使用。统计数据推荐使用[查询桌面使用情况统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api&#x3D;ListDesktopUsageMetric)和[查询用户使用统计数据接口](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api&#x3D;ListUserUsageMetric)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUsedDesktopInfo(request *model.ListUsedDesktopInfoRequest) (*model.ListUsedDesktopInfoResponse, error) {
	requestDef := GenReqDefForListUsedDesktopInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUsedDesktopInfoResponse), nil
	}
}

// ListUsedDesktopInfoInvoker 查询使用桌面的时长
func (c *WorkspaceClient) ListUsedDesktopInfoInvoker(request *model.ListUsedDesktopInfoRequest) *ListUsedDesktopInfoInvoker {
	requestDef := GenReqDefForListUsedDesktopInfo()
	return &ListUsedDesktopInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUserUsageMetric 查询用户使用统计数据
//
// 查询用户使用统计信息;
// 最多查询30天内的数据;
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUserUsageMetric(request *model.ListUserUsageMetricRequest) (*model.ListUserUsageMetricResponse, error) {
	requestDef := GenReqDefForListUserUsageMetric()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUserUsageMetricResponse), nil
	}
}

// ListUserUsageMetricInvoker 查询用户使用统计数据
func (c *WorkspaceClient) ListUserUsageMetricInvoker(request *model.ListUserUsageMetricRequest) *ListUserUsageMetricInvoker {
	requestDef := GenReqDefForListUserUsageMetric()
	return &ListUserUsageMetricInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowGrowthRate 查询指标环比值
//
// 查询指标环比值。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowGrowthRate(request *model.ShowGrowthRateRequest) (*model.ShowGrowthRateResponse, error) {
	requestDef := GenReqDefForShowGrowthRate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowGrowthRateResponse), nil
	}
}

// ShowGrowthRateInvoker 查询指标环比值
func (c *WorkspaceClient) ShowGrowthRateInvoker(request *model.ShowGrowthRateRequest) *ShowGrowthRateInvoker {
	requestDef := GenReqDefForShowGrowthRate()
	return &ShowGrowthRateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowUserAccessStages 查询接入云桌面或云应用各阶段时长数据
//
// 查询接入云桌面或云应用各阶段时长数据。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowUserAccessStages(request *model.ShowUserAccessStagesRequest) (*model.ShowUserAccessStagesResponse, error) {
	requestDef := GenReqDefForShowUserAccessStages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowUserAccessStagesResponse), nil
	}
}

// ShowUserAccessStagesInvoker 查询接入云桌面或云应用各阶段时长数据
func (c *WorkspaceClient) ShowUserAccessStagesInvoker(request *model.ShowUserAccessStagesRequest) *ShowUserAccessStagesInvoker {
	requestDef := GenReqDefForShowUserAccessStages()
	return &ShowUserAccessStagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateMetricNotifyRule 更新通知规则
//
// 更新对应指标的通知规则;对应指标满足相应的规则条件时发送通知。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateMetricNotifyRule(request *model.UpdateMetricNotifyRuleRequest) (*model.UpdateMetricNotifyRuleResponse, error) {
	requestDef := GenReqDefForUpdateMetricNotifyRule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateMetricNotifyRuleResponse), nil
	}
}

// UpdateMetricNotifyRuleInvoker 更新通知规则
func (c *WorkspaceClient) UpdateMetricNotifyRuleInvoker(request *model.UpdateMetricNotifyRuleRequest) *UpdateMetricNotifyRuleInvoker {
	requestDef := GenReqDefForUpdateMetricNotifyRule()
	return &UpdateMetricNotifyRuleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportDesktopUsageMetricNew 导出桌面使用统计数据
//
// 导出桌面使用统计信息;
// 云服务每天凌晨02:00进行聚合运算前一天00:00:00~23:59:59的使用时长,并将周期范围内的数据聚合到周期边界上
// 跨天的记录会按照统计周期进行计算
// 假设一天内桌面登录多次，09:00~12:00,13:00~21:00,22:00~01:00(次日):
// 则当天的累计使用时长数据会被汇聚到23:59:59这个点;总使用时长为 3hours(09:00~12:00)+8hours(13:00~21:00)+2hours(22:00~00:00)
// 仅能导出最近180天已进行汇聚计算的数据
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportDesktopUsageMetricNew(request *model.ExportDesktopUsageMetricNewRequest) (*model.ExportDesktopUsageMetricNewResponse, error) {
	requestDef := GenReqDefForExportDesktopUsageMetricNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportDesktopUsageMetricNewResponse), nil
	}
}

// ExportDesktopUsageMetricNewInvoker 导出桌面使用统计数据
func (c *WorkspaceClient) ExportDesktopUsageMetricNewInvoker(request *model.ExportDesktopUsageMetricNewRequest) *ExportDesktopUsageMetricNewInvoker {
	requestDef := GenReqDefForExportDesktopUsageMetricNew()
	return &ExportDesktopUsageMetricNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserUsageMetricNew 导出用户使用统计数据
//
// 导出用户使用统计信息;
// 最多导出30天内的数据;
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserUsageMetricNew(request *model.ExportUserUsageMetricNewRequest) (*model.ExportUserUsageMetricNewResponse, error) {
	requestDef := GenReqDefForExportUserUsageMetricNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserUsageMetricNewResponse), nil
	}
}

// ExportUserUsageMetricNewInvoker 导出用户使用统计数据
func (c *WorkspaceClient) ExportUserUsageMetricNewInvoker(request *model.ExportUserUsageMetricNewRequest) *ExportUserUsageMetricNewInvoker {
	requestDef := GenReqDefForExportUserUsageMetricNew()
	return &ExportUserUsageMetricNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAvailableIp 根据子网id查询该子网下可用的ip
//
// 根据子网id查询该子网下可用的ip。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowAvailableIp(request *model.ShowAvailableIpRequest) (*model.ShowAvailableIpResponse, error) {
	requestDef := GenReqDefForShowAvailableIp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAvailableIpResponse), nil
	}
}

// ShowAvailableIpInvoker 根据子网id查询该子网下可用的ip
func (c *WorkspaceClient) ShowAvailableIpInvoker(request *model.ShowAvailableIpRequest) *ShowAvailableIpInvoker {
	requestDef := GenReqDefForShowAvailableIp()
	return &ShowAvailableIpInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTenantConfigs 查询租户个性配置列表
//
// 查询租户个性配置列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTenantConfigs(request *model.ListTenantConfigsRequest) (*model.ListTenantConfigsResponse, error) {
	requestDef := GenReqDefForListTenantConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTenantConfigsResponse), nil
	}
}

// ListTenantConfigsInvoker 查询租户个性配置列表
func (c *WorkspaceClient) ListTenantConfigsInvoker(request *model.ListTenantConfigsRequest) *ListTenantConfigsInvoker {
	requestDef := GenReqDefForListTenantConfigs()
	return &ListTenantConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTenantConfig 修改租户个性配置
//
// 租户个性配置修改。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateTenantConfig(request *model.UpdateTenantConfigRequest) (*model.UpdateTenantConfigResponse, error) {
	requestDef := GenReqDefForUpdateTenantConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTenantConfigResponse), nil
	}
}

// UpdateTenantConfigInvoker 修改租户个性配置
func (c *WorkspaceClient) UpdateTenantConfigInvoker(request *model.UpdateTenantConfigRequest) *UpdateTenantConfigInvoker {
	requestDef := GenReqDefForUpdateTenantConfig()
	return &UpdateTenantConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportClientVersionUsers 导出客户端版本用户列表
//
// 创建客户端版本用户列表导出任务。创建后根据taskId调用ListExportTasks查询任务状态，调用DownloadExportFile下载导出文件。数据来源于离线统计表，每小时刷新一次。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportClientVersionUsers(request *model.ExportClientVersionUsersRequest) (*model.ExportClientVersionUsersResponse, error) {
	requestDef := GenReqDefForExportClientVersionUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportClientVersionUsersResponse), nil
	}
}

// ExportClientVersionUsersInvoker 导出客户端版本用户列表
func (c *WorkspaceClient) ExportClientVersionUsersInvoker(request *model.ExportClientVersionUsersRequest) *ExportClientVersionUsersInvoker {
	requestDef := GenReqDefForExportClientVersionUsers()
	return &ExportClientVersionUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClientVersionStatistics 查询客户端版本用户统计
//
// 根据租户ID和客户端版本号列表，统计每个版本号下的用户数量。数据来源于离线统计表，每小时刷新一次。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListClientVersionStatistics(request *model.ListClientVersionStatisticsRequest) (*model.ListClientVersionStatisticsResponse, error) {
	requestDef := GenReqDefForListClientVersionStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClientVersionStatisticsResponse), nil
	}
}

// ListClientVersionStatisticsInvoker 查询客户端版本用户统计
func (c *WorkspaceClient) ListClientVersionStatisticsInvoker(request *model.ListClientVersionStatisticsRequest) *ListClientVersionStatisticsInvoker {
	requestDef := GenReqDefForListClientVersionStatistics()
	return &ListClientVersionStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClientVersionUsers 查询客户端版本用户列表
//
// 根据租户ID、客户端版本号和操作系统类型，分页查询使用该版本的用户列表，支持用户名模糊筛选。数据来源于离线统计表，每小时刷新一次。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListClientVersionUsers(request *model.ListClientVersionUsersRequest) (*model.ListClientVersionUsersResponse, error) {
	requestDef := GenReqDefForListClientVersionUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClientVersionUsersResponse), nil
	}
}

// ListClientVersionUsersInvoker 查询客户端版本用户列表
func (c *WorkspaceClient) ListClientVersionUsersInvoker(request *model.ListClientVersionUsersRequest) *ListClientVersionUsersInvoker {
	requestDef := GenReqDefForListClientVersionUsers()
	return &ListClientVersionUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateTenantUpgradeStrategy 创建升级策略
//
// 创建升级策略，同时支持关联应用对象。
// - 策略名称在当前项目下唯一
// - 创建后默认按优先级参与升级匹配
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateTenantUpgradeStrategy(request *model.CreateTenantUpgradeStrategyRequest) (*model.CreateTenantUpgradeStrategyResponse, error) {
	requestDef := GenReqDefForCreateTenantUpgradeStrategy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateTenantUpgradeStrategyResponse), nil
	}
}

// CreateTenantUpgradeStrategyInvoker 创建升级策略
func (c *WorkspaceClient) CreateTenantUpgradeStrategyInvoker(request *model.CreateTenantUpgradeStrategyRequest) *CreateTenantUpgradeStrategyInvoker {
	requestDef := GenReqDefForCreateTenantUpgradeStrategy()
	return &CreateTenantUpgradeStrategyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteTenantUpgradeStrategy 批量删除升级策略
//
// 批量删除升级策略。
// - 同时删除策略关联的应用对象信息
// - 删除后不可恢复
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteTenantUpgradeStrategy(request *model.DeleteTenantUpgradeStrategyRequest) (*model.DeleteTenantUpgradeStrategyResponse, error) {
	requestDef := GenReqDefForDeleteTenantUpgradeStrategy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteTenantUpgradeStrategyResponse), nil
	}
}

// DeleteTenantUpgradeStrategyInvoker 批量删除升级策略
func (c *WorkspaceClient) DeleteTenantUpgradeStrategyInvoker(request *model.DeleteTenantUpgradeStrategyRequest) *DeleteTenantUpgradeStrategyInvoker {
	requestDef := GenReqDefForDeleteTenantUpgradeStrategy()
	return &DeleteTenantUpgradeStrategyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportTenantUpgradeStrategies 导出升级策略列表
//
// 异步导出升级策略数据。
// - 支持按策略名称、策略类型、是否强制升级、启用状态条件筛选
// - 返回导出任务ID，通过任务ID查询导出结果
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportTenantUpgradeStrategies(request *model.ExportTenantUpgradeStrategiesRequest) (*model.ExportTenantUpgradeStrategiesResponse, error) {
	requestDef := GenReqDefForExportTenantUpgradeStrategies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportTenantUpgradeStrategiesResponse), nil
	}
}

// ExportTenantUpgradeStrategiesInvoker 导出升级策略列表
func (c *WorkspaceClient) ExportTenantUpgradeStrategiesInvoker(request *model.ExportTenantUpgradeStrategiesRequest) *ExportTenantUpgradeStrategiesInvoker {
	requestDef := GenReqDefForExportTenantUpgradeStrategies()
	return &ExportTenantUpgradeStrategiesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListApplyObjects 查询升级策略应用对象列表
//
// 分页查询指定策略下的应用对象列表。
// - 支持按应用对象名称模糊匹配
// - 按策略ID精确匹配
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListApplyObjects(request *model.ListApplyObjectsRequest) (*model.ListApplyObjectsResponse, error) {
	requestDef := GenReqDefForListApplyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListApplyObjectsResponse), nil
	}
}

// ListApplyObjectsInvoker 查询升级策略应用对象列表
func (c *WorkspaceClient) ListApplyObjectsInvoker(request *model.ListApplyObjectsRequest) *ListApplyObjectsInvoker {
	requestDef := GenReqDefForListApplyObjects()
	return &ListApplyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTenantUpgradeStrategies 查询升级策略列表
//
// 分页查询升级策略列表。
// - 支持按策略名称（模糊/精确）、策略类型、是否强制升级、启用状态、优先级条件查询
// - 默认按优先级升序排序
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTenantUpgradeStrategies(request *model.ListTenantUpgradeStrategiesRequest) (*model.ListTenantUpgradeStrategiesResponse, error) {
	requestDef := GenReqDefForListTenantUpgradeStrategies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTenantUpgradeStrategiesResponse), nil
	}
}

// ListTenantUpgradeStrategiesInvoker 查询升级策略列表
func (c *WorkspaceClient) ListTenantUpgradeStrategiesInvoker(request *model.ListTenantUpgradeStrategiesRequest) *ListTenantUpgradeStrategiesInvoker {
	requestDef := GenReqDefForListTenantUpgradeStrategies()
	return &ListTenantUpgradeStrategiesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateStrategyApplyObjects 批量更新升级策略应用对象
//
// 批量操作指定策略关联的应用对象。
// - 支持批量删除和批量新增两种操作类型
// - operate_type为1时执行批量删除，operate_type为2时执行批量新增
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateStrategyApplyObjects(request *model.UpdateStrategyApplyObjectsRequest) (*model.UpdateStrategyApplyObjectsResponse, error) {
	requestDef := GenReqDefForUpdateStrategyApplyObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateStrategyApplyObjectsResponse), nil
	}
}

// UpdateStrategyApplyObjectsInvoker 批量更新升级策略应用对象
func (c *WorkspaceClient) UpdateStrategyApplyObjectsInvoker(request *model.UpdateStrategyApplyObjectsRequest) *UpdateStrategyApplyObjectsInvoker {
	requestDef := GenReqDefForUpdateStrategyApplyObjects()
	return &UpdateStrategyApplyObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTenantUpgradeStrategy 修改升级策略
//
// 修改升级策略，同时支持更新关联的应用对象信息。
// - 仅传入的字段会被更新，未传入的字段保持不变
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateTenantUpgradeStrategy(request *model.UpdateTenantUpgradeStrategyRequest) (*model.UpdateTenantUpgradeStrategyResponse, error) {
	requestDef := GenReqDefForUpdateTenantUpgradeStrategy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTenantUpgradeStrategyResponse), nil
	}
}

// UpdateTenantUpgradeStrategyInvoker 修改升级策略
func (c *WorkspaceClient) UpdateTenantUpgradeStrategyInvoker(request *model.UpdateTenantUpgradeStrategyRequest) *UpdateTenantUpgradeStrategyInvoker {
	requestDef := GenReqDefForUpdateTenantUpgradeStrategy()
	return &UpdateTenantUpgradeStrategyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTenantVersionConfig 查询版本列表
//
// 查询版本列表，支持按版本类型、版本号、操作系统类型、发布时间段、版本状态、版本说明条件查询。版本说明模糊查询会同时搜索SRE配置的版本说明和租户自定义的版本说明。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTenantVersionConfig(request *model.ListTenantVersionConfigRequest) (*model.ListTenantVersionConfigResponse, error) {
	requestDef := GenReqDefForListTenantVersionConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTenantVersionConfigResponse), nil
	}
}

// ListTenantVersionConfigInvoker 查询版本列表
func (c *WorkspaceClient) ListTenantVersionConfigInvoker(request *model.ListTenantVersionConfigRequest) *ListTenantVersionConfigInvoker {
	requestDef := GenReqDefForListTenantVersionConfig()
	return &ListTenantVersionConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTenantVersionConfig 查询版本详情
//
// 查询版本详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowTenantVersionConfig(request *model.ShowTenantVersionConfigRequest) (*model.ShowTenantVersionConfigResponse, error) {
	requestDef := GenReqDefForShowTenantVersionConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTenantVersionConfigResponse), nil
	}
}

// ShowTenantVersionConfigInvoker 查询版本详情
func (c *WorkspaceClient) ShowTenantVersionConfigInvoker(request *model.ShowTenantVersionConfigRequest) *ShowTenantVersionConfigInvoker {
	requestDef := GenReqDefForShowTenantVersionConfig()
	return &ShowTenantVersionConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateCustomVersionConfig 自定义版本配置
//
// 自定义版本配置（租户自定义客户端版本的描述和下载地址）
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateCustomVersionConfig(request *model.UpdateCustomVersionConfigRequest) (*model.UpdateCustomVersionConfigResponse, error) {
	requestDef := GenReqDefForUpdateCustomVersionConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateCustomVersionConfigResponse), nil
	}
}

// UpdateCustomVersionConfigInvoker 自定义版本配置
func (c *WorkspaceClient) UpdateCustomVersionConfigInvoker(request *model.UpdateCustomVersionConfigRequest) *UpdateCustomVersionConfigInvoker {
	requestDef := GenReqDefForUpdateCustomVersionConfig()
	return &UpdateCustomVersionConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateTerminalsBindingDesktops 增加终端与桌面绑定配置
//
// 增加终端与桌面绑定配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateTerminalsBindingDesktops(request *model.CreateTerminalsBindingDesktopsRequest) (*model.CreateTerminalsBindingDesktopsResponse, error) {
	requestDef := GenReqDefForCreateTerminalsBindingDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateTerminalsBindingDesktopsResponse), nil
	}
}

// CreateTerminalsBindingDesktopsInvoker 增加终端与桌面绑定配置
func (c *WorkspaceClient) CreateTerminalsBindingDesktopsInvoker(request *model.CreateTerminalsBindingDesktopsRequest) *CreateTerminalsBindingDesktopsInvoker {
	requestDef := GenReqDefForCreateTerminalsBindingDesktops()
	return &CreateTerminalsBindingDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteTerminalsBindingDesktops 删除终端与桌面绑定配置
//
// 删除终端与桌面绑定配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteTerminalsBindingDesktops(request *model.DeleteTerminalsBindingDesktopsRequest) (*model.DeleteTerminalsBindingDesktopsResponse, error) {
	requestDef := GenReqDefForDeleteTerminalsBindingDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteTerminalsBindingDesktopsResponse), nil
	}
}

// DeleteTerminalsBindingDesktopsInvoker 删除终端与桌面绑定配置
func (c *WorkspaceClient) DeleteTerminalsBindingDesktopsInvoker(request *model.DeleteTerminalsBindingDesktopsRequest) *DeleteTerminalsBindingDesktopsInvoker {
	requestDef := GenReqDefForDeleteTerminalsBindingDesktops()
	return &DeleteTerminalsBindingDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportTerminalsBindingDesktopsTemplate 下载终端与桌面绑定模板
//
// 下载终端与桌面绑定模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportTerminalsBindingDesktopsTemplate(request *model.ExportTerminalsBindingDesktopsTemplateRequest) (*model.ExportTerminalsBindingDesktopsTemplateResponse, error) {
	requestDef := GenReqDefForExportTerminalsBindingDesktopsTemplate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportTerminalsBindingDesktopsTemplateResponse), nil
	}
}

// ExportTerminalsBindingDesktopsTemplateInvoker 下载终端与桌面绑定模板
func (c *WorkspaceClient) ExportTerminalsBindingDesktopsTemplateInvoker(request *model.ExportTerminalsBindingDesktopsTemplateRequest) *ExportTerminalsBindingDesktopsTemplateInvoker {
	requestDef := GenReqDefForExportTerminalsBindingDesktopsTemplate()
	return &ExportTerminalsBindingDesktopsTemplateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTerminalsBindingDesktops 查询终端与桌面绑定配置列表
//
// 查询终端与桌面绑定配置列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTerminalsBindingDesktops(request *model.ListTerminalsBindingDesktopsRequest) (*model.ListTerminalsBindingDesktopsResponse, error) {
	requestDef := GenReqDefForListTerminalsBindingDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTerminalsBindingDesktopsResponse), nil
	}
}

// ListTerminalsBindingDesktopsInvoker 查询终端与桌面绑定配置列表
func (c *WorkspaceClient) ListTerminalsBindingDesktopsInvoker(request *model.ListTerminalsBindingDesktopsRequest) *ListTerminalsBindingDesktopsInvoker {
	requestDef := GenReqDefForListTerminalsBindingDesktops()
	return &ListTerminalsBindingDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTerminalsBindingDesktopsConfig 查询终端与桌面绑定的开关配置信息
//
// 查询终端与桌面绑定的开关配置信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListTerminalsBindingDesktopsConfig(request *model.ListTerminalsBindingDesktopsConfigRequest) (*model.ListTerminalsBindingDesktopsConfigResponse, error) {
	requestDef := GenReqDefForListTerminalsBindingDesktopsConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTerminalsBindingDesktopsConfigResponse), nil
	}
}

// ListTerminalsBindingDesktopsConfigInvoker 查询终端与桌面绑定的开关配置信息
func (c *WorkspaceClient) ListTerminalsBindingDesktopsConfigInvoker(request *model.ListTerminalsBindingDesktopsConfigRequest) *ListTerminalsBindingDesktopsConfigInvoker {
	requestDef := GenReqDefForListTerminalsBindingDesktopsConfig()
	return &ListTerminalsBindingDesktopsConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTerminalsBindingDesktops 修改终端与桌面绑定配置
//
// 修改终端与桌面绑定配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateTerminalsBindingDesktops(request *model.UpdateTerminalsBindingDesktopsRequest) (*model.UpdateTerminalsBindingDesktopsResponse, error) {
	requestDef := GenReqDefForUpdateTerminalsBindingDesktops()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTerminalsBindingDesktopsResponse), nil
	}
}

// UpdateTerminalsBindingDesktopsInvoker 修改终端与桌面绑定配置
func (c *WorkspaceClient) UpdateTerminalsBindingDesktopsInvoker(request *model.UpdateTerminalsBindingDesktopsRequest) *UpdateTerminalsBindingDesktopsInvoker {
	requestDef := GenReqDefForUpdateTerminalsBindingDesktops()
	return &UpdateTerminalsBindingDesktopsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTerminalsBindingDesktopsConfig 设置终端与桌面绑定的开关配置
//
// 设置终端与桌面绑定的开关配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateTerminalsBindingDesktopsConfig(request *model.UpdateTerminalsBindingDesktopsConfigRequest) (*model.UpdateTerminalsBindingDesktopsConfigResponse, error) {
	requestDef := GenReqDefForUpdateTerminalsBindingDesktopsConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTerminalsBindingDesktopsConfigResponse), nil
	}
}

// UpdateTerminalsBindingDesktopsConfigInvoker 设置终端与桌面绑定的开关配置
func (c *WorkspaceClient) UpdateTerminalsBindingDesktopsConfigInvoker(request *model.UpdateTerminalsBindingDesktopsConfigRequest) *UpdateTerminalsBindingDesktopsConfigInvoker {
	requestDef := GenReqDefForUpdateTerminalsBindingDesktopsConfig()
	return &UpdateTerminalsBindingDesktopsConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportTerminalsBindingDesktopsInfoNew 导出终端与桌面绑定配置excel
//
// 导出终端与桌面绑定配置excel。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportTerminalsBindingDesktopsInfoNew(request *model.ExportTerminalsBindingDesktopsInfoNewRequest) (*model.ExportTerminalsBindingDesktopsInfoNewResponse, error) {
	requestDef := GenReqDefForExportTerminalsBindingDesktopsInfoNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportTerminalsBindingDesktopsInfoNewResponse), nil
	}
}

// ExportTerminalsBindingDesktopsInfoNewInvoker 导出终端与桌面绑定配置excel
func (c *WorkspaceClient) ExportTerminalsBindingDesktopsInfoNewInvoker(request *model.ExportTerminalsBindingDesktopsInfoNewRequest) *ExportTerminalsBindingDesktopsInfoNewInvoker {
	requestDef := GenReqDefForExportTerminalsBindingDesktopsInfoNew()
	return &ExportTerminalsBindingDesktopsInfoNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteUpgradeRecordDetails 批量删除历史升级记录详情
//
// 批量删除历史升级记录详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteUpgradeRecordDetails(request *model.DeleteUpgradeRecordDetailsRequest) (*model.DeleteUpgradeRecordDetailsResponse, error) {
	requestDef := GenReqDefForDeleteUpgradeRecordDetails()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteUpgradeRecordDetailsResponse), nil
	}
}

// DeleteUpgradeRecordDetailsInvoker 批量删除历史升级记录详情
func (c *WorkspaceClient) DeleteUpgradeRecordDetailsInvoker(request *model.DeleteUpgradeRecordDetailsRequest) *DeleteUpgradeRecordDetailsInvoker {
	requestDef := GenReqDefForDeleteUpgradeRecordDetails()
	return &DeleteUpgradeRecordDetailsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchCreateUsers 批量创建用户
//
// 该接口用于批量创建用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchCreateUsers(request *model.BatchCreateUsersRequest) (*model.BatchCreateUsersResponse, error) {
	requestDef := GenReqDefForBatchCreateUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchCreateUsersResponse), nil
	}
}

// BatchCreateUsersInvoker 批量创建用户
func (c *WorkspaceClient) BatchCreateUsersInvoker(request *model.BatchCreateUsersRequest) *BatchCreateUsersInvoker {
	requestDef := GenReqDefForBatchCreateUsers()
	return &BatchCreateUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteOtpDevices 解绑OTP设备
//
// 该接口用于解绑用户的OTP设备。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteOtpDevices(request *model.BatchDeleteOtpDevicesRequest) (*model.BatchDeleteOtpDevicesResponse, error) {
	requestDef := GenReqDefForBatchDeleteOtpDevices()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteOtpDevicesResponse), nil
	}
}

// BatchDeleteOtpDevicesInvoker 解绑OTP设备
func (c *WorkspaceClient) BatchDeleteOtpDevicesInvoker(request *model.BatchDeleteOtpDevicesRequest) *BatchDeleteOtpDevicesInvoker {
	requestDef := GenReqDefForBatchDeleteOtpDevices()
	return &BatchDeleteOtpDevicesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteUser 批量删除用户
//
// 该接口用于批量删除桌面用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchDeleteUser(request *model.BatchDeleteUserRequest) (*model.BatchDeleteUserResponse, error) {
	requestDef := GenReqDefForBatchDeleteUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteUserResponse), nil
	}
}

// BatchDeleteUserInvoker 批量删除用户
func (c *WorkspaceClient) BatchDeleteUserInvoker(request *model.BatchDeleteUserRequest) *BatchDeleteUserInvoker {
	requestDef := GenReqDefForBatchDeleteUser()
	return &BatchDeleteUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeUserStatus 操作用户
//
// 该接口用于操作用户，包含三种操作：锁定、解锁和重置密码（重置密码建议使用/v2/{project_id}/users/{user_id}/random-password接口，在没有通知方式的情况下必须使用/v2/{project_id}/users/{user_id}/random-password接口）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ChangeUserStatus(request *model.ChangeUserStatusRequest) (*model.ChangeUserStatusResponse, error) {
	requestDef := GenReqDefForChangeUserStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeUserStatusResponse), nil
	}
}

// ChangeUserStatusInvoker 操作用户
func (c *WorkspaceClient) ChangeUserStatusInvoker(request *model.ChangeUserStatusRequest) *ChangeUserStatusInvoker {
	requestDef := GenReqDefForChangeUserStatus()
	return &ChangeUserStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDesktopUser 创建用户
//
// 该接口用于创建桌面用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDesktopUser(request *model.CreateDesktopUserRequest) (*model.CreateDesktopUserResponse, error) {
	requestDef := GenReqDefForCreateDesktopUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDesktopUserResponse), nil
	}
}

// CreateDesktopUserInvoker 创建用户
func (c *WorkspaceClient) CreateDesktopUserInvoker(request *model.CreateDesktopUserRequest) *CreateDesktopUserInvoker {
	requestDef := GenReqDefForCreateDesktopUser()
	return &CreateDesktopUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteUser 删除指定用户
//
// 删除指定的桌面用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteUser(request *model.DeleteUserRequest) (*model.DeleteUserResponse, error) {
	requestDef := GenReqDefForDeleteUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteUserResponse), nil
	}
}

// DeleteUserInvoker 删除指定用户
func (c *WorkspaceClient) DeleteUserInvoker(request *model.DeleteUserRequest) *DeleteUserInvoker {
	requestDef := GenReqDefForDeleteUser()
	return &DeleteUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserListTemplate 用户模板下载
//
// 该接口用于用户模板下载。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserListTemplate(request *model.ExportUserListTemplateRequest) (*model.ExportUserListTemplateResponse, error) {
	requestDef := GenReqDefForExportUserListTemplate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserListTemplateResponse), nil
	}
}

// ExportUserListTemplateInvoker 用户模板下载
func (c *WorkspaceClient) ExportUserListTemplateInvoker(request *model.ExportUserListTemplateRequest) *ExportUserListTemplateInvoker {
	requestDef := GenReqDefForExportUserListTemplate()
	return &ExportUserListTemplateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUsersTemplate 创建用户模板下载
//
// 该接口用于创建用户模板下载。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUsersTemplate(request *model.ExportUsersTemplateRequest) (*model.ExportUsersTemplateResponse, error) {
	requestDef := GenReqDefForExportUsersTemplate()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUsersTemplateResponse), nil
	}
}

// ExportUsersTemplateInvoker 创建用户模板下载
func (c *WorkspaceClient) ExportUsersTemplateInvoker(request *model.ExportUsersTemplateRequest) *ExportUsersTemplateInvoker {
	requestDef := GenReqDefForExportUsersTemplate()
	return &ExportUsersTemplateInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ImportUserList 导入用户列表
//
// 该接口用于导入用户列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ImportUserList(request *model.ImportUserListRequest) (*model.ImportUserListResponse, error) {
	requestDef := GenReqDefForImportUserList()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ImportUserListResponse), nil
	}
}

// ImportUserListInvoker 导入用户列表
func (c *WorkspaceClient) ImportUserListInvoker(request *model.ImportUserListRequest) *ImportUserListInvoker {
	requestDef := GenReqDefForImportUserList()
	return &ImportUserListInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNotificationRecords 查询通知拦截记录
//
// 查询通知拦截记录
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListNotificationRecords(request *model.ListNotificationRecordsRequest) (*model.ListNotificationRecordsResponse, error) {
	requestDef := GenReqDefForListNotificationRecords()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNotificationRecordsResponse), nil
	}
}

// ListNotificationRecordsInvoker 查询通知拦截记录
func (c *WorkspaceClient) ListNotificationRecordsInvoker(request *model.ListNotificationRecordsRequest) *ListNotificationRecordsInvoker {
	requestDef := GenReqDefForListNotificationRecords()
	return &ListNotificationRecordsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOtpDevicesByUserId 查询OTP设备
//
// 该接口用于查询相应用户下面的OTP设备。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListOtpDevicesByUserId(request *model.ListOtpDevicesByUserIdRequest) (*model.ListOtpDevicesByUserIdResponse, error) {
	requestDef := GenReqDefForListOtpDevicesByUserId()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOtpDevicesByUserIdResponse), nil
	}
}

// ListOtpDevicesByUserIdInvoker 查询OTP设备
func (c *WorkspaceClient) ListOtpDevicesByUserIdInvoker(request *model.ListOtpDevicesByUserIdRequest) *ListOtpDevicesByUserIdInvoker {
	requestDef := GenReqDefForListOtpDevicesByUserId()
	return &ListOtpDevicesByUserIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUserDetail 查询用户详情信息
//
// 该接口用于查询指定的桌面用户详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUserDetail(request *model.ListUserDetailRequest) (*model.ListUserDetailResponse, error) {
	requestDef := GenReqDefForListUserDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUserDetailResponse), nil
	}
}

// ListUserDetailInvoker 查询用户详情信息
func (c *WorkspaceClient) ListUserDetailInvoker(request *model.ListUserDetailRequest) *ListUserDetailInvoker {
	requestDef := GenReqDefForListUserDetail()
	return &ListUserDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUsers 查询用户列表
//
// 该接口用于查询桌面用户列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUsers(request *model.ListUsersRequest) (*model.ListUsersResponse, error) {
	requestDef := GenReqDefForListUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUsersResponse), nil
	}
}

// ListUsersInvoker 查询用户列表
func (c *WorkspaceClient) ListUsersInvoker(request *model.ListUsersRequest) *ListUsersInvoker {
	requestDef := GenReqDefForListUsers()
	return &ListUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetRandomPassword 给用户重置随机密码
//
// 该接口用于给用户重置一个密码。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ResetRandomPassword(request *model.ResetRandomPasswordRequest) (*model.ResetRandomPasswordResponse, error) {
	requestDef := GenReqDefForResetRandomPassword()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetRandomPasswordResponse), nil
	}
}

// ResetRandomPasswordInvoker 给用户重置随机密码
func (c *WorkspaceClient) ResetRandomPasswordInvoker(request *model.ResetRandomPasswordRequest) *ResetRandomPasswordInvoker {
	requestDef := GenReqDefForResetRandomPassword()
	return &ResetRandomPasswordInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SendEmail 重新发送邮件
//
// 该接口用于重新发送邮件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SendEmail(request *model.SendEmailRequest) (*model.SendEmailResponse, error) {
	requestDef := GenReqDefForSendEmail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SendEmailResponse), nil
	}
}

// SendEmailInvoker 重新发送邮件
func (c *WorkspaceClient) SendEmailInvoker(request *model.SendEmailRequest) *SendEmailInvoker {
	requestDef := GenReqDefForSendEmail()
	return &SendEmailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateUserInfo 修改用户信息
//
// 该接口用于修改桌面用户信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateUserInfo(request *model.UpdateUserInfoRequest) (*model.UpdateUserInfoResponse, error) {
	requestDef := GenReqDefForUpdateUserInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateUserInfoResponse), nil
	}
}

// UpdateUserInfoInvoker 修改用户信息
func (c *WorkspaceClient) UpdateUserInfoInvoker(request *model.UpdateUserInfoRequest) *UpdateUserInfoInvoker {
	requestDef := GenReqDefForUpdateUserInfo()
	return &UpdateUserInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUserEvents 查询用户事件
//
// 查询用户事件，一次最多查询30天，支持最近30天的数据查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUserEvents(request *model.ListUserEventsRequest) (*model.ListUserEventsResponse, error) {
	requestDef := GenReqDefForListUserEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUserEventsResponse), nil
	}
}

// ListUserEventsInvoker 查询用户事件
func (c *WorkspaceClient) ListUserEventsInvoker(request *model.ListUserEventsRequest) *ListUserEventsInvoker {
	requestDef := GenReqDefForListUserEvents()
	return &ListUserEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUserEventsLtsConfigurations 查询用户事件LTS配置
//
// 查询用户事件LTS配置。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListUserEventsLtsConfigurations(request *model.ListUserEventsLtsConfigurationsRequest) (*model.ListUserEventsLtsConfigurationsResponse, error) {
	requestDef := GenReqDefForListUserEventsLtsConfigurations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUserEventsLtsConfigurationsResponse), nil
	}
}

// ListUserEventsLtsConfigurationsInvoker 查询用户事件LTS配置
func (c *WorkspaceClient) ListUserEventsLtsConfigurationsInvoker(request *model.ListUserEventsLtsConfigurationsRequest) *ListUserEventsLtsConfigurationsInvoker {
	requestDef := GenReqDefForListUserEventsLtsConfigurations()
	return &ListUserEventsLtsConfigurationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetUserEventsLtsConfigurations 配置用户事件LTS
//
// 配置用户事件LTS。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SetUserEventsLtsConfigurations(request *model.SetUserEventsLtsConfigurationsRequest) (*model.SetUserEventsLtsConfigurationsResponse, error) {
	requestDef := GenReqDefForSetUserEventsLtsConfigurations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetUserEventsLtsConfigurationsResponse), nil
	}
}

// SetUserEventsLtsConfigurationsInvoker 配置用户事件LTS
func (c *WorkspaceClient) SetUserEventsLtsConfigurationsInvoker(request *model.SetUserEventsLtsConfigurationsRequest) *SetUserEventsLtsConfigurationsInvoker {
	requestDef := GenReqDefForSetUserEventsLtsConfigurations()
	return &SetUserEventsLtsConfigurationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUserGroupsNew 导出用户组
//
// 以excel文件形式导出用户组。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUserGroupsNew(request *model.ExportUserGroupsNewRequest) (*model.ExportUserGroupsNewResponse, error) {
	requestDef := GenReqDefForExportUserGroupsNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUserGroupsNewResponse), nil
	}
}

// ExportUserGroupsNewInvoker 导出用户组
func (c *WorkspaceClient) ExportUserGroupsNewInvoker(request *model.ExportUserGroupsNewRequest) *ExportUserGroupsNewInvoker {
	requestDef := GenReqDefForExportUserGroupsNew()
	return &ExportUserGroupsNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExportUsersNew 导出用户
//
// 以excel文件形式导出用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExportUsersNew(request *model.ExportUsersNewRequest) (*model.ExportUsersNewResponse, error) {
	requestDef := GenReqDefForExportUsersNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExportUsersNewResponse), nil
	}
}

// ExportUsersNewInvoker 导出用户
func (c *WorkspaceClient) ExportUsersNewInvoker(request *model.ExportUsersNewRequest) *ExportUsersNewInvoker {
	requestDef := GenReqDefForExportUsersNew()
	return &ExportUsersNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddDesktopVolumes 增加桌面磁盘
//
// 给单个桌面增加磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddDesktopVolumes(request *model.AddDesktopVolumesRequest) (*model.AddDesktopVolumesResponse, error) {
	requestDef := GenReqDefForAddDesktopVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddDesktopVolumesResponse), nil
	}
}

// AddDesktopVolumesInvoker 增加桌面磁盘
func (c *WorkspaceClient) AddDesktopVolumesInvoker(request *model.AddDesktopVolumesRequest) *AddDesktopVolumesInvoker {
	requestDef := GenReqDefForAddDesktopVolumes()
	return &AddDesktopVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AddVolumes 批量增加桌面磁盘
//
// 批量增加桌面磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) AddVolumes(request *model.AddVolumesRequest) (*model.AddVolumesResponse, error) {
	requestDef := GenReqDefForAddVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddVolumesResponse), nil
	}
}

// AddVolumesInvoker 批量增加桌面磁盘
func (c *WorkspaceClient) AddVolumesInvoker(request *model.AddVolumesRequest) *AddVolumesInvoker {
	requestDef := GenReqDefForAddVolumes()
	return &AddVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchModifyQosVolumes 批量修改磁盘QOS
//
// 批量修改磁盘QOS。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) BatchModifyQosVolumes(request *model.BatchModifyQosVolumesRequest) (*model.BatchModifyQosVolumesResponse, error) {
	requestDef := GenReqDefForBatchModifyQosVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchModifyQosVolumesResponse), nil
	}
}

// BatchModifyQosVolumesInvoker 批量修改磁盘QOS
func (c *WorkspaceClient) BatchModifyQosVolumesInvoker(request *model.BatchModifyQosVolumesRequest) *BatchModifyQosVolumesInvoker {
	requestDef := GenReqDefForBatchModifyQosVolumes()
	return &BatchModifyQosVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDesktopVolumes 删除桌面数据盘
//
// 删除桌面数据盘，删除后无法恢复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) DeleteDesktopVolumes(request *model.DeleteDesktopVolumesRequest) (*model.DeleteDesktopVolumesResponse, error) {
	requestDef := GenReqDefForDeleteDesktopVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDesktopVolumesResponse), nil
	}
}

// DeleteDesktopVolumesInvoker 删除桌面数据盘
func (c *WorkspaceClient) DeleteDesktopVolumesInvoker(request *model.DeleteDesktopVolumesRequest) *DeleteDesktopVolumesInvoker {
	requestDef := GenReqDefForDeleteDesktopVolumes()
	return &DeleteDesktopVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandDesktopVolume 扩容磁盘
//
// 扩容磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExpandDesktopVolume(request *model.ExpandDesktopVolumeRequest) (*model.ExpandDesktopVolumeResponse, error) {
	requestDef := GenReqDefForExpandDesktopVolume()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandDesktopVolumeResponse), nil
	}
}

// ExpandDesktopVolumeInvoker 扩容磁盘
func (c *WorkspaceClient) ExpandDesktopVolumeInvoker(request *model.ExpandDesktopVolumeRequest) *ExpandDesktopVolumeInvoker {
	requestDef := GenReqDefForExpandDesktopVolume()
	return &ExpandDesktopVolumeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandVolumes 扩容桌面磁盘
//
// 扩容桌面磁盘。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ExpandVolumes(request *model.ExpandVolumesRequest) (*model.ExpandVolumesResponse, error) {
	requestDef := GenReqDefForExpandVolumes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandVolumesResponse), nil
	}
}

// ExpandVolumesInvoker 扩容桌面磁盘
func (c *WorkspaceClient) ExpandVolumesInvoker(request *model.ExpandVolumesRequest) *ExpandVolumesInvoker {
	requestDef := GenReqDefForExpandVolumes()
	return &ExpandVolumesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListVolumeProductInfo 查询磁盘产品信息
//
// 查询磁盘产品信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListVolumeProductInfo(request *model.ListVolumeProductInfoRequest) (*model.ListVolumeProductInfoResponse, error) {
	requestDef := GenReqDefForListVolumeProductInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListVolumeProductInfoResponse), nil
	}
}

// ListVolumeProductInfoInvoker 查询磁盘产品信息
func (c *WorkspaceClient) ListVolumeProductInfoInvoker(request *model.ListVolumeProductInfoRequest) *ListVolumeProductInfoInvoker {
	requestDef := GenReqDefForListVolumeProductInfo()
	return &ListVolumeProductInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplyWorkspace 开通云办公服务
//
// 该接口用于开通云办公服务。
//
// 作为异步接口，调用成功说明云办公服务后台收到了开通请求，但服务是否开通成功需要通过任务查询接口(GET /v2/{project_id}/workspace-sub-jobs)查询该任务的执行状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ApplyWorkspace(request *model.ApplyWorkspaceRequest) (*model.ApplyWorkspaceResponse, error) {
	requestDef := GenReqDefForApplyWorkspace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplyWorkspaceResponse), nil
	}
}

// ApplyWorkspaceInvoker 开通云办公服务
func (c *WorkspaceClient) ApplyWorkspaceInvoker(request *model.ApplyWorkspaceRequest) *ApplyWorkspaceInvoker {
	requestDef := GenReqDefForApplyWorkspace()
	return &ApplyWorkspaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CancelWorkspace 注销云办公服务
//
// 该接口用于注销云办公服务。注销前请确保当前用户下的云桌面已经删除，注销后无法恢复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CancelWorkspace(request *model.CancelWorkspaceRequest) (*model.CancelWorkspaceResponse, error) {
	requestDef := GenReqDefForCancelWorkspace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CancelWorkspaceResponse), nil
	}
}

// CancelWorkspaceInvoker 注销云办公服务
func (c *WorkspaceClient) CancelWorkspaceInvoker(request *model.CancelWorkspaceRequest) *CancelWorkspaceInvoker {
	requestDef := GenReqDefForCancelWorkspace()
	return &CancelWorkspaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckEnterpriseId 检查企业ID是否已被使用
//
// 检查企业ID是否已被使用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CheckEnterpriseId(request *model.CheckEnterpriseIdRequest) (*model.CheckEnterpriseIdResponse, error) {
	requestDef := GenReqDefForCheckEnterpriseId()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckEnterpriseIdResponse), nil
	}
}

// CheckEnterpriseIdInvoker 检查企业ID是否已被使用
func (c *WorkspaceClient) CheckEnterpriseIdInvoker(request *model.CheckEnterpriseIdRequest) *CheckEnterpriseIdInvoker {
	requestDef := GenReqDefForCheckEnterpriseId()
	return &CheckEnterpriseIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListWorkspaces 查询云办公服务详情
//
// 该接口用于查询云办公服务详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ListWorkspaces(request *model.ListWorkspacesRequest) (*model.ListWorkspacesResponse, error) {
	requestDef := GenReqDefForListWorkspaces()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListWorkspacesResponse), nil
	}
}

// ListWorkspacesInvoker 查询云办公服务详情
func (c *WorkspaceClient) ListWorkspacesInvoker(request *model.ListWorkspacesRequest) *ListWorkspacesInvoker {
	requestDef := GenReqDefForListWorkspaces()
	return &ListWorkspacesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowWorkspaceLock 查询云办公服务是否被锁定
//
// 查询云办公服务是否被锁定。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowWorkspaceLock(request *model.ShowWorkspaceLockRequest) (*model.ShowWorkspaceLockResponse, error) {
	requestDef := GenReqDefForShowWorkspaceLock()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowWorkspaceLockResponse), nil
	}
}

// ShowWorkspaceLockInvoker 查询云办公服务是否被锁定
func (c *WorkspaceClient) ShowWorkspaceLockInvoker(request *model.ShowWorkspaceLockRequest) *ShowWorkspaceLockInvoker {
	requestDef := GenReqDefForShowWorkspaceLock()
	return &ShowWorkspaceLockInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UnlockWorkspace 解除云办公服务锁定状态
//
// 该接口目前支持解除云办公服务锁定状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UnlockWorkspace(request *model.UnlockWorkspaceRequest) (*model.UnlockWorkspaceResponse, error) {
	requestDef := GenReqDefForUnlockWorkspace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UnlockWorkspaceResponse), nil
	}
}

// UnlockWorkspaceInvoker 解除云办公服务锁定状态
func (c *WorkspaceClient) UnlockWorkspaceInvoker(request *model.UnlockWorkspaceRequest) *UnlockWorkspaceInvoker {
	requestDef := GenReqDefForUnlockWorkspace()
	return &UnlockWorkspaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateEnterpriseId 修改企业ID
//
// 修改租户的企业ID。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateEnterpriseId(request *model.UpdateEnterpriseIdRequest) (*model.UpdateEnterpriseIdResponse, error) {
	requestDef := GenReqDefForUpdateEnterpriseId()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateEnterpriseIdResponse), nil
	}
}

// UpdateEnterpriseIdInvoker 修改企业ID
func (c *WorkspaceClient) UpdateEnterpriseIdInvoker(request *model.UpdateEnterpriseIdRequest) *UpdateEnterpriseIdInvoker {
	requestDef := GenReqDefForUpdateEnterpriseId()
	return &UpdateEnterpriseIdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateWorkspace 修改云办公服务属性
//
// 该接口目前支持修改云办公服务属性。单次请求仅支持修改一种属性类型。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateWorkspace(request *model.UpdateWorkspaceRequest) (*model.UpdateWorkspaceResponse, error) {
	requestDef := GenReqDefForUpdateWorkspace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateWorkspaceResponse), nil
	}
}

// UpdateWorkspaceInvoker 修改云办公服务属性
func (c *WorkspaceClient) UpdateWorkspaceInvoker(request *model.UpdateWorkspaceRequest) *UpdateWorkspaceInvoker {
	requestDef := GenReqDefForUpdateWorkspace()
	return &UpdateWorkspaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ValidateDomainController 校验域控有效性
//
// 校验域控有效性。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ValidateDomainController(request *model.ValidateDomainControllerRequest) (*model.ValidateDomainControllerResponse, error) {
	requestDef := GenReqDefForValidateDomainController()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ValidateDomainControllerResponse), nil
	}
}

// ValidateDomainControllerInvoker 校验域控有效性
func (c *WorkspaceClient) ValidateDomainControllerInvoker(request *model.ValidateDomainControllerRequest) *ValidateDomainControllerInvoker {
	requestDef := GenReqDefForValidateDomainController()
	return &ValidateDomainControllerInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CloseDomainNew 关闭域控的配置信息
//
// 关闭域控的配置信息。暂不支持关闭AD域控。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CloseDomainNew(request *model.CloseDomainNewRequest) (*model.CloseDomainNewResponse, error) {
	requestDef := GenReqDefForCloseDomainNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CloseDomainNewResponse), nil
	}
}

// CloseDomainNewInvoker 关闭域控的配置信息
func (c *WorkspaceClient) CloseDomainNewInvoker(request *model.CloseDomainNewRequest) *CloseDomainNewInvoker {
	requestDef := GenReqDefForCloseDomainNew()
	return &CloseDomainNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDomainNew 配置域控
//
// 配置域控。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) CreateDomainNew(request *model.CreateDomainNewRequest) (*model.CreateDomainNewResponse, error) {
	requestDef := GenReqDefForCreateDomainNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDomainNewResponse), nil
	}
}

// CreateDomainNewInvoker 配置域控
func (c *WorkspaceClient) CreateDomainNewInvoker(request *model.CreateDomainNewRequest) *CreateDomainNewInvoker {
	requestDef := GenReqDefForCreateDomainNew()
	return &CreateDomainNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDomainsNew 查询域控的配置信息
//
// 查询域控的配置信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) ShowDomainsNew(request *model.ShowDomainsNewRequest) (*model.ShowDomainsNewResponse, error) {
	requestDef := GenReqDefForShowDomainsNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDomainsNewResponse), nil
	}
}

// ShowDomainsNewInvoker 查询域控的配置信息
func (c *WorkspaceClient) ShowDomainsNewInvoker(request *model.ShowDomainsNewRequest) *ShowDomainsNewInvoker {
	requestDef := GenReqDefForShowDomainsNew()
	return &ShowDomainsNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SyncExternalUser 同步域控用户（组）
//
// 同步域控用户（组）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) SyncExternalUser(request *model.SyncExternalUserRequest) (*model.SyncExternalUserResponse, error) {
	requestDef := GenReqDefForSyncExternalUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SyncExternalUserResponse), nil
	}
}

// SyncExternalUserInvoker 同步域控用户（组）
func (c *WorkspaceClient) SyncExternalUserInvoker(request *model.SyncExternalUserRequest) *SyncExternalUserInvoker {
	requestDef := GenReqDefForSyncExternalUser()
	return &SyncExternalUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDomainNew 修改域控
//
// 修改域控。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *WorkspaceClient) UpdateDomainNew(request *model.UpdateDomainNewRequest) (*model.UpdateDomainNewResponse, error) {
	requestDef := GenReqDefForUpdateDomainNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDomainNewResponse), nil
	}
}

// UpdateDomainNewInvoker 修改域控
func (c *WorkspaceClient) UpdateDomainNewInvoker(request *model.UpdateDomainNewRequest) *UpdateDomainNewInvoker {
	requestDef := GenReqDefForUpdateDomainNew()
	return &UpdateDomainNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}
