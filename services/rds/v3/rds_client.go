package v3

import (
	httpclient "github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/model"
)

type RdsClient struct {
	HcClient *httpclient.HcHttpClient
}

func NewRdsClient(hcClient *httpclient.HcHttpClient) *RdsClient {
	return &RdsClient{HcClient: hcClient}
}

func RdsClientBuilder() *httpclient.HcHttpClientBuilder {
	builder := httpclient.NewHcHttpClientBuilder()
	return builder
}

// AddPostgresqlHbaConf 在pg_hba.conf文件最后新增单个或多个配置
//
// 以传入配置全量覆盖当前pg_hba.conf文件内容，入参为空时用默认配置覆盖当前文件内容
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) AddPostgresqlHbaConf(request *model.AddPostgresqlHbaConfRequest) (*model.AddPostgresqlHbaConfResponse, error) {
	requestDef := GenReqDefForAddPostgresqlHbaConf()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddPostgresqlHbaConfResponse), nil
	}
}

// AddPostgresqlHbaConfInvoker 在pg_hba.conf文件最后新增单个或多个配置
func (c *RdsClient) AddPostgresqlHbaConfInvoker(request *model.AddPostgresqlHbaConfRequest) *AddPostgresqlHbaConfInvoker {
	requestDef := GenReqDefForAddPostgresqlHbaConf()
	return &AddPostgresqlHbaConfInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ApplyConfigurationAsync 应用参数模板
//
// 应用参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ApplyConfigurationAsync(request *model.ApplyConfigurationAsyncRequest) (*model.ApplyConfigurationAsyncResponse, error) {
	requestDef := GenReqDefForApplyConfigurationAsync()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ApplyConfigurationAsyncResponse), nil
	}
}

// ApplyConfigurationAsyncInvoker 应用参数模板
func (c *RdsClient) ApplyConfigurationAsyncInvoker(request *model.ApplyConfigurationAsyncRequest) *ApplyConfigurationAsyncInvoker {
	requestDef := GenReqDefForApplyConfigurationAsync()
	return &ApplyConfigurationAsyncInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AttachEip 绑定和解绑弹性公网IP
//
// 绑定和解绑弹性公网IP。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) AttachEip(request *model.AttachEipRequest) (*model.AttachEipResponse, error) {
	requestDef := GenReqDefForAttachEip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AttachEipResponse), nil
	}
}

// AttachEipInvoker 绑定和解绑弹性公网IP
func (c *RdsClient) AttachEipInvoker(request *model.AttachEipRequest) *AttachEipInvoker {
	requestDef := GenReqDefForAttachEip()
	return &AttachEipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteInstance 批量删除实例
//
// 批量删除数据库实例
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchDeleteInstance(request *model.BatchDeleteInstanceRequest) (*model.BatchDeleteInstanceResponse, error) {
	requestDef := GenReqDefForBatchDeleteInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteInstanceResponse), nil
	}
}

// BatchDeleteInstanceInvoker 批量删除实例
func (c *RdsClient) BatchDeleteInstanceInvoker(request *model.BatchDeleteInstanceRequest) *BatchDeleteInstanceInvoker {
	requestDef := GenReqDefForBatchDeleteInstance()
	return &BatchDeleteInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteManualBackup 批量删除手动备份
//
// 批量删除手动备份。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchDeleteManualBackup(request *model.BatchDeleteManualBackupRequest) (*model.BatchDeleteManualBackupResponse, error) {
	requestDef := GenReqDefForBatchDeleteManualBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteManualBackupResponse), nil
	}
}

// BatchDeleteManualBackupInvoker 批量删除手动备份
func (c *RdsClient) BatchDeleteManualBackupInvoker(request *model.BatchDeleteManualBackupRequest) *BatchDeleteManualBackupInvoker {
	requestDef := GenReqDefForBatchDeleteManualBackup()
	return &BatchDeleteManualBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchExecuteEvents 操作EG事件中心通知的事件
//
// 操作EG事件中心通知的事件
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchExecuteEvents(request *model.BatchExecuteEventsRequest) (*model.BatchExecuteEventsResponse, error) {
	requestDef := GenReqDefForBatchExecuteEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchExecuteEventsResponse), nil
	}
}

// BatchExecuteEventsInvoker 操作EG事件中心通知的事件
func (c *RdsClient) BatchExecuteEventsInvoker(request *model.BatchExecuteEventsRequest) *BatchExecuteEventsInvoker {
	requestDef := GenReqDefForBatchExecuteEvents()
	return &BatchExecuteEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchResizeFlavor 批量变更实例规格
//
// 批量变更实例规格
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchResizeFlavor(request *model.BatchResizeFlavorRequest) (*model.BatchResizeFlavorResponse, error) {
	requestDef := GenReqDefForBatchResizeFlavor()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchResizeFlavorResponse), nil
	}
}

// BatchResizeFlavorInvoker 批量变更实例规格
func (c *RdsClient) BatchResizeFlavorInvoker(request *model.BatchResizeFlavorRequest) *BatchResizeFlavorInvoker {
	requestDef := GenReqDefForBatchResizeFlavor()
	return &BatchResizeFlavorInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRestoreDatabase 库级时间点恢复
//
// 库级时间点恢复
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchRestoreDatabase(request *model.BatchRestoreDatabaseRequest) (*model.BatchRestoreDatabaseResponse, error) {
	requestDef := GenReqDefForBatchRestoreDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRestoreDatabaseResponse), nil
	}
}

// BatchRestoreDatabaseInvoker 库级时间点恢复
func (c *RdsClient) BatchRestoreDatabaseInvoker(request *model.BatchRestoreDatabaseRequest) *BatchRestoreDatabaseInvoker {
	requestDef := GenReqDefForBatchRestoreDatabase()
	return &BatchRestoreDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRestorePostgreSqlTables 表级时间点恢复（PostgreSQL）
//
// 表级时间点恢复（PostgreSQL）
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchRestorePostgreSqlTables(request *model.BatchRestorePostgreSqlTablesRequest) (*model.BatchRestorePostgreSqlTablesResponse, error) {
	requestDef := GenReqDefForBatchRestorePostgreSqlTables()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRestorePostgreSqlTablesResponse), nil
	}
}

// BatchRestorePostgreSqlTablesInvoker 表级时间点恢复（PostgreSQL）
func (c *RdsClient) BatchRestorePostgreSqlTablesInvoker(request *model.BatchRestorePostgreSqlTablesRequest) *BatchRestorePostgreSqlTablesInvoker {
	requestDef := GenReqDefForBatchRestorePostgreSqlTables()
	return &BatchRestorePostgreSqlTablesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchStopInstance 批量停止实例
//
// 批量停止实例
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchStopInstance(request *model.BatchStopInstanceRequest) (*model.BatchStopInstanceResponse, error) {
	requestDef := GenReqDefForBatchStopInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchStopInstanceResponse), nil
	}
}

// BatchStopInstanceInvoker 批量停止实例
func (c *RdsClient) BatchStopInstanceInvoker(request *model.BatchStopInstanceRequest) *BatchStopInstanceInvoker {
	requestDef := GenReqDefForBatchStopInstance()
	return &BatchStopInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchTagAddAction 批量添加标签
//
// 批量添加标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchTagAddAction(request *model.BatchTagAddActionRequest) (*model.BatchTagAddActionResponse, error) {
	requestDef := GenReqDefForBatchTagAddAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchTagAddActionResponse), nil
	}
}

// BatchTagAddActionInvoker 批量添加标签
func (c *RdsClient) BatchTagAddActionInvoker(request *model.BatchTagAddActionRequest) *BatchTagAddActionInvoker {
	requestDef := GenReqDefForBatchTagAddAction()
	return &BatchTagAddActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchTagDelAction 批量删除标签
//
// 批量删除标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchTagDelAction(request *model.BatchTagDelActionRequest) (*model.BatchTagDelActionResponse, error) {
	requestDef := GenReqDefForBatchTagDelAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchTagDelActionResponse), nil
	}
}

// BatchTagDelActionInvoker 批量删除标签
func (c *RdsClient) BatchTagDelActionInvoker(request *model.BatchTagDelActionRequest) *BatchTagDelActionInvoker {
	requestDef := GenReqDefForBatchTagDelAction()
	return &BatchTagDelActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchUpgradeInstances 批量小版本升级
//
// 批量升级实例的小版本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchUpgradeInstances(request *model.BatchUpgradeInstancesRequest) (*model.BatchUpgradeInstancesResponse, error) {
	requestDef := GenReqDefForBatchUpgradeInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchUpgradeInstancesResponse), nil
	}
}

// BatchUpgradeInstancesInvoker 批量小版本升级
func (c *RdsClient) BatchUpgradeInstancesInvoker(request *model.BatchUpgradeInstancesRequest) *BatchUpgradeInstancesInvoker {
	requestDef := GenReqDefForBatchUpgradeInstances()
	return &BatchUpgradeInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeBackupConfig 切换实例备份方式（PostgreSQL）
//
// 备份管理通用配置接口，目前支持切换备份方式
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeBackupConfig(request *model.ChangeBackupConfigRequest) (*model.ChangeBackupConfigResponse, error) {
	requestDef := GenReqDefForChangeBackupConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeBackupConfigResponse), nil
	}
}

// ChangeBackupConfigInvoker 切换实例备份方式（PostgreSQL）
func (c *RdsClient) ChangeBackupConfigInvoker(request *model.ChangeBackupConfigRequest) *ChangeBackupConfigInvoker {
	requestDef := GenReqDefForChangeBackupConfig()
	return &ChangeBackupConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeFailoverMode 更改主备实例的数据同步方式
//
// 更改主备实例的数据同步方式。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeFailoverMode(request *model.ChangeFailoverModeRequest) (*model.ChangeFailoverModeResponse, error) {
	requestDef := GenReqDefForChangeFailoverMode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeFailoverModeResponse), nil
	}
}

// ChangeFailoverModeInvoker 更改主备实例的数据同步方式
func (c *RdsClient) ChangeFailoverModeInvoker(request *model.ChangeFailoverModeRequest) *ChangeFailoverModeInvoker {
	requestDef := GenReqDefForChangeFailoverMode()
	return &ChangeFailoverModeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeFailoverStrategy 切换主备实例的倒换策略
//
// 切换主备实例的倒换策略.
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeFailoverStrategy(request *model.ChangeFailoverStrategyRequest) (*model.ChangeFailoverStrategyResponse, error) {
	requestDef := GenReqDefForChangeFailoverStrategy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeFailoverStrategyResponse), nil
	}
}

// ChangeFailoverStrategyInvoker 切换主备实例的倒换策略
func (c *RdsClient) ChangeFailoverStrategyInvoker(request *model.ChangeFailoverStrategyRequest) *ChangeFailoverStrategyInvoker {
	requestDef := GenReqDefForChangeFailoverStrategy()
	return &ChangeFailoverStrategyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeOpsWindow 设置可维护时间段
//
// 设置可维护时间段
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeOpsWindow(request *model.ChangeOpsWindowRequest) (*model.ChangeOpsWindowResponse, error) {
	requestDef := GenReqDefForChangeOpsWindow()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeOpsWindowResponse), nil
	}
}

// ChangeOpsWindowInvoker 设置可维护时间段
func (c *RdsClient) ChangeOpsWindowInvoker(request *model.ChangeOpsWindowRequest) *ChangeOpsWindowInvoker {
	requestDef := GenReqDefForChangeOpsWindow()
	return &ChangeOpsWindowInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckInstanceForUpgrade 大版本升级预检查
//
// 提供mysql5.7升级mysql8.0预检查接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CheckInstanceForUpgrade(request *model.CheckInstanceForUpgradeRequest) (*model.CheckInstanceForUpgradeResponse, error) {
	requestDef := GenReqDefForCheckInstanceForUpgrade()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckInstanceForUpgradeResponse), nil
	}
}

// CheckInstanceForUpgradeInvoker 大版本升级预检查
func (c *RdsClient) CheckInstanceForUpgradeInvoker(request *model.CheckInstanceForUpgradeRequest) *CheckInstanceForUpgradeInvoker {
	requestDef := GenReqDefForCheckInstanceForUpgrade()
	return &CheckInstanceForUpgradeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CheckWeakpwd 弱密码校验
//
// 弱密码校验。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CheckWeakpwd(request *model.CheckWeakpwdRequest) (*model.CheckWeakpwdResponse, error) {
	requestDef := GenReqDefForCheckWeakpwd()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CheckWeakpwdResponse), nil
	}
}

// CheckWeakpwdInvoker 弱密码校验
func (c *RdsClient) CheckWeakpwdInvoker(request *model.CheckWeakpwdRequest) *CheckWeakpwdInvoker {
	requestDef := GenReqDefForCheckWeakpwd()
	return &CheckWeakpwdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CollectInstanceStatistic 总览页面实例统计
//
// 总览页面实例统计
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CollectInstanceStatistic(request *model.CollectInstanceStatisticRequest) (*model.CollectInstanceStatisticResponse, error) {
	requestDef := GenReqDefForCollectInstanceStatistic()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CollectInstanceStatisticResponse), nil
	}
}

// CollectInstanceStatisticInvoker 总览页面实例统计
func (c *RdsClient) CollectInstanceStatisticInvoker(request *model.CollectInstanceStatisticRequest) *CollectInstanceStatisticInvoker {
	requestDef := GenReqDefForCollectInstanceStatistic()
	return &CollectInstanceStatisticInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CompareConfiguration 比较参数模板
//
// 比较参数模板
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CompareConfiguration(request *model.CompareConfigurationRequest) (*model.CompareConfigurationResponse, error) {
	requestDef := GenReqDefForCompareConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CompareConfigurationResponse), nil
	}
}

// CompareConfigurationInvoker 比较参数模板
func (c *RdsClient) CompareConfigurationInvoker(request *model.CompareConfigurationRequest) *CompareConfigurationInvoker {
	requestDef := GenReqDefForCompareConfiguration()
	return &CompareConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CopyConfiguration 复制参数模板
//
// 复制参数模板
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CopyConfiguration(request *model.CopyConfigurationRequest) (*model.CopyConfigurationResponse, error) {
	requestDef := GenReqDefForCopyConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CopyConfigurationResponse), nil
	}
}

// CopyConfigurationInvoker 复制参数模板
func (c *RdsClient) CopyConfigurationInvoker(request *model.CopyConfigurationRequest) *CopyConfigurationInvoker {
	requestDef := GenReqDefForCopyConfiguration()
	return &CopyConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateBinlogMerge 合并Binlog
//
// 合并Binlog
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateBinlogMerge(request *model.CreateBinlogMergeRequest) (*model.CreateBinlogMergeResponse, error) {
	requestDef := GenReqDefForCreateBinlogMerge()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateBinlogMergeResponse), nil
	}
}

// CreateBinlogMergeInvoker 合并Binlog
func (c *RdsClient) CreateBinlogMergeInvoker(request *model.CreateBinlogMergeRequest) *CreateBinlogMergeInvoker {
	requestDef := GenReqDefForCreateBinlogMerge()
	return &CreateBinlogMergeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateConfiguration 创建参数模板
//
// 创建参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateConfiguration(request *model.CreateConfigurationRequest) (*model.CreateConfigurationResponse, error) {
	requestDef := GenReqDefForCreateConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateConfigurationResponse), nil
	}
}

// CreateConfigurationInvoker 创建参数模板
func (c *RdsClient) CreateConfigurationInvoker(request *model.CreateConfigurationRequest) *CreateConfigurationInvoker {
	requestDef := GenReqDefForCreateConfiguration()
	return &CreateConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDiskSpaceDiagnosis 磁盘容量趋势诊断
//
// 磁盘容量趋势诊断
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDiskSpaceDiagnosis(request *model.CreateDiskSpaceDiagnosisRequest) (*model.CreateDiskSpaceDiagnosisResponse, error) {
	requestDef := GenReqDefForCreateDiskSpaceDiagnosis()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDiskSpaceDiagnosisResponse), nil
	}
}

// CreateDiskSpaceDiagnosisInvoker 磁盘容量趋势诊断
func (c *RdsClient) CreateDiskSpaceDiagnosisInvoker(request *model.CreateDiskSpaceDiagnosisRequest) *CreateDiskSpaceDiagnosisInvoker {
	requestDef := GenReqDefForCreateDiskSpaceDiagnosis()
	return &CreateDiskSpaceDiagnosisInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDnsName 申请域名
//
// 申请域名
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDnsName(request *model.CreateDnsNameRequest) (*model.CreateDnsNameResponse, error) {
	requestDef := GenReqDefForCreateDnsName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDnsNameResponse), nil
	}
}

// CreateDnsNameInvoker 申请域名
func (c *RdsClient) CreateDnsNameInvoker(request *model.CreateDnsNameRequest) *CreateDnsNameInvoker {
	requestDef := GenReqDefForCreateDnsName()
	return &CreateDnsNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDrsJobTask 创建drs同步任务
//
// 创建drs同步任务
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDrsJobTask(request *model.CreateDrsJobTaskRequest) (*model.CreateDrsJobTaskResponse, error) {
	requestDef := GenReqDefForCreateDrsJobTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDrsJobTaskResponse), nil
	}
}

// CreateDrsJobTaskInvoker 创建drs同步任务
func (c *RdsClient) CreateDrsJobTaskInvoker(request *model.CreateDrsJobTaskRequest) *CreateDrsJobTaskInvoker {
	requestDef := GenReqDefForCreateDrsJobTask()
	return &CreateDrsJobTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateInstance 创建数据库实例
//
// 创建数据库实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateInstance(request *model.CreateInstanceRequest) (*model.CreateInstanceResponse, error) {
	requestDef := GenReqDefForCreateInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateInstanceResponse), nil
	}
}

// CreateInstanceInvoker 创建数据库实例
func (c *RdsClient) CreateInstanceInvoker(request *model.CreateInstanceRequest) *CreateInstanceInvoker {
	requestDef := GenReqDefForCreateInstance()
	return &CreateInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateInstanceIam5 创建数据库实例V5接口，仅支持IAM5的新平面认证方式（AK/SK认证方式）
//
// 创建数据库实例V5接口，仅支持IAM5的新平面认证方式（AK/SK认证方式）
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateInstanceIam5(request *model.CreateInstanceIam5Request) (*model.CreateInstanceIam5Response, error) {
	requestDef := GenReqDefForCreateInstanceIam5()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateInstanceIam5Response), nil
	}
}

// CreateInstanceIam5Invoker 创建数据库实例V5接口，仅支持IAM5的新平面认证方式（AK/SK认证方式）
func (c *RdsClient) CreateInstanceIam5Invoker(request *model.CreateInstanceIam5Request) *CreateInstanceIam5Invoker {
	requestDef := GenReqDefForCreateInstanceIam5()
	return &CreateInstanceIam5Invoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateManualBackup 创建手动备份
//
// 创建手动备份。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateManualBackup(request *model.CreateManualBackupRequest) (*model.CreateManualBackupResponse, error) {
	requestDef := GenReqDefForCreateManualBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateManualBackupResponse), nil
	}
}

// CreateManualBackupInvoker 创建手动备份
func (c *RdsClient) CreateManualBackupInvoker(request *model.CreateManualBackupRequest) *CreateManualBackupInvoker {
	requestDef := GenReqDefForCreateManualBackup()
	return &CreateManualBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateRdSforMySqlProxy 开启数据库代理
//
// 开启数据库代理。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateRdSforMySqlProxy(request *model.CreateRdSforMySqlProxyRequest) (*model.CreateRdSforMySqlProxyResponse, error) {
	requestDef := GenReqDefForCreateRdSforMySqlProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateRdSforMySqlProxyResponse), nil
	}
}

// CreateRdSforMySqlProxyInvoker 开启数据库代理
func (c *RdsClient) CreateRdSforMySqlProxyInvoker(request *model.CreateRdSforMySqlProxyRequest) *CreateRdSforMySqlProxyInvoker {
	requestDef := GenReqDefForCreateRdSforMySqlProxy()
	return &CreateRdSforMySqlProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateRebuildSlave 重建从机
//
// 重建从机，消除复制延迟
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateRebuildSlave(request *model.CreateRebuildSlaveRequest) (*model.CreateRebuildSlaveResponse, error) {
	requestDef := GenReqDefForCreateRebuildSlave()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateRebuildSlaveResponse), nil
	}
}

// CreateRebuildSlaveInvoker 重建从机
func (c *RdsClient) CreateRebuildSlaveInvoker(request *model.CreateRebuildSlaveRequest) *CreateRebuildSlaveInvoker {
	requestDef := GenReqDefForCreateRebuildSlave()
	return &CreateRebuildSlaveInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateRestoreInstance 恢复到新实例
//
// 恢复到新实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateRestoreInstance(request *model.CreateRestoreInstanceRequest) (*model.CreateRestoreInstanceResponse, error) {
	requestDef := GenReqDefForCreateRestoreInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateRestoreInstanceResponse), nil
	}
}

// CreateRestoreInstanceInvoker 恢复到新实例
func (c *RdsClient) CreateRestoreInstanceInvoker(request *model.CreateRestoreInstanceRequest) *CreateRestoreInstanceInvoker {
	requestDef := GenReqDefForCreateRestoreInstance()
	return &CreateRestoreInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSqlLimit 新增SQL限流
//
// 新增SQL限流
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateSqlLimit(request *model.CreateSqlLimitRequest) (*model.CreateSqlLimitResponse, error) {
	requestDef := GenReqDefForCreateSqlLimit()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSqlLimitResponse), nil
	}
}

// CreateSqlLimitInvoker 新增SQL限流
func (c *RdsClient) CreateSqlLimitInvoker(request *model.CreateSqlLimitRequest) *CreateSqlLimitInvoker {
	requestDef := GenReqDefForCreateSqlLimit()
	return &CreateSqlLimitInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateXelLogDownload 获取扩展日志下载信息
//
// 获取扩展日志下载信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateXelLogDownload(request *model.CreateXelLogDownloadRequest) (*model.CreateXelLogDownloadResponse, error) {
	requestDef := GenReqDefForCreateXelLogDownload()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateXelLogDownloadResponse), nil
	}
}

// CreateXelLogDownloadInvoker 获取扩展日志下载信息
func (c *RdsClient) CreateXelLogDownloadInvoker(request *model.CreateXelLogDownloadRequest) *CreateXelLogDownloadInvoker {
	requestDef := GenReqDefForCreateXelLogDownload()
	return &CreateXelLogDownloadInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteBackupSelection 删除实例选择是否保留自动备份
//
// 删除实例时选择是否删除或保留自动备份。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteBackupSelection(request *model.DeleteBackupSelectionRequest) (*model.DeleteBackupSelectionResponse, error) {
	requestDef := GenReqDefForDeleteBackupSelection()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteBackupSelectionResponse), nil
	}
}

// DeleteBackupSelectionInvoker 删除实例选择是否保留自动备份
func (c *RdsClient) DeleteBackupSelectionInvoker(request *model.DeleteBackupSelectionRequest) *DeleteBackupSelectionInvoker {
	requestDef := GenReqDefForDeleteBackupSelection()
	return &DeleteBackupSelectionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteBinlogMerge 删除Binlog合并记录
//
// 删除Binlog合并记录
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteBinlogMerge(request *model.DeleteBinlogMergeRequest) (*model.DeleteBinlogMergeResponse, error) {
	requestDef := GenReqDefForDeleteBinlogMerge()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteBinlogMergeResponse), nil
	}
}

// DeleteBinlogMergeInvoker 删除Binlog合并记录
func (c *RdsClient) DeleteBinlogMergeInvoker(request *model.DeleteBinlogMergeRequest) *DeleteBinlogMergeInvoker {
	requestDef := GenReqDefForDeleteBinlogMerge()
	return &DeleteBinlogMergeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteConfiguration 删除参数模板
//
// 删除参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteConfiguration(request *model.DeleteConfigurationRequest) (*model.DeleteConfigurationResponse, error) {
	requestDef := GenReqDefForDeleteConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteConfigurationResponse), nil
	}
}

// DeleteConfigurationInvoker 删除参数模板
func (c *RdsClient) DeleteConfigurationInvoker(request *model.DeleteConfigurationRequest) *DeleteConfigurationInvoker {
	requestDef := GenReqDefForDeleteConfiguration()
	return &DeleteConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDisasterRecovery 解除实例容灾关系接口
//
// 解除实例容灾关系接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteDisasterRecovery(request *model.DeleteDisasterRecoveryRequest) (*model.DeleteDisasterRecoveryResponse, error) {
	requestDef := GenReqDefForDeleteDisasterRecovery()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDisasterRecoveryResponse), nil
	}
}

// DeleteDisasterRecoveryInvoker 解除实例容灾关系接口
func (c *RdsClient) DeleteDisasterRecoveryInvoker(request *model.DeleteDisasterRecoveryRequest) *DeleteDisasterRecoveryInvoker {
	requestDef := GenReqDefForDeleteDisasterRecovery()
	return &DeleteDisasterRecoveryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteInstance 删除数据库实例
//
// 删除数据库实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteInstance(request *model.DeleteInstanceRequest) (*model.DeleteInstanceResponse, error) {
	requestDef := GenReqDefForDeleteInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteInstanceResponse), nil
	}
}

// DeleteInstanceInvoker 删除数据库实例
func (c *RdsClient) DeleteInstanceInvoker(request *model.DeleteInstanceRequest) *DeleteInstanceInvoker {
	requestDef := GenReqDefForDeleteInstance()
	return &DeleteInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteJob 删除即时任务
//
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteJob(request *model.DeleteJobRequest) (*model.DeleteJobResponse, error) {
	requestDef := GenReqDefForDeleteJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteJobResponse), nil
	}
}

// DeleteJobInvoker 删除即时任务
func (c *RdsClient) DeleteJobInvoker(request *model.DeleteJobRequest) *DeleteJobInvoker {
	requestDef := GenReqDefForDeleteJob()
	return &DeleteJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteLogLtsConfigs 解除LTS配置信息
//
// 解除LTS配置信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteLogLtsConfigs(request *model.DeleteLogLtsConfigsRequest) (*model.DeleteLogLtsConfigsResponse, error) {
	requestDef := GenReqDefForDeleteLogLtsConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteLogLtsConfigsResponse), nil
	}
}

// DeleteLogLtsConfigsInvoker 解除LTS配置信息
func (c *RdsClient) DeleteLogLtsConfigsInvoker(request *model.DeleteLogLtsConfigsRequest) *DeleteLogLtsConfigsInvoker {
	requestDef := GenReqDefForDeleteLogLtsConfigs()
	return &DeleteLogLtsConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteManualBackup 删除手动备份
//
// 删除手动备份。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteManualBackup(request *model.DeleteManualBackupRequest) (*model.DeleteManualBackupResponse, error) {
	requestDef := GenReqDefForDeleteManualBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteManualBackupResponse), nil
	}
}

// DeleteManualBackupInvoker 删除手动备份
func (c *RdsClient) DeleteManualBackupInvoker(request *model.DeleteManualBackupRequest) *DeleteManualBackupInvoker {
	requestDef := GenReqDefForDeleteManualBackup()
	return &DeleteManualBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePostgresqlHbaConf 删除pg_hba.conf文件的单个或多个配置
//
// 删除pg_hba.conf文件的单个或多个配置，以priority做唯一标识
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeletePostgresqlHbaConf(request *model.DeletePostgresqlHbaConfRequest) (*model.DeletePostgresqlHbaConfResponse, error) {
	requestDef := GenReqDefForDeletePostgresqlHbaConf()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePostgresqlHbaConfResponse), nil
	}
}

// DeletePostgresqlHbaConfInvoker 删除pg_hba.conf文件的单个或多个配置
func (c *RdsClient) DeletePostgresqlHbaConfInvoker(request *model.DeletePostgresqlHbaConfRequest) *DeletePostgresqlHbaConfInvoker {
	requestDef := GenReqDefForDeletePostgresqlHbaConf()
	return &DeletePostgresqlHbaConfInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteRdSforMySqlProxy 关闭数据库代理
//
// 关闭数据库代理。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteRdSforMySqlProxy(request *model.DeleteRdSforMySqlProxyRequest) (*model.DeleteRdSforMySqlProxyResponse, error) {
	requestDef := GenReqDefForDeleteRdSforMySqlProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteRdSforMySqlProxyResponse), nil
	}
}

// DeleteRdSforMySqlProxyInvoker 关闭数据库代理
func (c *RdsClient) DeleteRdSforMySqlProxyInvoker(request *model.DeleteRdSforMySqlProxyRequest) *DeleteRdSforMySqlProxyInvoker {
	requestDef := GenReqDefForDeleteRdSforMySqlProxy()
	return &DeleteRdSforMySqlProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSqlLimit 删除SQL限流
//
// 删除SQL限流
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSqlLimit(request *model.DeleteSqlLimitRequest) (*model.DeleteSqlLimitResponse, error) {
	requestDef := GenReqDefForDeleteSqlLimit()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSqlLimitResponse), nil
	}
}

// DeleteSqlLimitInvoker 删除SQL限流
func (c *RdsClient) DeleteSqlLimitInvoker(request *model.DeleteSqlLimitRequest) *DeleteSqlLimitInvoker {
	requestDef := GenReqDefForDeleteSqlLimit()
	return &DeleteSqlLimitInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DownloadErrorlog 获取错误日志下载链接
//
// 获取错误日志下载链接。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DownloadErrorlog(request *model.DownloadErrorlogRequest) (*model.DownloadErrorlogResponse, error) {
	requestDef := GenReqDefForDownloadErrorlog()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DownloadErrorlogResponse), nil
	}
}

// DownloadErrorlogInvoker 获取错误日志下载链接
func (c *RdsClient) DownloadErrorlogInvoker(request *model.DownloadErrorlogRequest) *DownloadErrorlogInvoker {
	requestDef := GenReqDefForDownloadErrorlog()
	return &DownloadErrorlogInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DownloadSlowlog 获取慢日志下载链接
//
// 获取慢日志下载链接。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DownloadSlowlog(request *model.DownloadSlowlogRequest) (*model.DownloadSlowlogResponse, error) {
	requestDef := GenReqDefForDownloadSlowlog()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DownloadSlowlogResponse), nil
	}
}

// DownloadSlowlogInvoker 获取慢日志下载链接
func (c *RdsClient) DownloadSlowlogInvoker(request *model.DownloadSlowlogRequest) *DownloadSlowlogInvoker {
	requestDef := GenReqDefForDownloadSlowlog()
	return &DownloadSlowlogInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// EnableConfiguration 应用参数模板
//
// 应用参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) EnableConfiguration(request *model.EnableConfigurationRequest) (*model.EnableConfigurationResponse, error) {
	requestDef := GenReqDefForEnableConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.EnableConfigurationResponse), nil
	}
}

// EnableConfigurationInvoker 应用参数模板
func (c *RdsClient) EnableConfigurationInvoker(request *model.EnableConfigurationRequest) *EnableConfigurationInvoker {
	requestDef := GenReqDefForEnableConfiguration()
	return &EnableConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteOptimizeTableSpace 清理表碎片空间
//
// 清理表碎片空间
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ExecuteOptimizeTableSpace(request *model.ExecuteOptimizeTableSpaceRequest) (*model.ExecuteOptimizeTableSpaceResponse, error) {
	requestDef := GenReqDefForExecuteOptimizeTableSpace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteOptimizeTableSpaceResponse), nil
	}
}

// ExecuteOptimizeTableSpaceInvoker 清理表碎片空间
func (c *RdsClient) ExecuteOptimizeTableSpaceInvoker(request *model.ExecuteOptimizeTableSpaceRequest) *ExecuteOptimizeTableSpaceInvoker {
	requestDef := GenReqDefForExecuteOptimizeTableSpace()
	return &ExecuteOptimizeTableSpaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// GetInstancesOpsMetricNames 查询实例CES监控指标名称列表
//
// 查询实例CES监控指标名称列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) GetInstancesOpsMetricNames(request *model.GetInstancesOpsMetricNamesRequest) (*model.GetInstancesOpsMetricNamesResponse, error) {
	requestDef := GenReqDefForGetInstancesOpsMetricNames()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.GetInstancesOpsMetricNamesResponse), nil
	}
}

// GetInstancesOpsMetricNamesInvoker 查询实例CES监控指标名称列表
func (c *RdsClient) GetInstancesOpsMetricNamesInvoker(request *model.GetInstancesOpsMetricNamesRequest) *GetInstancesOpsMetricNamesInvoker {
	requestDef := GenReqDefForGetInstancesOpsMetricNames()
	return &GetInstancesOpsMetricNamesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAuditlogs 获取审计日志列表
//
// 获取审计日志列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAuditlogs(request *model.ListAuditlogsRequest) (*model.ListAuditlogsResponse, error) {
	requestDef := GenReqDefForListAuditlogs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAuditlogsResponse), nil
	}
}

// ListAuditlogsInvoker 获取审计日志列表
func (c *RdsClient) ListAuditlogsInvoker(request *model.ListAuditlogsRequest) *ListAuditlogsInvoker {
	requestDef := GenReqDefForListAuditlogs()
	return &ListAuditlogsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAutoScalingHistory 查询自动变配历史
//
// 查询自动变配历史。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAutoScalingHistory(request *model.ListAutoScalingHistoryRequest) (*model.ListAutoScalingHistoryResponse, error) {
	requestDef := GenReqDefForListAutoScalingHistory()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAutoScalingHistoryResponse), nil
	}
}

// ListAutoScalingHistoryInvoker 查询自动变配历史
func (c *RdsClient) ListAutoScalingHistoryInvoker(request *model.ListAutoScalingHistoryRequest) *ListAutoScalingHistoryInvoker {
	requestDef := GenReqDefForListAutoScalingHistory()
	return &ListAutoScalingHistoryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAutoScalingPolicy 查询自动变配策略
//
// 查询自动变配策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAutoScalingPolicy(request *model.ListAutoScalingPolicyRequest) (*model.ListAutoScalingPolicyResponse, error) {
	requestDef := GenReqDefForListAutoScalingPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAutoScalingPolicyResponse), nil
	}
}

// ListAutoScalingPolicyInvoker 查询自动变配策略
func (c *RdsClient) ListAutoScalingPolicyInvoker(request *model.ListAutoScalingPolicyRequest) *ListAutoScalingPolicyInvoker {
	requestDef := GenReqDefForListAutoScalingPolicy()
	return &ListAutoScalingPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAvailableManagementIpCidr 查询可用管理IP网段
//
// 查询可用管理IP网段
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAvailableManagementIpCidr(request *model.ListAvailableManagementIpCidrRequest) (*model.ListAvailableManagementIpCidrResponse, error) {
	requestDef := GenReqDefForListAvailableManagementIpCidr()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAvailableManagementIpCidrResponse), nil
	}
}

// ListAvailableManagementIpCidrInvoker 查询可用管理IP网段
func (c *RdsClient) ListAvailableManagementIpCidrInvoker(request *model.ListAvailableManagementIpCidrRequest) *ListAvailableManagementIpCidrInvoker {
	requestDef := GenReqDefForListAvailableManagementIpCidr()
	return &ListAvailableManagementIpCidrInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBackupTransfers 查询转储任务列表
//
// 查询转储任务列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListBackupTransfers(request *model.ListBackupTransfersRequest) (*model.ListBackupTransfersResponse, error) {
	requestDef := GenReqDefForListBackupTransfers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBackupTransfersResponse), nil
	}
}

// ListBackupTransfersInvoker 查询转储任务列表
func (c *RdsClient) ListBackupTransfersInvoker(request *model.ListBackupTransfersRequest) *ListBackupTransfersInvoker {
	requestDef := GenReqDefForListBackupTransfers()
	return &ListBackupTransfersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBackups 获取备份列表
//
// 获取备份列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListBackups(request *model.ListBackupsRequest) (*model.ListBackupsResponse, error) {
	requestDef := GenReqDefForListBackups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBackupsResponse), nil
	}
}

// ListBackupsInvoker 获取备份列表
func (c *RdsClient) ListBackupsInvoker(request *model.ListBackupsRequest) *ListBackupsInvoker {
	requestDef := GenReqDefForListBackups()
	return &ListBackupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListCollations 查询SQLServer可用字符集
//
// 查询SQLServer可用字符集
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListCollations(request *model.ListCollationsRequest) (*model.ListCollationsResponse, error) {
	requestDef := GenReqDefForListCollations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCollationsResponse), nil
	}
}

// ListCollationsInvoker 查询SQLServer可用字符集
func (c *RdsClient) ListCollationsInvoker(request *model.ListCollationsRequest) *ListCollationsInvoker {
	requestDef := GenReqDefForListCollations()
	return &ListCollationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListComputeResource 获取资源包详情
//
// 获取资源包详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListComputeResource(request *model.ListComputeResourceRequest) (*model.ListComputeResourceResponse, error) {
	requestDef := GenReqDefForListComputeResource()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListComputeResourceResponse), nil
	}
}

// ListComputeResourceInvoker 获取资源包详情
func (c *RdsClient) ListComputeResourceInvoker(request *model.ListComputeResourceRequest) *ListComputeResourceInvoker {
	requestDef := GenReqDefForListComputeResource()
	return &ListComputeResourceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListConfigurationApplyHistories 查询参数组应用历史
//
// 查询参数组应用历史
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListConfigurationApplyHistories(request *model.ListConfigurationApplyHistoriesRequest) (*model.ListConfigurationApplyHistoriesResponse, error) {
	requestDef := GenReqDefForListConfigurationApplyHistories()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListConfigurationApplyHistoriesResponse), nil
	}
}

// ListConfigurationApplyHistoriesInvoker 查询参数组应用历史
func (c *RdsClient) ListConfigurationApplyHistoriesInvoker(request *model.ListConfigurationApplyHistoriesRequest) *ListConfigurationApplyHistoriesInvoker {
	requestDef := GenReqDefForListConfigurationApplyHistories()
	return &ListConfigurationApplyHistoriesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListConfigurations 获取参数模板列表
//
// 获取参数模板列表，包括所有数据库的默认参数模板和用户创建的参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListConfigurations(request *model.ListConfigurationsRequest) (*model.ListConfigurationsResponse, error) {
	requestDef := GenReqDefForListConfigurations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListConfigurationsResponse), nil
	}
}

// ListConfigurationsInvoker 获取参数模板列表
func (c *RdsClient) ListConfigurationsInvoker(request *model.ListConfigurationsRequest) *ListConfigurationsInvoker {
	requestDef := GenReqDefForListConfigurations()
	return &ListConfigurationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDatastores 查询数据库引擎的版本
//
// 查询数据库引擎的版本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDatastores(request *model.ListDatastoresRequest) (*model.ListDatastoresResponse, error) {
	requestDef := GenReqDefForListDatastores()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDatastoresResponse), nil
	}
}

// ListDatastoresInvoker 查询数据库引擎的版本
func (c *RdsClient) ListDatastoresInvoker(request *model.ListDatastoresRequest) *ListDatastoresInvoker {
	requestDef := GenReqDefForListDatastores()
	return &ListDatastoresInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDrInfos 查询容灾管理列表
//
// 查询容灾管理列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDrInfos(request *model.ListDrInfosRequest) (*model.ListDrInfosResponse, error) {
	requestDef := GenReqDefForListDrInfos()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDrInfosResponse), nil
	}
}

// ListDrInfosInvoker 查询容灾管理列表
func (c *RdsClient) ListDrInfosInvoker(request *model.ListDrInfosRequest) *ListDrInfosInvoker {
	requestDef := GenReqDefForListDrInfos()
	return &ListDrInfosInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDrRelations 批量查询容灾实例信息
//
// 批量查询容灾实例信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDrRelations(request *model.ListDrRelationsRequest) (*model.ListDrRelationsResponse, error) {
	requestDef := GenReqDefForListDrRelations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDrRelationsResponse), nil
	}
}

// ListDrRelationsInvoker 批量查询容灾实例信息
func (c *RdsClient) ListDrRelationsInvoker(request *model.ListDrRelationsRequest) *ListDrRelationsInvoker {
	requestDef := GenReqDefForListDrRelations()
	return &ListDrRelationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListEngineFlavors 查询实例可变更规格
//
// 查询实例可变更规格
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListEngineFlavors(request *model.ListEngineFlavorsRequest) (*model.ListEngineFlavorsResponse, error) {
	requestDef := GenReqDefForListEngineFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListEngineFlavorsResponse), nil
	}
}

// ListEngineFlavorsInvoker 查询实例可变更规格
func (c *RdsClient) ListEngineFlavorsInvoker(request *model.ListEngineFlavorsRequest) *ListEngineFlavorsInvoker {
	requestDef := GenReqDefForListEngineFlavors()
	return &ListEngineFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListErrorLogs 查询数据库错误日志
//
// 查询数据库错误日志。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListErrorLogs(request *model.ListErrorLogsRequest) (*model.ListErrorLogsResponse, error) {
	requestDef := GenReqDefForListErrorLogs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListErrorLogsResponse), nil
	}
}

// ListErrorLogsInvoker 查询数据库错误日志
func (c *RdsClient) ListErrorLogsInvoker(request *model.ListErrorLogsRequest) *ListErrorLogsInvoker {
	requestDef := GenReqDefForListErrorLogs()
	return &ListErrorLogsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListErrorLogsNew 查询数据库错误日志
//
// 查询数据库错误日志。(与原v3接口相比修改offset,符合华为云服务开放 API遵从性规范3.0)
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListErrorLogsNew(request *model.ListErrorLogsNewRequest) (*model.ListErrorLogsNewResponse, error) {
	requestDef := GenReqDefForListErrorLogsNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListErrorLogsNewResponse), nil
	}
}

// ListErrorLogsNewInvoker 查询数据库错误日志
func (c *RdsClient) ListErrorLogsNewInvoker(request *model.ListErrorLogsNewRequest) *ListErrorLogsNewInvoker {
	requestDef := GenReqDefForListErrorLogsNew()
	return &ListErrorLogsNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListErrorlogForLts 查询实例的错误日志数据
//
// 查询实例的错误日志数据。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListErrorlogForLts(request *model.ListErrorlogForLtsRequest) (*model.ListErrorlogForLtsResponse, error) {
	requestDef := GenReqDefForListErrorlogForLts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListErrorlogForLtsResponse), nil
	}
}

// ListErrorlogForLtsInvoker 查询实例的错误日志数据
func (c *RdsClient) ListErrorlogForLtsInvoker(request *model.ListErrorlogForLtsRequest) *ListErrorlogForLtsInvoker {
	requestDef := GenReqDefForListErrorlogForLts()
	return &ListErrorlogForLtsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListFlavors 查询数据库规格
//
// 查询数据库规格。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListFlavors(request *model.ListFlavorsRequest) (*model.ListFlavorsResponse, error) {
	requestDef := GenReqDefForListFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListFlavorsResponse), nil
	}
}

// ListFlavorsInvoker 查询数据库规格
func (c *RdsClient) ListFlavorsInvoker(request *model.ListFlavorsRequest) *ListFlavorsInvoker {
	requestDef := GenReqDefForListFlavors()
	return &ListFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListFlavorsResize 查询数据库可变更规格接口
//
// 查询数据库可变更规格接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListFlavorsResize(request *model.ListFlavorsResizeRequest) (*model.ListFlavorsResizeResponse, error) {
	requestDef := GenReqDefForListFlavorsResize()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListFlavorsResizeResponse), nil
	}
}

// ListFlavorsResizeInvoker 查询数据库可变更规格接口
func (c *RdsClient) ListFlavorsResizeInvoker(request *model.ListFlavorsResizeRequest) *ListFlavorsResizeInvoker {
	requestDef := GenReqDefForListFlavorsResize()
	return &ListFlavorsResizeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHistoryDatabase 查询指定时间点可恢复的库
//
// 查询指定时间点可恢复的库
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListHistoryDatabase(request *model.ListHistoryDatabaseRequest) (*model.ListHistoryDatabaseResponse, error) {
	requestDef := GenReqDefForListHistoryDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHistoryDatabaseResponse), nil
	}
}

// ListHistoryDatabaseInvoker 查询指定时间点可恢复的库
func (c *RdsClient) ListHistoryDatabaseInvoker(request *model.ListHistoryDatabaseRequest) *ListHistoryDatabaseInvoker {
	requestDef := GenReqDefForListHistoryDatabase()
	return &ListHistoryDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHistorySessions 查询历史会话
//
// 查询历史会话
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListHistorySessions(request *model.ListHistorySessionsRequest) (*model.ListHistorySessionsResponse, error) {
	requestDef := GenReqDefForListHistorySessions()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHistorySessionsResponse), nil
	}
}

// ListHistorySessionsInvoker 查询历史会话
func (c *RdsClient) ListHistorySessionsInvoker(request *model.ListHistorySessionsRequest) *ListHistorySessionsInvoker {
	requestDef := GenReqDefForListHistorySessions()
	return &ListHistorySessionsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHistoryTopSqls 查询历史TOP SQL（瞬时）
//
// 查询历史TOP SQL（瞬时）
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListHistoryTopSqls(request *model.ListHistoryTopSqlsRequest) (*model.ListHistoryTopSqlsResponse, error) {
	requestDef := GenReqDefForListHistoryTopSqls()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHistoryTopSqlsResponse), nil
	}
}

// ListHistoryTopSqlsInvoker 查询历史TOP SQL（瞬时）
func (c *RdsClient) ListHistoryTopSqlsInvoker(request *model.ListHistoryTopSqlsRequest) *ListHistoryTopSqlsInvoker {
	requestDef := GenReqDefForListHistoryTopSqls()
	return &ListHistoryTopSqlsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHistoryWaitEvents 查询历史等待事件
//
// 查询历史等待事件
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListHistoryWaitEvents(request *model.ListHistoryWaitEventsRequest) (*model.ListHistoryWaitEventsResponse, error) {
	requestDef := GenReqDefForListHistoryWaitEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHistoryWaitEventsResponse), nil
	}
}

// ListHistoryWaitEventsInvoker 查询历史等待事件
func (c *RdsClient) ListHistoryWaitEventsInvoker(request *model.ListHistoryWaitEventsRequest) *ListHistoryWaitEventsInvoker {
	requestDef := GenReqDefForListHistoryWaitEvents()
	return &ListHistoryWaitEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInspectionHistories 查询实例大版本升级检查历史
//
// 查询实例大版本升级检查历史。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInspectionHistories(request *model.ListInspectionHistoriesRequest) (*model.ListInspectionHistoriesResponse, error) {
	requestDef := GenReqDefForListInspectionHistories()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInspectionHistoriesResponse), nil
	}
}

// ListInspectionHistoriesInvoker 查询实例大版本升级检查历史
func (c *RdsClient) ListInspectionHistoriesInvoker(request *model.ListInspectionHistoriesRequest) *ListInspectionHistoriesInvoker {
	requestDef := GenReqDefForListInspectionHistories()
	return &ListInspectionHistoriesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceBackupSummary 获取实例备份概览列表
//
// 获取实例备份概览列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstanceBackupSummary(request *model.ListInstanceBackupSummaryRequest) (*model.ListInstanceBackupSummaryResponse, error) {
	requestDef := GenReqDefForListInstanceBackupSummary()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceBackupSummaryResponse), nil
	}
}

// ListInstanceBackupSummaryInvoker 获取实例备份概览列表
func (c *RdsClient) ListInstanceBackupSummaryInvoker(request *model.ListInstanceBackupSummaryRequest) *ListInstanceBackupSummaryInvoker {
	requestDef := GenReqDefForListInstanceBackupSummary()
	return &ListInstanceBackupSummaryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceDiagnosis 获取诊断后的实例数量
//
// 获取诊断后的实例数量
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstanceDiagnosis(request *model.ListInstanceDiagnosisRequest) (*model.ListInstanceDiagnosisResponse, error) {
	requestDef := GenReqDefForListInstanceDiagnosis()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceDiagnosisResponse), nil
	}
}

// ListInstanceDiagnosisInvoker 获取诊断后的实例数量
func (c *RdsClient) ListInstanceDiagnosisInvoker(request *model.ListInstanceDiagnosisRequest) *ListInstanceDiagnosisInvoker {
	requestDef := GenReqDefForListInstanceDiagnosis()
	return &ListInstanceDiagnosisInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceParamHistories 查询实例参数修改历史
//
// 实例参数修改历史。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstanceParamHistories(request *model.ListInstanceParamHistoriesRequest) (*model.ListInstanceParamHistoriesResponse, error) {
	requestDef := GenReqDefForListInstanceParamHistories()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceParamHistoriesResponse), nil
	}
}

// ListInstanceParamHistoriesInvoker 查询实例参数修改历史
func (c *RdsClient) ListInstanceParamHistoriesInvoker(request *model.ListInstanceParamHistoriesRequest) *ListInstanceParamHistoriesInvoker {
	requestDef := GenReqDefForListInstanceParamHistories()
	return &ListInstanceParamHistoriesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceTags 查询实例标签
//
// 查询实例标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstanceTags(request *model.ListInstanceTagsRequest) (*model.ListInstanceTagsResponse, error) {
	requestDef := GenReqDefForListInstanceTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceTagsResponse), nil
	}
}

// ListInstanceTagsInvoker 查询实例标签
func (c *RdsClient) ListInstanceTagsInvoker(request *model.ListInstanceTagsRequest) *ListInstanceTagsInvoker {
	requestDef := GenReqDefForListInstanceTags()
	return &ListInstanceTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstances 查询数据库实例列表
//
// 查询数据库实例列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstances(request *model.ListInstancesRequest) (*model.ListInstancesResponse, error) {
	requestDef := GenReqDefForListInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesResponse), nil
	}
}

// ListInstancesInvoker 查询数据库实例列表
func (c *RdsClient) ListInstancesInvoker(request *model.ListInstancesRequest) *ListInstancesInvoker {
	requestDef := GenReqDefForListInstances()
	return &ListInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstancesConfigurations 查询应用参数模版的实例列表
//
// 查询应用参数模版的实例列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstancesConfigurations(request *model.ListInstancesConfigurationsRequest) (*model.ListInstancesConfigurationsResponse, error) {
	requestDef := GenReqDefForListInstancesConfigurations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesConfigurationsResponse), nil
	}
}

// ListInstancesConfigurationsInvoker 查询应用参数模版的实例列表
func (c *RdsClient) ListInstancesConfigurationsInvoker(request *model.ListInstancesConfigurationsRequest) *ListInstancesConfigurationsInvoker {
	requestDef := GenReqDefForListInstancesConfigurations()
	return &ListInstancesConfigurationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstancesInfoDiagnosis 获取指定诊断项的诊断结果
//
// 获取指定诊断项的诊断结果
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstancesInfoDiagnosis(request *model.ListInstancesInfoDiagnosisRequest) (*model.ListInstancesInfoDiagnosisResponse, error) {
	requestDef := GenReqDefForListInstancesInfoDiagnosis()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesInfoDiagnosisResponse), nil
	}
}

// ListInstancesInfoDiagnosisInvoker 获取指定诊断项的诊断结果
func (c *RdsClient) ListInstancesInfoDiagnosisInvoker(request *model.ListInstancesInfoDiagnosisRequest) *ListInstancesInfoDiagnosisInvoker {
	requestDef := GenReqDefForListInstancesInfoDiagnosis()
	return &ListInstancesInfoDiagnosisInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstancesResourceMetrics 查询监控大盘列表
//
// 查询监控大盘列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstancesResourceMetrics(request *model.ListInstancesResourceMetricsRequest) (*model.ListInstancesResourceMetricsResponse, error) {
	requestDef := GenReqDefForListInstancesResourceMetrics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesResourceMetricsResponse), nil
	}
}

// ListInstancesResourceMetricsInvoker 查询监控大盘列表
func (c *RdsClient) ListInstancesResourceMetricsInvoker(request *model.ListInstancesResourceMetricsRequest) *ListInstancesResourceMetricsInvoker {
	requestDef := GenReqDefForListInstancesResourceMetrics()
	return &ListInstancesResourceMetricsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstancesSupportFastRestore 获取实例是否能使用极速恢复
//
// 批量获取实例是否能在库表恢复时使用极速恢复。
//
// - 调用接口前，您需要了解API 认证鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstancesSupportFastRestore(request *model.ListInstancesSupportFastRestoreRequest) (*model.ListInstancesSupportFastRestoreResponse, error) {
	requestDef := GenReqDefForListInstancesSupportFastRestore()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstancesSupportFastRestoreResponse), nil
	}
}

// ListInstancesSupportFastRestoreInvoker 获取实例是否能使用极速恢复
func (c *RdsClient) ListInstancesSupportFastRestoreInvoker(request *model.ListInstancesSupportFastRestoreRequest) *ListInstancesSupportFastRestoreInvoker {
	requestDef := GenReqDefForListInstancesSupportFastRestore()
	return &ListInstancesSupportFastRestoreInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListJobInfo 获取指定ID的任务信息
//
// 获取指定ID的任务信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListJobInfo(request *model.ListJobInfoRequest) (*model.ListJobInfoResponse, error) {
	requestDef := GenReqDefForListJobInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListJobInfoResponse), nil
	}
}

// ListJobInfoInvoker 获取指定ID的任务信息
func (c *RdsClient) ListJobInfoInvoker(request *model.ListJobInfoRequest) *ListJobInfoInvoker {
	requestDef := GenReqDefForListJobInfo()
	return &ListJobInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListJobInfoDetail 获取指定实例和时间范围的任务信息（SQL Server）
//
// 获取指定实例和时间范围的任务信息（SQL Server）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListJobInfoDetail(request *model.ListJobInfoDetailRequest) (*model.ListJobInfoDetailResponse, error) {
	requestDef := GenReqDefForListJobInfoDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListJobInfoDetailResponse), nil
	}
}

// ListJobInfoDetailInvoker 获取指定实例和时间范围的任务信息（SQL Server）
func (c *RdsClient) ListJobInfoDetailInvoker(request *model.ListJobInfoDetailRequest) *ListJobInfoDetailInvoker {
	requestDef := GenReqDefForListJobInfoDetail()
	return &ListJobInfoDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListLogLtsConfigs 获取LTS配置信息
//
// 获取LTS配置信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListLogLtsConfigs(request *model.ListLogLtsConfigsRequest) (*model.ListLogLtsConfigsResponse, error) {
	requestDef := GenReqDefForListLogLtsConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListLogLtsConfigsResponse), nil
	}
}

// ListLogLtsConfigsInvoker 获取LTS配置信息
func (c *RdsClient) ListLogLtsConfigsInvoker(request *model.ListLogLtsConfigsRequest) *ListLogLtsConfigsInvoker {
	requestDef := GenReqDefForListLogLtsConfigs()
	return &ListLogLtsConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMajorVersionFeature 查询版本支持特性
//
// 查询版本支持特性。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListMajorVersionFeature(request *model.ListMajorVersionFeatureRequest) (*model.ListMajorVersionFeatureResponse, error) {
	requestDef := GenReqDefForListMajorVersionFeature()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMajorVersionFeatureResponse), nil
	}
}

// ListMajorVersionFeatureInvoker 查询版本支持特性
func (c *RdsClient) ListMajorVersionFeatureInvoker(request *model.ListMajorVersionFeatureRequest) *ListMajorVersionFeatureInvoker {
	requestDef := GenReqDefForListMajorVersionFeature()
	return &ListMajorVersionFeatureInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOffSiteBackups 查询跨区域备份列表
//
// 查询跨区域备份列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListOffSiteBackups(request *model.ListOffSiteBackupsRequest) (*model.ListOffSiteBackupsResponse, error) {
	requestDef := GenReqDefForListOffSiteBackups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOffSiteBackupsResponse), nil
	}
}

// ListOffSiteBackupsInvoker 查询跨区域备份列表
func (c *RdsClient) ListOffSiteBackupsInvoker(request *model.ListOffSiteBackupsRequest) *ListOffSiteBackupsInvoker {
	requestDef := GenReqDefForListOffSiteBackups()
	return &ListOffSiteBackupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOffSiteInstances 查询跨区域备份实例列表
//
// 查询跨区域备份实例列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListOffSiteInstances(request *model.ListOffSiteInstancesRequest) (*model.ListOffSiteInstancesResponse, error) {
	requestDef := GenReqDefForListOffSiteInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOffSiteInstancesResponse), nil
	}
}

// ListOffSiteInstancesInvoker 查询跨区域备份实例列表
func (c *RdsClient) ListOffSiteInstancesInvoker(request *model.ListOffSiteInstancesRequest) *ListOffSiteInstancesInvoker {
	requestDef := GenReqDefForListOffSiteInstances()
	return &ListOffSiteInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOffSiteRestoreTimes 查询跨区域备份可恢复时间段
//
// 查询跨区域备份可恢复时间段。
// 如果您备份策略中的保存天数设置较长，建议您传入查询日期“date”。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListOffSiteRestoreTimes(request *model.ListOffSiteRestoreTimesRequest) (*model.ListOffSiteRestoreTimesResponse, error) {
	requestDef := GenReqDefForListOffSiteRestoreTimes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOffSiteRestoreTimesResponse), nil
	}
}

// ListOffSiteRestoreTimesInvoker 查询跨区域备份可恢复时间段
func (c *RdsClient) ListOffSiteRestoreTimesInvoker(request *model.ListOffSiteRestoreTimesRequest) *ListOffSiteRestoreTimesInvoker {
	requestDef := GenReqDefForListOffSiteRestoreTimes()
	return &ListOffSiteRestoreTimesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOperateRecord 查询指定实例的操作记录
//
// 查询指定实例的操作记录
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListOperateRecord(request *model.ListOperateRecordRequest) (*model.ListOperateRecordResponse, error) {
	requestDef := GenReqDefForListOperateRecord()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOperateRecordResponse), nil
	}
}

// ListOperateRecordInvoker 查询指定实例的操作记录
func (c *RdsClient) ListOperateRecordInvoker(request *model.ListOperateRecordRequest) *ListOperateRecordInvoker {
	requestDef := GenReqDefForListOperateRecord()
	return &ListOperateRecordInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPackLogInfos 查询binlog合并下载文件
//
// 查询binlog合并下载文件
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPackLogInfos(request *model.ListPackLogInfosRequest) (*model.ListPackLogInfosResponse, error) {
	requestDef := GenReqDefForListPackLogInfos()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPackLogInfosResponse), nil
	}
}

// ListPackLogInfosInvoker 查询binlog合并下载文件
func (c *RdsClient) ListPackLogInfosInvoker(request *model.ListPackLogInfosRequest) *ListPackLogInfosInvoker {
	requestDef := GenReqDefForListPackLogInfos()
	return &ListPackLogInfosInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlHbaInfo 查询实例的pg_hba.conf文件配置
//
// 查询实例的pg_hba.conf文件配置
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlHbaInfo(request *model.ListPostgresqlHbaInfoRequest) (*model.ListPostgresqlHbaInfoResponse, error) {
	requestDef := GenReqDefForListPostgresqlHbaInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlHbaInfoResponse), nil
	}
}

// ListPostgresqlHbaInfoInvoker 查询实例的pg_hba.conf文件配置
func (c *RdsClient) ListPostgresqlHbaInfoInvoker(request *model.ListPostgresqlHbaInfoRequest) *ListPostgresqlHbaInfoInvoker {
	requestDef := GenReqDefForListPostgresqlHbaInfo()
	return &ListPostgresqlHbaInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlHbaInfoHistory 查询实例的pg_hba.conf文件修改历史
//
// 查询实例的pg_hba.conf文件修改历史
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlHbaInfoHistory(request *model.ListPostgresqlHbaInfoHistoryRequest) (*model.ListPostgresqlHbaInfoHistoryResponse, error) {
	requestDef := GenReqDefForListPostgresqlHbaInfoHistory()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlHbaInfoHistoryResponse), nil
	}
}

// ListPostgresqlHbaInfoHistoryInvoker 查询实例的pg_hba.conf文件修改历史
func (c *RdsClient) ListPostgresqlHbaInfoHistoryInvoker(request *model.ListPostgresqlHbaInfoHistoryRequest) *ListPostgresqlHbaInfoHistoryInvoker {
	requestDef := GenReqDefForListPostgresqlHbaInfoHistory()
	return &ListPostgresqlHbaInfoHistoryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlListHistoryTables 查询指定时间点可恢复的表(PostgreSQL)
//
// 查询指定时间点可恢复的表(PostgreSQL)
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlListHistoryTables(request *model.ListPostgresqlListHistoryTablesRequest) (*model.ListPostgresqlListHistoryTablesResponse, error) {
	requestDef := GenReqDefForListPostgresqlListHistoryTables()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlListHistoryTablesResponse), nil
	}
}

// ListPostgresqlListHistoryTablesInvoker 查询指定时间点可恢复的表(PostgreSQL)
func (c *RdsClient) ListPostgresqlListHistoryTablesInvoker(request *model.ListPostgresqlListHistoryTablesRequest) *ListPostgresqlListHistoryTablesInvoker {
	requestDef := GenReqDefForListPostgresqlListHistoryTables()
	return &ListPostgresqlListHistoryTablesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPredefinedTag 查询预定义标签
//
// 查询预定义标签
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPredefinedTag(request *model.ListPredefinedTagRequest) (*model.ListPredefinedTagResponse, error) {
	requestDef := GenReqDefForListPredefinedTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPredefinedTagResponse), nil
	}
}

// ListPredefinedTagInvoker 查询预定义标签
func (c *RdsClient) ListPredefinedTagInvoker(request *model.ListPredefinedTagRequest) *ListPredefinedTagInvoker {
	requestDef := GenReqDefForListPredefinedTag()
	return &ListPredefinedTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProjectTags 查询项目标签
//
// 查询项目标签。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListProjectTags(request *model.ListProjectTagsRequest) (*model.ListProjectTagsResponse, error) {
	requestDef := GenReqDefForListProjectTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProjectTagsResponse), nil
	}
}

// ListProjectTagsInvoker 查询项目标签
func (c *RdsClient) ListProjectTagsInvoker(request *model.ListProjectTagsRequest) *ListProjectTagsInvoker {
	requestDef := GenReqDefForListProjectTags()
	return &ListProjectTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRdSforMySqlProxy 查询数据库代理信息列表
//
// 查询数据库代理信息列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRdSforMySqlProxy(request *model.ListRdSforMySqlProxyRequest) (*model.ListRdSforMySqlProxyResponse, error) {
	requestDef := GenReqDefForListRdSforMySqlProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRdSforMySqlProxyResponse), nil
	}
}

// ListRdSforMySqlProxyInvoker 查询数据库代理信息列表
func (c *RdsClient) ListRdSforMySqlProxyInvoker(request *model.ListRdSforMySqlProxyRequest) *ListRdSforMySqlProxyInvoker {
	requestDef := GenReqDefForListRdSforMySqlProxy()
	return &ListRdSforMySqlProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRdSforMysqlProxyFlavors 查询数据库代理规格信息
//
// 查询数据库代理规格信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRdSforMysqlProxyFlavors(request *model.ListRdSforMysqlProxyFlavorsRequest) (*model.ListRdSforMysqlProxyFlavorsResponse, error) {
	requestDef := GenReqDefForListRdSforMysqlProxyFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRdSforMysqlProxyFlavorsResponse), nil
	}
}

// ListRdSforMysqlProxyFlavorsInvoker 查询数据库代理规格信息
func (c *RdsClient) ListRdSforMysqlProxyFlavorsInvoker(request *model.ListRdSforMysqlProxyFlavorsRequest) *ListRdSforMysqlProxyFlavorsInvoker {
	requestDef := GenReqDefForListRdSforMysqlProxyFlavors()
	return &ListRdSforMysqlProxyFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListReadOnlyReplayDatabase 查询只读实例可恢复到主实例的库
//
// 查询只读实例可恢复到主实例的库
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListReadOnlyReplayDatabase(request *model.ListReadOnlyReplayDatabaseRequest) (*model.ListReadOnlyReplayDatabaseResponse, error) {
	requestDef := GenReqDefForListReadOnlyReplayDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListReadOnlyReplayDatabaseResponse), nil
	}
}

// ListReadOnlyReplayDatabaseInvoker 查询只读实例可恢复到主实例的库
func (c *RdsClient) ListReadOnlyReplayDatabaseInvoker(request *model.ListReadOnlyReplayDatabaseRequest) *ListReadOnlyReplayDatabaseInvoker {
	requestDef := GenReqDefForListReadOnlyReplayDatabase()
	return &ListReadOnlyReplayDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRecycleInstances 查询回收站
//
// 查询回收站实例信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRecycleInstances(request *model.ListRecycleInstancesRequest) (*model.ListRecycleInstancesResponse, error) {
	requestDef := GenReqDefForListRecycleInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRecycleInstancesResponse), nil
	}
}

// ListRecycleInstancesInvoker 查询回收站
func (c *RdsClient) ListRecycleInstancesInvoker(request *model.ListRecycleInstancesRequest) *ListRecycleInstancesInvoker {
	requestDef := GenReqDefForListRecycleInstances()
	return &ListRecycleInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRestoreTimes 查询可恢复时间段
//
// 查询可恢复时间段。
// 如果您备份策略中的保存天数设置较长，建议您传入查询日期“date”。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRestoreTimes(request *model.ListRestoreTimesRequest) (*model.ListRestoreTimesResponse, error) {
	requestDef := GenReqDefForListRestoreTimes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRestoreTimesResponse), nil
	}
}

// ListRestoreTimesInvoker 查询可恢复时间段
func (c *RdsClient) ListRestoreTimesInvoker(request *model.ListRestoreTimesRequest) *ListRestoreTimesInvoker {
	requestDef := GenReqDefForListRestoreTimes()
	return &ListRestoreTimesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRetainBackups 查询被删除实例保留的备份
//
// 查询被删除实例保留的备份
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRetainBackups(request *model.ListRetainBackupsRequest) (*model.ListRetainBackupsResponse, error) {
	requestDef := GenReqDefForListRetainBackups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRetainBackupsResponse), nil
	}
}

// ListRetainBackupsInvoker 查询被删除实例保留的备份
func (c *RdsClient) ListRetainBackupsInvoker(request *model.ListRetainBackupsRequest) *ListRetainBackupsInvoker {
	requestDef := GenReqDefForListRetainBackups()
	return &ListRetainBackupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduleEvents 查询事件列表
//
// 查询事件列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListScheduleEvents(request *model.ListScheduleEventsRequest) (*model.ListScheduleEventsResponse, error) {
	requestDef := GenReqDefForListScheduleEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduleEventsResponse), nil
	}
}

// ListScheduleEventsInvoker 查询事件列表
func (c *RdsClient) ListScheduleEventsInvoker(request *model.ListScheduleEventsRequest) *ListScheduleEventsInvoker {
	requestDef := GenReqDefForListScheduleEvents()
	return &ListScheduleEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduleTasks 查询定时任务列表
//
// 查询定时任务列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListScheduleTasks(request *model.ListScheduleTasksRequest) (*model.ListScheduleTasksResponse, error) {
	requestDef := GenReqDefForListScheduleTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduleTasksResponse), nil
	}
}

// ListScheduleTasksInvoker 查询定时任务列表
func (c *RdsClient) ListScheduleTasksInvoker(request *model.ListScheduleTasksRequest) *ListScheduleTasksInvoker {
	requestDef := GenReqDefForListScheduleTasks()
	return &ListScheduleTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListShareBackups 查询共享备份列表
//
// 查询共享备份列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListShareBackups(request *model.ListShareBackupsRequest) (*model.ListShareBackupsResponse, error) {
	requestDef := GenReqDefForListShareBackups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListShareBackupsResponse), nil
	}
}

// ListShareBackupsInvoker 查询共享备份列表
func (c *RdsClient) ListShareBackupsInvoker(request *model.ListShareBackupsRequest) *ListShareBackupsInvoker {
	requestDef := GenReqDefForListShareBackups()
	return &ListShareBackupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSimplifiedInstances 获取指定实例详情
//
// 获取指定实例详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSimplifiedInstances(request *model.ListSimplifiedInstancesRequest) (*model.ListSimplifiedInstancesResponse, error) {
	requestDef := GenReqDefForListSimplifiedInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSimplifiedInstancesResponse), nil
	}
}

// ListSimplifiedInstancesInvoker 获取指定实例详情
func (c *RdsClient) ListSimplifiedInstancesInvoker(request *model.ListSimplifiedInstancesRequest) *ListSimplifiedInstancesInvoker {
	requestDef := GenReqDefForListSimplifiedInstances()
	return &ListSimplifiedInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowLogFile 查询慢日志文件列表
//
// 查询慢日志文件列表。
// 调用该接口取到慢日志文件名后，可以调用接口/v3/{project_id}/instances/{instance_id}/slowlog-download 获取慢日志文件下载链接
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowLogFile(request *model.ListSlowLogFileRequest) (*model.ListSlowLogFileResponse, error) {
	requestDef := GenReqDefForListSlowLogFile()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowLogFileResponse), nil
	}
}

// ListSlowLogFileInvoker 查询慢日志文件列表
func (c *RdsClient) ListSlowLogFileInvoker(request *model.ListSlowLogFileRequest) *ListSlowLogFileInvoker {
	requestDef := GenReqDefForListSlowLogFile()
	return &ListSlowLogFileInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowLogStatisticsForLts 查询实例慢日志的统计数据
//
// 查询实例慢日志的统计数据。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowLogStatisticsForLts(request *model.ListSlowLogStatisticsForLtsRequest) (*model.ListSlowLogStatisticsForLtsResponse, error) {
	requestDef := GenReqDefForListSlowLogStatisticsForLts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowLogStatisticsForLtsResponse), nil
	}
}

// ListSlowLogStatisticsForLtsInvoker 查询实例慢日志的统计数据
func (c *RdsClient) ListSlowLogStatisticsForLtsInvoker(request *model.ListSlowLogStatisticsForLtsRequest) *ListSlowLogStatisticsForLtsInvoker {
	requestDef := GenReqDefForListSlowLogStatisticsForLts()
	return &ListSlowLogStatisticsForLtsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowLogs 查询数据库慢日志
//
// 查询数据库慢日志。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowLogs(request *model.ListSlowLogsRequest) (*model.ListSlowLogsResponse, error) {
	requestDef := GenReqDefForListSlowLogs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowLogsResponse), nil
	}
}

// ListSlowLogsInvoker 查询数据库慢日志
func (c *RdsClient) ListSlowLogsInvoker(request *model.ListSlowLogsRequest) *ListSlowLogsInvoker {
	requestDef := GenReqDefForListSlowLogs()
	return &ListSlowLogsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowLogsNew 查询数据库慢日志
//
// 查询数据库慢日志。(与原v3接口相比修改offset,符合华为云服务开放 API遵从性规范3.0)
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowLogsNew(request *model.ListSlowLogsNewRequest) (*model.ListSlowLogsNewResponse, error) {
	requestDef := GenReqDefForListSlowLogsNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowLogsNewResponse), nil
	}
}

// ListSlowLogsNewInvoker 查询数据库慢日志
func (c *RdsClient) ListSlowLogsNewInvoker(request *model.ListSlowLogsNewRequest) *ListSlowLogsNewInvoker {
	requestDef := GenReqDefForListSlowLogsNew()
	return &ListSlowLogsNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowlogForLts 查询实例的慢日志数据
//
// 查询实例的慢日志数据。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowlogForLts(request *model.ListSlowlogForLtsRequest) (*model.ListSlowlogForLtsResponse, error) {
	requestDef := GenReqDefForListSlowlogForLts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowlogForLtsResponse), nil
	}
}

// ListSlowlogForLtsInvoker 查询实例的慢日志数据
func (c *RdsClient) ListSlowlogForLtsInvoker(request *model.ListSlowlogForLtsRequest) *ListSlowlogForLtsInvoker {
	requestDef := GenReqDefForListSlowlogForLts()
	return &ListSlowlogForLtsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSlowlogStatistics 获取慢日志统计信息
//
// 获取慢日志统计信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSlowlogStatistics(request *model.ListSlowlogStatisticsRequest) (*model.ListSlowlogStatisticsResponse, error) {
	requestDef := GenReqDefForListSlowlogStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSlowlogStatisticsResponse), nil
	}
}

// ListSlowlogStatisticsInvoker 获取慢日志统计信息
func (c *RdsClient) ListSlowlogStatisticsInvoker(request *model.ListSlowlogStatisticsRequest) *ListSlowlogStatisticsInvoker {
	requestDef := GenReqDefForListSlowlogStatistics()
	return &ListSlowlogStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSmallVersion 查询小版本号
//
// 查询小版本号
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSmallVersion(request *model.ListSmallVersionRequest) (*model.ListSmallVersionResponse, error) {
	requestDef := GenReqDefForListSmallVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSmallVersionResponse), nil
	}
}

// ListSmallVersionInvoker 查询小版本号
func (c *RdsClient) ListSmallVersionInvoker(request *model.ListSmallVersionRequest) *ListSmallVersionInvoker {
	requestDef := GenReqDefForListSmallVersion()
	return &ListSmallVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSparseBackupPolicy 查询稀疏备份策略
//
// 查询稀疏备份策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSparseBackupPolicy(request *model.ListSparseBackupPolicyRequest) (*model.ListSparseBackupPolicyResponse, error) {
	requestDef := GenReqDefForListSparseBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSparseBackupPolicyResponse), nil
	}
}

// ListSparseBackupPolicyInvoker 查询稀疏备份策略
func (c *RdsClient) ListSparseBackupPolicyInvoker(request *model.ListSparseBackupPolicyRequest) *ListSparseBackupPolicyInvoker {
	requestDef := GenReqDefForListSparseBackupPolicy()
	return &ListSparseBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSqlLimit 查询SQL限流列表
//
// 查询SQL限流列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSqlLimit(request *model.ListSqlLimitRequest) (*model.ListSqlLimitResponse, error) {
	requestDef := GenReqDefForListSqlLimit()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSqlLimitResponse), nil
	}
}

// ListSqlLimitInvoker 查询SQL限流列表
func (c *RdsClient) ListSqlLimitInvoker(request *model.ListSqlLimitRequest) *ListSqlLimitInvoker {
	requestDef := GenReqDefForListSqlLimit()
	return &ListSqlLimitInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSslCertDownloadLink 获取SSL证书下载地址
//
// 获取SSL证书下载地址
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSslCertDownloadLink(request *model.ListSslCertDownloadLinkRequest) (*model.ListSslCertDownloadLinkResponse, error) {
	requestDef := GenReqDefForListSslCertDownloadLink()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSslCertDownloadLinkResponse), nil
	}
}

// ListSslCertDownloadLinkInvoker 获取SSL证书下载地址
func (c *RdsClient) ListSslCertDownloadLinkInvoker(request *model.ListSslCertDownloadLinkRequest) *ListSslCertDownloadLinkInvoker {
	requestDef := GenReqDefForListSslCertDownloadLink()
	return &ListSslCertDownloadLinkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListStorageTypes 查询数据库磁盘类型
//
// 查询数据库磁盘类型。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListStorageTypes(request *model.ListStorageTypesRequest) (*model.ListStorageTypesResponse, error) {
	requestDef := GenReqDefForListStorageTypes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListStorageTypesResponse), nil
	}
}

// ListStorageTypesInvoker 查询数据库磁盘类型
func (c *RdsClient) ListStorageTypesInvoker(request *model.ListStorageTypesRequest) *ListStorageTypesInvoker {
	requestDef := GenReqDefForListStorageTypes()
	return &ListStorageTypesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTasks 查询即时任务列表
//
// 查询即时任务列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListTasks(request *model.ListTasksRequest) (*model.ListTasksResponse, error) {
	requestDef := GenReqDefForListTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTasksResponse), nil
	}
}

// ListTasksInvoker 查询即时任务列表
func (c *RdsClient) ListTasksInvoker(request *model.ListTasksRequest) *ListTasksInvoker {
	requestDef := GenReqDefForListTasks()
	return &ListTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListTopSqls 查询TOP SQL相关信息
//
// 查询TOP SQL相关信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListTopSqls(request *model.ListTopSqlsRequest) (*model.ListTopSqlsResponse, error) {
	requestDef := GenReqDefForListTopSqls()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListTopSqlsResponse), nil
	}
}

// ListTopSqlsInvoker 查询TOP SQL相关信息
func (c *RdsClient) ListTopSqlsInvoker(request *model.ListTopSqlsRequest) *ListTopSqlsInvoker {
	requestDef := GenReqDefForListTopSqls()
	return &ListTopSqlsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUpdateBackupEnhancePolicy 查询高级备份策略
//
// 查询高级备份策略，可查看自定义稀疏备份等
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListUpdateBackupEnhancePolicy(request *model.ListUpdateBackupEnhancePolicyRequest) (*model.ListUpdateBackupEnhancePolicyResponse, error) {
	requestDef := GenReqDefForListUpdateBackupEnhancePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUpdateBackupEnhancePolicyResponse), nil
	}
}

// ListUpdateBackupEnhancePolicyInvoker 查询高级备份策略
func (c *RdsClient) ListUpdateBackupEnhancePolicyInvoker(request *model.ListUpdateBackupEnhancePolicyRequest) *ListUpdateBackupEnhancePolicyInvoker {
	requestDef := GenReqDefForListUpdateBackupEnhancePolicy()
	return &ListUpdateBackupEnhancePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListUpgradeHistories 查询实例大版本升级历史信息
//
// 查询实例大版本升级历史信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListUpgradeHistories(request *model.ListUpgradeHistoriesRequest) (*model.ListUpgradeHistoriesResponse, error) {
	requestDef := GenReqDefForListUpgradeHistories()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListUpgradeHistoriesResponse), nil
	}
}

// ListUpgradeHistoriesInvoker 查询实例大版本升级历史信息
func (c *RdsClient) ListUpgradeHistoriesInvoker(request *model.ListUpgradeHistoriesRequest) *ListUpgradeHistoriesInvoker {
	requestDef := GenReqDefForListUpgradeHistories()
	return &ListUpgradeHistoriesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListVolumeInfo 查询实例的磁盘信息
//
// 查询实例的磁盘信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListVolumeInfo(request *model.ListVolumeInfoRequest) (*model.ListVolumeInfoResponse, error) {
	requestDef := GenReqDefForListVolumeInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListVolumeInfoResponse), nil
	}
}

// ListVolumeInfoInvoker 查询实例的磁盘信息
func (c *RdsClient) ListVolumeInfoInvoker(request *model.ListVolumeInfoRequest) *ListVolumeInfoInvoker {
	requestDef := GenReqDefForListVolumeInfo()
	return &ListVolumeInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListXellogFiles 查询扩展日志文件列表
//
// 查询扩展日志文件列表。
// 查询扩展日志文件列表，可以调用接口/v3/{project_id}/instances/{instance_id}/xellog-download 获取扩展日志下载链接
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListXellogFiles(request *model.ListXellogFilesRequest) (*model.ListXellogFilesResponse, error) {
	requestDef := GenReqDefForListXellogFiles()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListXellogFilesResponse), nil
	}
}

// ListXellogFilesInvoker 查询扩展日志文件列表
func (c *RdsClient) ListXellogFilesInvoker(request *model.ListXellogFilesRequest) *ListXellogFilesInvoker {
	requestDef := GenReqDefForListXellogFiles()
	return &ListXellogFilesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// MigrateFollower 迁移主备实例的备机
//
// 迁移主备实例的备机
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) MigrateFollower(request *model.MigrateFollowerRequest) (*model.MigrateFollowerResponse, error) {
	requestDef := GenReqDefForMigrateFollower()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.MigrateFollowerResponse), nil
	}
}

// MigrateFollowerInvoker 迁移主备实例的备机
func (c *RdsClient) MigrateFollowerInvoker(request *model.MigrateFollowerRequest) *MigrateFollowerInvoker {
	requestDef := GenReqDefForMigrateFollower()
	return &MigrateFollowerInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyNewBackupEncrypt 设置备份加密开关
//
// 设置备份加密开关
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyNewBackupEncrypt(request *model.ModifyNewBackupEncryptRequest) (*model.ModifyNewBackupEncryptResponse, error) {
	requestDef := GenReqDefForModifyNewBackupEncrypt()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyNewBackupEncryptResponse), nil
	}
}

// ModifyNewBackupEncryptInvoker 设置备份加密开关
func (c *RdsClient) ModifyNewBackupEncryptInvoker(request *model.ModifyNewBackupEncryptRequest) *ModifyNewBackupEncryptInvoker {
	requestDef := GenReqDefForModifyNewBackupEncrypt()
	return &ModifyNewBackupEncryptInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyPostgresqlHbaConf 修改pg_hba.conf文件的单个或多个配置
//
// 修改/新增pg_hba.conf文件的单个或多个配置，以priority做唯一标识，priority不存在的新增，存在的修改
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyPostgresqlHbaConf(request *model.ModifyPostgresqlHbaConfRequest) (*model.ModifyPostgresqlHbaConfResponse, error) {
	requestDef := GenReqDefForModifyPostgresqlHbaConf()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyPostgresqlHbaConfResponse), nil
	}
}

// ModifyPostgresqlHbaConfInvoker 修改pg_hba.conf文件的单个或多个配置
func (c *RdsClient) ModifyPostgresqlHbaConfInvoker(request *model.ModifyPostgresqlHbaConfRequest) *ModifyPostgresqlHbaConfInvoker {
	requestDef := GenReqDefForModifyPostgresqlHbaConf()
	return &ModifyPostgresqlHbaConfInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyRdSforMySqlProxyRouteMode 设置读写分离路由模式
//
// 设置读写分离路由模式。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyRdSforMySqlProxyRouteMode(request *model.ModifyRdSforMySqlProxyRouteModeRequest) (*model.ModifyRdSforMySqlProxyRouteModeResponse, error) {
	requestDef := GenReqDefForModifyRdSforMySqlProxyRouteMode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyRdSforMySqlProxyRouteModeResponse), nil
	}
}

// ModifyRdSforMySqlProxyRouteModeInvoker 设置读写分离路由模式
func (c *RdsClient) ModifyRdSforMySqlProxyRouteModeInvoker(request *model.ModifyRdSforMySqlProxyRouteModeRequest) *ModifyRdSforMySqlProxyRouteModeInvoker {
	requestDef := GenReqDefForModifyRdSforMySqlProxyRouteMode()
	return &ModifyRdSforMySqlProxyRouteModeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// NotifyReplaceNode 备机顶替只读节点
//
// 备机顶替只读节点。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) NotifyReplaceNode(request *model.NotifyReplaceNodeRequest) (*model.NotifyReplaceNodeResponse, error) {
	requestDef := GenReqDefForNotifyReplaceNode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.NotifyReplaceNodeResponse), nil
	}
}

// NotifyReplaceNodeInvoker 备机顶替只读节点
func (c *RdsClient) NotifyReplaceNodeInvoker(request *model.NotifyReplaceNodeRequest) *NotifyReplaceNodeInvoker {
	requestDef := GenReqDefForNotifyReplaceNode()
	return &NotifyReplaceNodeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// QueryNewBackupEncryption 查询未加密实例是否打开备份加密开关
//
// 查询未加密实例是否打开备份加密开关
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) QueryNewBackupEncryption(request *model.QueryNewBackupEncryptionRequest) (*model.QueryNewBackupEncryptionResponse, error) {
	requestDef := GenReqDefForQueryNewBackupEncryption()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.QueryNewBackupEncryptionResponse), nil
	}
}

// QueryNewBackupEncryptionInvoker 查询未加密实例是否打开备份加密开关
func (c *RdsClient) QueryNewBackupEncryptionInvoker(request *model.QueryNewBackupEncryptionRequest) *QueryNewBackupEncryptionInvoker {
	requestDef := GenReqDefForQueryNewBackupEncryption()
	return &QueryNewBackupEncryptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetConfiguration 重置自定义参数模板
//
// 重置自定义参数模板
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ResetConfiguration(request *model.ResetConfigurationRequest) (*model.ResetConfigurationResponse, error) {
	requestDef := GenReqDefForResetConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetConfigurationResponse), nil
	}
}

// ResetConfigurationInvoker 重置自定义参数模板
func (c *RdsClient) ResetConfigurationInvoker(request *model.ResetConfigurationRequest) *ResetConfigurationInvoker {
	requestDef := GenReqDefForResetConfiguration()
	return &ResetConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreExistInstance 恢复到已有实例
//
// 恢复到已有实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestoreExistInstance(request *model.RestoreExistInstanceRequest) (*model.RestoreExistInstanceResponse, error) {
	requestDef := GenReqDefForRestoreExistInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreExistInstanceResponse), nil
	}
}

// RestoreExistInstanceInvoker 恢复到已有实例
func (c *RdsClient) RestoreExistInstanceInvoker(request *model.RestoreExistInstanceRequest) *RestoreExistInstanceInvoker {
	requestDef := GenReqDefForRestoreExistInstance()
	return &RestoreExistInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreLogReplayDatabase 延迟库只读，恢复库到主实例
//
// 延迟库只读，恢复库到主实例
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestoreLogReplayDatabase(request *model.RestoreLogReplayDatabaseRequest) (*model.RestoreLogReplayDatabaseResponse, error) {
	requestDef := GenReqDefForRestoreLogReplayDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreLogReplayDatabaseResponse), nil
	}
}

// RestoreLogReplayDatabaseInvoker 延迟库只读，恢复库到主实例
func (c *RdsClient) RestoreLogReplayDatabaseInvoker(request *model.RestoreLogReplayDatabaseRequest) *RestoreLogReplayDatabaseInvoker {
	requestDef := GenReqDefForRestoreLogReplayDatabase()
	return &RestoreLogReplayDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreTables 表级时间点恢复(MySQL)
//
// 表级时间点恢复(MySQL)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestoreTables(request *model.RestoreTablesRequest) (*model.RestoreTablesResponse, error) {
	requestDef := GenReqDefForRestoreTables()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreTablesResponse), nil
	}
}

// RestoreTablesInvoker 表级时间点恢复(MySQL)
func (c *RdsClient) RestoreTablesInvoker(request *model.RestoreTablesRequest) *RestoreTablesInvoker {
	requestDef := GenReqDefForRestoreTables()
	return &RestoreTablesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreTablesNew 表级时间点恢复(MySQL)
//
// 表级时间点恢复(MySQL)。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestoreTablesNew(request *model.RestoreTablesNewRequest) (*model.RestoreTablesNewResponse, error) {
	requestDef := GenReqDefForRestoreTablesNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreTablesNewResponse), nil
	}
}

// RestoreTablesNewInvoker 表级时间点恢复(MySQL)
func (c *RdsClient) RestoreTablesNewInvoker(request *model.RestoreTablesNewRequest) *RestoreTablesNewInvoker {
	requestDef := GenReqDefForRestoreTablesNew()
	return &RestoreTablesNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreToExistingInstance 恢复到已有实例
//
// 恢复到已有实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestoreToExistingInstance(request *model.RestoreToExistingInstanceRequest) (*model.RestoreToExistingInstanceResponse, error) {
	requestDef := GenReqDefForRestoreToExistingInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreToExistingInstanceResponse), nil
	}
}

// RestoreToExistingInstanceInvoker 恢复到已有实例
func (c *RdsClient) RestoreToExistingInstanceInvoker(request *model.RestoreToExistingInstanceRequest) *RestoreToExistingInstanceInvoker {
	requestDef := GenReqDefForRestoreToExistingInstance()
	return &RestoreToExistingInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetAuditlogPolicy 设置审计日志策略
//
// 设置审计日志策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetAuditlogPolicy(request *model.SetAuditlogPolicyRequest) (*model.SetAuditlogPolicyResponse, error) {
	requestDef := GenReqDefForSetAuditlogPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetAuditlogPolicyResponse), nil
	}
}

// SetAuditlogPolicyInvoker 设置审计日志策略
func (c *RdsClient) SetAuditlogPolicyInvoker(request *model.SetAuditlogPolicyRequest) *SetAuditlogPolicyInvoker {
	requestDef := GenReqDefForSetAuditlogPolicy()
	return &SetAuditlogPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetAutoEnlargePolicy 设置自动扩容策略
//
// 设置实例存储空间自动扩容策略，按扩容量扣除存储费用。
// 可用存储空间小于设置值或者10GB时，自动扩容当前存储空间的15%（非10倍数向上取整，账户余额不足，会导致自动扩容失败）。
// 设置只读实例自动扩容与主实例自动扩容互不影响，对只读实例设置自动扩容时，可选择大于或等于主实例的存储空间。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetAutoEnlargePolicy(request *model.SetAutoEnlargePolicyRequest) (*model.SetAutoEnlargePolicyResponse, error) {
	requestDef := GenReqDefForSetAutoEnlargePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetAutoEnlargePolicyResponse), nil
	}
}

// SetAutoEnlargePolicyInvoker 设置自动扩容策略
func (c *RdsClient) SetAutoEnlargePolicyInvoker(request *model.SetAutoEnlargePolicyRequest) *SetAutoEnlargePolicyInvoker {
	requestDef := GenReqDefForSetAutoEnlargePolicy()
	return &SetAutoEnlargePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetAutoScalingPolicy 修改自动变配策略
//
// 修改自动变配的策略，包括自动升配和降配。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetAutoScalingPolicy(request *model.SetAutoScalingPolicyRequest) (*model.SetAutoScalingPolicyResponse, error) {
	requestDef := GenReqDefForSetAutoScalingPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetAutoScalingPolicyResponse), nil
	}
}

// SetAutoScalingPolicyInvoker 修改自动变配策略
func (c *RdsClient) SetAutoScalingPolicyInvoker(request *model.SetAutoScalingPolicyRequest) *SetAutoScalingPolicyInvoker {
	requestDef := GenReqDefForSetAutoScalingPolicy()
	return &SetAutoScalingPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetAutoUpgradePolicy 设置实例内核小版本自动升级策略
//
// 设置实例内核小版本自动升级策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetAutoUpgradePolicy(request *model.SetAutoUpgradePolicyRequest) (*model.SetAutoUpgradePolicyResponse, error) {
	requestDef := GenReqDefForSetAutoUpgradePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetAutoUpgradePolicyResponse), nil
	}
}

// SetAutoUpgradePolicyInvoker 设置实例内核小版本自动升级策略
func (c *RdsClient) SetAutoUpgradePolicyInvoker(request *model.SetAutoUpgradePolicyRequest) *SetAutoUpgradePolicyInvoker {
	requestDef := GenReqDefForSetAutoUpgradePolicy()
	return &SetAutoUpgradePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetBackupPolicy 设置自动备份策略
//
// 设置自动备份策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetBackupPolicy(request *model.SetBackupPolicyRequest) (*model.SetBackupPolicyResponse, error) {
	requestDef := GenReqDefForSetBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetBackupPolicyResponse), nil
	}
}

// SetBackupPolicyInvoker 设置自动备份策略
func (c *RdsClient) SetBackupPolicyInvoker(request *model.SetBackupPolicyRequest) *SetBackupPolicyInvoker {
	requestDef := GenReqDefForSetBackupPolicy()
	return &SetBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetBackupRetainPolicy 设置备份保留策略
//
// 设置备份保留策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetBackupRetainPolicy(request *model.SetBackupRetainPolicyRequest) (*model.SetBackupRetainPolicyResponse, error) {
	requestDef := GenReqDefForSetBackupRetainPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetBackupRetainPolicyResponse), nil
	}
}

// SetBackupRetainPolicyInvoker 设置备份保留策略
func (c *RdsClient) SetBackupRetainPolicyInvoker(request *model.SetBackupRetainPolicyRequest) *SetBackupRetainPolicyInvoker {
	requestDef := GenReqDefForSetBackupRetainPolicy()
	return &SetBackupRetainPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetBinlogClearPolicy 设置binlog本地保留时长
//
// 修改指定实例的binlog本地保留时长。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetBinlogClearPolicy(request *model.SetBinlogClearPolicyRequest) (*model.SetBinlogClearPolicyResponse, error) {
	requestDef := GenReqDefForSetBinlogClearPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetBinlogClearPolicyResponse), nil
	}
}

// SetBinlogClearPolicyInvoker 设置binlog本地保留时长
func (c *RdsClient) SetBinlogClearPolicyInvoker(request *model.SetBinlogClearPolicyRequest) *SetBinlogClearPolicyInvoker {
	requestDef := GenReqDefForSetBinlogClearPolicy()
	return &SetBinlogClearPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetInstancesProxyRestart 重启数据库代理
//
// 重启数据库代理。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetInstancesProxyRestart(request *model.SetInstancesProxyRestartRequest) (*model.SetInstancesProxyRestartResponse, error) {
	requestDef := GenReqDefForSetInstancesProxyRestart()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetInstancesProxyRestartResponse), nil
	}
}

// SetInstancesProxyRestartInvoker 重启数据库代理
func (c *RdsClient) SetInstancesProxyRestartInvoker(request *model.SetInstancesProxyRestartRequest) *SetInstancesProxyRestartInvoker {
	requestDef := GenReqDefForSetInstancesProxyRestart()
	return &SetInstancesProxyRestartInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetLogLtsConfigs 关联LTS配置信息
//
// 关联LTS配置信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetLogLtsConfigs(request *model.SetLogLtsConfigsRequest) (*model.SetLogLtsConfigsResponse, error) {
	requestDef := GenReqDefForSetLogLtsConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetLogLtsConfigsResponse), nil
	}
}

// SetLogLtsConfigsInvoker 关联LTS配置信息
func (c *RdsClient) SetLogLtsConfigsInvoker(request *model.SetLogLtsConfigsRequest) *SetLogLtsConfigsInvoker {
	requestDef := GenReqDefForSetLogLtsConfigs()
	return &SetLogLtsConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetOffSiteBackupPolicy 设置跨区域备份策略
//
// 设置跨区域备份策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetOffSiteBackupPolicy(request *model.SetOffSiteBackupPolicyRequest) (*model.SetOffSiteBackupPolicyResponse, error) {
	requestDef := GenReqDefForSetOffSiteBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetOffSiteBackupPolicyResponse), nil
	}
}

// SetOffSiteBackupPolicyInvoker 设置跨区域备份策略
func (c *RdsClient) SetOffSiteBackupPolicyInvoker(request *model.SetOffSiteBackupPolicyRequest) *SetOffSiteBackupPolicyInvoker {
	requestDef := GenReqDefForSetOffSiteBackupPolicy()
	return &SetOffSiteBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetRdsDBFaultPolicy 设置内核故障的处理策略
//
// 设置内核故障的处理策略：优先切换或优先修复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetRdsDBFaultPolicy(request *model.SetRdsDbFaultPolicyRequest) (*model.SetRdsDbFaultPolicyResponse, error) {
	requestDef := GenReqDefForSetRdsDBFaultPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetRdsDbFaultPolicyResponse), nil
	}
}

// SetRdsDBFaultPolicyInvoker 设置内核故障的处理策略
func (c *RdsClient) SetRdsDBFaultPolicyInvoker(request *model.SetRdsDbFaultPolicyRequest) *SetRdsDBFaultPolicyInvoker {
	requestDef := GenReqDefForSetRdsDBFaultPolicy()
	return &SetRdsDBFaultPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetSecondLevelMonitor 设置秒级监控策略
//
// 设置实例秒级监控策略，约五分钟后生效，对于1秒监控和5秒监控，计费方式为按需付费（每小时扣费一次）。
// 设置只读实例秒级监控与主实例互不影响。
// 规格变更到4U以下的实例，秒级监控功能会自动关闭。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetSecondLevelMonitor(request *model.SetSecondLevelMonitorRequest) (*model.SetSecondLevelMonitorResponse, error) {
	requestDef := GenReqDefForSetSecondLevelMonitor()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetSecondLevelMonitorResponse), nil
	}
}

// SetSecondLevelMonitorInvoker 设置秒级监控策略
func (c *RdsClient) SetSecondLevelMonitorInvoker(request *model.SetSecondLevelMonitorRequest) *SetSecondLevelMonitorInvoker {
	requestDef := GenReqDefForSetSecondLevelMonitor()
	return &SetSecondLevelMonitorInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetSecurityGroup 修改安全组
//
// 修改安全组
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetSecurityGroup(request *model.SetSecurityGroupRequest) (*model.SetSecurityGroupResponse, error) {
	requestDef := GenReqDefForSetSecurityGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetSecurityGroupResponse), nil
	}
}

// SetSecurityGroupInvoker 修改安全组
func (c *RdsClient) SetSecurityGroupInvoker(request *model.SetSecurityGroupRequest) *SetSecurityGroupInvoker {
	requestDef := GenReqDefForSetSecurityGroup()
	return &SetSecurityGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetSensitiveSlowLog 慢日志敏感信息的开关
//
// V3慢日志敏感信息的开关
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetSensitiveSlowLog(request *model.SetSensitiveSlowLogRequest) (*model.SetSensitiveSlowLogResponse, error) {
	requestDef := GenReqDefForSetSensitiveSlowLog()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetSensitiveSlowLogResponse), nil
	}
}

// SetSensitiveSlowLogInvoker 慢日志敏感信息的开关
func (c *RdsClient) SetSensitiveSlowLogInvoker(request *model.SetSensitiveSlowLogRequest) *SetSensitiveSlowLogInvoker {
	requestDef := GenReqDefForSetSensitiveSlowLog()
	return &SetSensitiveSlowLogInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetTransferPolicy 设置自动转储策略
//
// 设置自动转储策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetTransferPolicy(request *model.SetTransferPolicyRequest) (*model.SetTransferPolicyResponse, error) {
	requestDef := GenReqDefForSetTransferPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetTransferPolicyResponse), nil
	}
}

// SetTransferPolicyInvoker 设置自动转储策略
func (c *RdsClient) SetTransferPolicyInvoker(request *model.SetTransferPolicyRequest) *SetTransferPolicyInvoker {
	requestDef := GenReqDefForSetTransferPolicy()
	return &SetTransferPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAuditlogDownloadLink 生成审计日志下载链接
//
// 生成审计日志下载链接。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAuditlogDownloadLink(request *model.ShowAuditlogDownloadLinkRequest) (*model.ShowAuditlogDownloadLinkResponse, error) {
	requestDef := GenReqDefForShowAuditlogDownloadLink()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAuditlogDownloadLinkResponse), nil
	}
}

// ShowAuditlogDownloadLinkInvoker 生成审计日志下载链接
func (c *RdsClient) ShowAuditlogDownloadLinkInvoker(request *model.ShowAuditlogDownloadLinkRequest) *ShowAuditlogDownloadLinkInvoker {
	requestDef := GenReqDefForShowAuditlogDownloadLink()
	return &ShowAuditlogDownloadLinkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAuditlogPolicy 查询审计日志策略
//
// 查询审计日志策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAuditlogPolicy(request *model.ShowAuditlogPolicyRequest) (*model.ShowAuditlogPolicyResponse, error) {
	requestDef := GenReqDefForShowAuditlogPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAuditlogPolicyResponse), nil
	}
}

// ShowAuditlogPolicyInvoker 查询审计日志策略
func (c *RdsClient) ShowAuditlogPolicyInvoker(request *model.ShowAuditlogPolicyRequest) *ShowAuditlogPolicyInvoker {
	requestDef := GenReqDefForShowAuditlogPolicy()
	return &ShowAuditlogPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAutoEnlargePolicy 查询自动扩容策略
//
// 查询实例存储空间自动扩容策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAutoEnlargePolicy(request *model.ShowAutoEnlargePolicyRequest) (*model.ShowAutoEnlargePolicyResponse, error) {
	requestDef := GenReqDefForShowAutoEnlargePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAutoEnlargePolicyResponse), nil
	}
}

// ShowAutoEnlargePolicyInvoker 查询自动扩容策略
func (c *RdsClient) ShowAutoEnlargePolicyInvoker(request *model.ShowAutoEnlargePolicyRequest) *ShowAutoEnlargePolicyInvoker {
	requestDef := GenReqDefForShowAutoEnlargePolicy()
	return &ShowAutoEnlargePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAutoUpgradePolicy 查询实例内核小版本自动升级策略
//
// 查询实例内核小版本自动升级策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAutoUpgradePolicy(request *model.ShowAutoUpgradePolicyRequest) (*model.ShowAutoUpgradePolicyResponse, error) {
	requestDef := GenReqDefForShowAutoUpgradePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAutoUpgradePolicyResponse), nil
	}
}

// ShowAutoUpgradePolicyInvoker 查询实例内核小版本自动升级策略
func (c *RdsClient) ShowAutoUpgradePolicyInvoker(request *model.ShowAutoUpgradePolicyRequest) *ShowAutoUpgradePolicyInvoker {
	requestDef := GenReqDefForShowAutoUpgradePolicy()
	return &ShowAutoUpgradePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAvailableBuildDrInstance 查询可用于搭建容灾的主实例或灾备实例
//
// 查询可用于搭建容灾的主实例或灾备实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAvailableBuildDrInstance(request *model.ShowAvailableBuildDrInstanceRequest) (*model.ShowAvailableBuildDrInstanceResponse, error) {
	requestDef := GenReqDefForShowAvailableBuildDrInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAvailableBuildDrInstanceResponse), nil
	}
}

// ShowAvailableBuildDrInstanceInvoker 查询可用于搭建容灾的主实例或灾备实例
func (c *RdsClient) ShowAvailableBuildDrInstanceInvoker(request *model.ShowAvailableBuildDrInstanceRequest) *ShowAvailableBuildDrInstanceInvoker {
	requestDef := GenReqDefForShowAvailableBuildDrInstance()
	return &ShowAvailableBuildDrInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAvailableCorsVpcs 查询云耀实例的VPC服务信息
//
// 查询云耀实例的VPC服务信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAvailableCorsVpcs(request *model.ShowAvailableCorsVpcsRequest) (*model.ShowAvailableCorsVpcsResponse, error) {
	requestDef := GenReqDefForShowAvailableCorsVpcs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAvailableCorsVpcsResponse), nil
	}
}

// ShowAvailableCorsVpcsInvoker 查询云耀实例的VPC服务信息
func (c *RdsClient) ShowAvailableCorsVpcsInvoker(request *model.ShowAvailableCorsVpcsRequest) *ShowAvailableCorsVpcsInvoker {
	requestDef := GenReqDefForShowAvailableCorsVpcs()
	return &ShowAvailableCorsVpcsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAvailableVersion 查询实例可升级的目标版本
//
// 查询实例可升级的目标版本
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAvailableVersion(request *model.ShowAvailableVersionRequest) (*model.ShowAvailableVersionResponse, error) {
	requestDef := GenReqDefForShowAvailableVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAvailableVersionResponse), nil
	}
}

// ShowAvailableVersionInvoker 查询实例可升级的目标版本
func (c *RdsClient) ShowAvailableVersionInvoker(request *model.ShowAvailableVersionRequest) *ShowAvailableVersionInvoker {
	requestDef := GenReqDefForShowAvailableVersion()
	return &ShowAvailableVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupConfig 查询实例备份方式（PostgreSQL）
//
// 查询备份管理配置接口。目前支持查询备份方式。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupConfig(request *model.ShowBackupConfigRequest) (*model.ShowBackupConfigResponse, error) {
	requestDef := GenReqDefForShowBackupConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupConfigResponse), nil
	}
}

// ShowBackupConfigInvoker 查询实例备份方式（PostgreSQL）
func (c *RdsClient) ShowBackupConfigInvoker(request *model.ShowBackupConfigRequest) *ShowBackupConfigInvoker {
	requestDef := GenReqDefForShowBackupConfig()
	return &ShowBackupConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupDownloadLink 获取备份下载链接
//
// 获取备份下载链接。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupDownloadLink(request *model.ShowBackupDownloadLinkRequest) (*model.ShowBackupDownloadLinkResponse, error) {
	requestDef := GenReqDefForShowBackupDownloadLink()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupDownloadLinkResponse), nil
	}
}

// ShowBackupDownloadLinkInvoker 获取备份下载链接
func (c *RdsClient) ShowBackupDownloadLinkInvoker(request *model.ShowBackupDownloadLinkRequest) *ShowBackupDownloadLinkInvoker {
	requestDef := GenReqDefForShowBackupDownloadLink()
	return &ShowBackupDownloadLinkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupPolicy 查询自动备份策略
//
// 查询自动备份策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupPolicy(request *model.ShowBackupPolicyRequest) (*model.ShowBackupPolicyResponse, error) {
	requestDef := GenReqDefForShowBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupPolicyResponse), nil
	}
}

// ShowBackupPolicyInvoker 查询自动备份策略
func (c *RdsClient) ShowBackupPolicyInvoker(request *model.ShowBackupPolicyRequest) *ShowBackupPolicyInvoker {
	requestDef := GenReqDefForShowBackupPolicy()
	return &ShowBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupRetainPolicy 查询备份保留策略
//
// 查询备份保留策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupRetainPolicy(request *model.ShowBackupRetainPolicyRequest) (*model.ShowBackupRetainPolicyResponse, error) {
	requestDef := GenReqDefForShowBackupRetainPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupRetainPolicyResponse), nil
	}
}

// ShowBackupRetainPolicyInvoker 查询备份保留策略
func (c *RdsClient) ShowBackupRetainPolicyInvoker(request *model.ShowBackupRetainPolicyRequest) *ShowBackupRetainPolicyInvoker {
	requestDef := GenReqDefForShowBackupRetainPolicy()
	return &ShowBackupRetainPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupUsage 查询备份用量总览
//
// 查询备份用量总览
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupUsage(request *model.ShowBackupUsageRequest) (*model.ShowBackupUsageResponse, error) {
	requestDef := GenReqDefForShowBackupUsage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupUsageResponse), nil
	}
}

// ShowBackupUsageInvoker 查询备份用量总览
func (c *RdsClient) ShowBackupUsageInvoker(request *model.ShowBackupUsageRequest) *ShowBackupUsageInvoker {
	requestDef := GenReqDefForShowBackupUsage()
	return &ShowBackupUsageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupUsageAlarmConfig 查询备份空间告警配置
//
// 查询备份空间告警配置，未配置时返回默认值。告警关闭时仅返回alarm_enabled字段。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupUsageAlarmConfig(request *model.ShowBackupUsageAlarmConfigRequest) (*model.ShowBackupUsageAlarmConfigResponse, error) {
	requestDef := GenReqDefForShowBackupUsageAlarmConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupUsageAlarmConfigResponse), nil
	}
}

// ShowBackupUsageAlarmConfigInvoker 查询备份空间告警配置
func (c *RdsClient) ShowBackupUsageAlarmConfigInvoker(request *model.ShowBackupUsageAlarmConfigRequest) *ShowBackupUsageAlarmConfigInvoker {
	requestDef := GenReqDefForShowBackupUsageAlarmConfig()
	return &ShowBackupUsageAlarmConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupUsageExceededInstances 查询备份空间超阈值实例列表
//
// 查询当前项目和账号下备份空间使用量超过告警阈值的实例列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBackupUsageExceededInstances(request *model.ShowBackupUsageExceededInstancesRequest) (*model.ShowBackupUsageExceededInstancesResponse, error) {
	requestDef := GenReqDefForShowBackupUsageExceededInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupUsageExceededInstancesResponse), nil
	}
}

// ShowBackupUsageExceededInstancesInvoker 查询备份空间超阈值实例列表
func (c *RdsClient) ShowBackupUsageExceededInstancesInvoker(request *model.ShowBackupUsageExceededInstancesRequest) *ShowBackupUsageExceededInstancesInvoker {
	requestDef := GenReqDefForShowBackupUsageExceededInstances()
	return &ShowBackupUsageExceededInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBinlogClearPolicy 获取binlog本地保留时长
//
// 查寻指定实例的binlog本地保留时长。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowBinlogClearPolicy(request *model.ShowBinlogClearPolicyRequest) (*model.ShowBinlogClearPolicyResponse, error) {
	requestDef := GenReqDefForShowBinlogClearPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBinlogClearPolicyResponse), nil
	}
}

// ShowBinlogClearPolicyInvoker 获取binlog本地保留时长
func (c *RdsClient) ShowBinlogClearPolicyInvoker(request *model.ShowBinlogClearPolicyRequest) *ShowBinlogClearPolicyInvoker {
	requestDef := GenReqDefForShowBinlogClearPolicy()
	return &ShowBinlogClearPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowConfiguration 获取指定参数模板的参数
//
// 获取指定参数模板的参数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowConfiguration(request *model.ShowConfigurationRequest) (*model.ShowConfigurationResponse, error) {
	requestDef := GenReqDefForShowConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowConfigurationResponse), nil
	}
}

// ShowConfigurationInvoker 获取指定参数模板的参数
func (c *RdsClient) ShowConfigurationInvoker(request *model.ShowConfigurationRequest) *ShowConfigurationInvoker {
	requestDef := GenReqDefForShowConfiguration()
	return &ShowConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDatabaseLevelDatabase 查询库级备份包含的库
//
// 查询库级备份包含的库
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDatabaseLevelDatabase(request *model.ShowDatabaseLevelDatabaseRequest) (*model.ShowDatabaseLevelDatabaseResponse, error) {
	requestDef := GenReqDefForShowDatabaseLevelDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDatabaseLevelDatabaseResponse), nil
	}
}

// ShowDatabaseLevelDatabaseInvoker 查询库级备份包含的库
func (c *RdsClient) ShowDatabaseLevelDatabaseInvoker(request *model.ShowDatabaseLevelDatabaseRequest) *ShowDatabaseLevelDatabaseInvoker {
	requestDef := GenReqDefForShowDatabaseLevelDatabase()
	return &ShowDatabaseLevelDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDnsName 查询实例ipv6域名。
//
// 查询实例ipv6域名。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDnsName(request *model.ShowDnsNameRequest) (*model.ShowDnsNameResponse, error) {
	requestDef := GenReqDefForShowDnsName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDnsNameResponse), nil
	}
}

// ShowDnsNameInvoker 查询实例ipv6域名。
func (c *RdsClient) ShowDnsNameInvoker(request *model.ShowDnsNameRequest) *ShowDnsNameInvoker {
	requestDef := GenReqDefForShowDnsName()
	return &ShowDnsNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDomainName 查询实例ipv4域名
//
// 查询实例ipv4域名
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDomainName(request *model.ShowDomainNameRequest) (*model.ShowDomainNameResponse, error) {
	requestDef := GenReqDefForShowDomainName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDomainNameResponse), nil
	}
}

// ShowDomainNameInvoker 查询实例ipv4域名
func (c *RdsClient) ShowDomainNameInvoker(request *model.ShowDomainNameRequest) *ShowDomainNameInvoker {
	requestDef := GenReqDefForShowDomainName()
	return &ShowDomainNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDrReplicaStatus 查询跨云容灾复制状态
//
// 建立跨云容灾关系后，查询主实例和灾备实例间的复制状态及延迟。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDrReplicaStatus(request *model.ShowDrReplicaStatusRequest) (*model.ShowDrReplicaStatusResponse, error) {
	requestDef := GenReqDefForShowDrReplicaStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDrReplicaStatusResponse), nil
	}
}

// ShowDrReplicaStatusInvoker 查询跨云容灾复制状态
func (c *RdsClient) ShowDrReplicaStatusInvoker(request *model.ShowDrReplicaStatusRequest) *ShowDrReplicaStatusInvoker {
	requestDef := GenReqDefForShowDrReplicaStatus()
	return &ShowDrReplicaStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDrsJobName 查询实例的drs任务名称
//
// 查询实例的drs任务名称
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDrsJobName(request *model.ShowDrsJobNameRequest) (*model.ShowDrsJobNameResponse, error) {
	requestDef := GenReqDefForShowDrsJobName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDrsJobNameResponse), nil
	}
}

// ShowDrsJobNameInvoker 查询实例的drs任务名称
func (c *RdsClient) ShowDrsJobNameInvoker(request *model.ShowDrsJobNameRequest) *ShowDrsJobNameInvoker {
	requestDef := GenReqDefForShowDrsJobName()
	return &ShowDrsJobNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHistorySessionAnalyseDownloadInfo 查询历史会话分析的下载信息
//
// 查询历史会话分析的下载信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowHistorySessionAnalyseDownloadInfo(request *model.ShowHistorySessionAnalyseDownloadInfoRequest) (*model.ShowHistorySessionAnalyseDownloadInfoResponse, error) {
	requestDef := GenReqDefForShowHistorySessionAnalyseDownloadInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHistorySessionAnalyseDownloadInfoResponse), nil
	}
}

// ShowHistorySessionAnalyseDownloadInfoInvoker 查询历史会话分析的下载信息
func (c *RdsClient) ShowHistorySessionAnalyseDownloadInfoInvoker(request *model.ShowHistorySessionAnalyseDownloadInfoRequest) *ShowHistorySessionAnalyseDownloadInfoInvoker {
	requestDef := GenReqDefForShowHistorySessionAnalyseDownloadInfo()
	return &ShowHistorySessionAnalyseDownloadInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHotClodSeparationStatus 查询冷热分离是否开启
//
// 查询冷热分离是否开启
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowHotClodSeparationStatus(request *model.ShowHotClodSeparationStatusRequest) (*model.ShowHotClodSeparationStatusResponse, error) {
	requestDef := GenReqDefForShowHotClodSeparationStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHotClodSeparationStatusResponse), nil
	}
}

// ShowHotClodSeparationStatusInvoker 查询冷热分离是否开启
func (c *RdsClient) ShowHotClodSeparationStatusInvoker(request *model.ShowHotClodSeparationStatusRequest) *ShowHotClodSeparationStatusInvoker {
	requestDef := GenReqDefForShowHotClodSeparationStatus()
	return &ShowHotClodSeparationStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowIncreBackupPolicy1 获取增备策略
//
// 获取增备策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowIncreBackupPolicy1(request *model.ShowIncreBackupPolicy1Request) (*model.ShowIncreBackupPolicy1Response, error) {
	requestDef := GenReqDefForShowIncreBackupPolicy1()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowIncreBackupPolicy1Response), nil
	}
}

// ShowIncreBackupPolicy1Invoker 获取增备策略
func (c *RdsClient) ShowIncreBackupPolicy1Invoker(request *model.ShowIncreBackupPolicy1Request) *ShowIncreBackupPolicy1Invoker {
	requestDef := GenReqDefForShowIncreBackupPolicy1()
	return &ShowIncreBackupPolicy1Invoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowInstanceConfiguration 获取指定实例的参数模板
//
// 获取指定实例的参数模板。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowInstanceConfiguration(request *model.ShowInstanceConfigurationRequest) (*model.ShowInstanceConfigurationResponse, error) {
	requestDef := GenReqDefForShowInstanceConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowInstanceConfigurationResponse), nil
	}
}

// ShowInstanceConfigurationInvoker 获取指定实例的参数模板
func (c *RdsClient) ShowInstanceConfigurationInvoker(request *model.ShowInstanceConfigurationRequest) *ShowInstanceConfigurationInvoker {
	requestDef := GenReqDefForShowInstanceConfiguration()
	return &ShowInstanceConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowOffSiteBackupPolicy 查询跨区域备份策略
//
// 查询跨区域备份策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowOffSiteBackupPolicy(request *model.ShowOffSiteBackupPolicyRequest) (*model.ShowOffSiteBackupPolicyResponse, error) {
	requestDef := GenReqDefForShowOffSiteBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowOffSiteBackupPolicyResponse), nil
	}
}

// ShowOffSiteBackupPolicyInvoker 查询跨区域备份策略
func (c *RdsClient) ShowOffSiteBackupPolicyInvoker(request *model.ShowOffSiteBackupPolicyRequest) *ShowOffSiteBackupPolicyInvoker {
	requestDef := GenReqDefForShowOffSiteBackupPolicy()
	return &ShowOffSiteBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowPrecheckResult 获取mysql5.7升级mysql8.0预检查结果
//
// 获取mysql5.7升级mysql8.0预检查结果
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowPrecheckResult(request *model.ShowPrecheckResultRequest) (*model.ShowPrecheckResultResponse, error) {
	requestDef := GenReqDefForShowPrecheckResult()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowPrecheckResultResponse), nil
	}
}

// ShowPrecheckResultInvoker 获取mysql5.7升级mysql8.0预检查结果
func (c *RdsClient) ShowPrecheckResultInvoker(request *model.ShowPrecheckResultRequest) *ShowPrecheckResultInvoker {
	requestDef := GenReqDefForShowPrecheckResult()
	return &ShowPrecheckResultInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowQuotas 查询配额
//
// 查询当前项目下资源配额情况。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowQuotas(request *model.ShowQuotasRequest) (*model.ShowQuotasResponse, error) {
	requestDef := GenReqDefForShowQuotas()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowQuotasResponse), nil
	}
}

// ShowQuotasInvoker 查询配额
func (c *RdsClient) ShowQuotasInvoker(request *model.ShowQuotasRequest) *ShowQuotasInvoker {
	requestDef := GenReqDefForShowQuotas()
	return &ShowQuotasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRebuildSlaveStatus 查询重建从机状态
//
// 查询重建从机的状态
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRebuildSlaveStatus(request *model.ShowRebuildSlaveStatusRequest) (*model.ShowRebuildSlaveStatusResponse, error) {
	requestDef := GenReqDefForShowRebuildSlaveStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRebuildSlaveStatusResponse), nil
	}
}

// ShowRebuildSlaveStatusInvoker 查询重建从机状态
func (c *RdsClient) ShowRebuildSlaveStatusInvoker(request *model.ShowRebuildSlaveStatusRequest) *ShowRebuildSlaveStatusInvoker {
	requestDef := GenReqDefForShowRebuildSlaveStatus()
	return &ShowRebuildSlaveStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRecyclePolicy 查询回收站的回收策略。
//
// 查询回收站的回收策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRecyclePolicy(request *model.ShowRecyclePolicyRequest) (*model.ShowRecyclePolicyResponse, error) {
	requestDef := GenReqDefForShowRecyclePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRecyclePolicyResponse), nil
	}
}

// ShowRecyclePolicyInvoker 查询回收站的回收策略。
func (c *RdsClient) ShowRecyclePolicyInvoker(request *model.ShowRecyclePolicyRequest) *ShowRecyclePolicyInvoker {
	requestDef := GenReqDefForShowRecyclePolicy()
	return &ShowRecyclePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowReplicationStatus 获取实例的复制状态。
//
// 获取实例的复制状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowReplicationStatus(request *model.ShowReplicationStatusRequest) (*model.ShowReplicationStatusResponse, error) {
	requestDef := GenReqDefForShowReplicationStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowReplicationStatusResponse), nil
	}
}

// ShowReplicationStatusInvoker 获取实例的复制状态。
func (c *RdsClient) ShowReplicationStatusInvoker(request *model.ShowReplicationStatusRequest) *ShowReplicationStatusInvoker {
	requestDef := GenReqDefForShowReplicationStatus()
	return &ShowReplicationStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRestartPolicy 查询实例重启策略
//
// 查询实例重启策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRestartPolicy(request *model.ShowRestartPolicyRequest) (*model.ShowRestartPolicyResponse, error) {
	requestDef := GenReqDefForShowRestartPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRestartPolicyResponse), nil
	}
}

// ShowRestartPolicyInvoker 查询实例重启策略
func (c *RdsClient) ShowRestartPolicyInvoker(request *model.ShowRestartPolicyRequest) *ShowRestartPolicyInvoker {
	requestDef := GenReqDefForShowRestartPolicy()
	return &ShowRestartPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRestoreTables 获取已恢复库表信息
//
// 获取已恢复库表信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRestoreTables(request *model.ShowRestoreTablesRequest) (*model.ShowRestoreTablesResponse, error) {
	requestDef := GenReqDefForShowRestoreTables()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRestoreTablesResponse), nil
	}
}

// ShowRestoreTablesInvoker 获取已恢复库表信息
func (c *RdsClient) ShowRestoreTablesInvoker(request *model.ShowRestoreTablesRequest) *ShowRestoreTablesInvoker {
	requestDef := GenReqDefForShowRestoreTables()
	return &ShowRestoreTablesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRiskInfo 查询指定实例的风险版本信息
//
// 查询指定实例的风险版本信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRiskInfo(request *model.ShowRiskInfoRequest) (*model.ShowRiskInfoResponse, error) {
	requestDef := GenReqDefForShowRiskInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRiskInfoResponse), nil
	}
}

// ShowRiskInfoInvoker 查询指定实例的风险版本信息
func (c *RdsClient) ShowRiskInfoInvoker(request *model.ShowRiskInfoRequest) *ShowRiskInfoInvoker {
	requestDef := GenReqDefForShowRiskInfo()
	return &ShowRiskInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSecondLevelMonitoring 查询秒级监控策略
//
// 查询实例秒级监控策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowSecondLevelMonitoring(request *model.ShowSecondLevelMonitoringRequest) (*model.ShowSecondLevelMonitoringResponse, error) {
	requestDef := GenReqDefForShowSecondLevelMonitoring()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSecondLevelMonitoringResponse), nil
	}
}

// ShowSecondLevelMonitoringInvoker 查询秒级监控策略
func (c *RdsClient) ShowSecondLevelMonitoringInvoker(request *model.ShowSecondLevelMonitoringRequest) *ShowSecondLevelMonitoringInvoker {
	requestDef := GenReqDefForShowSecondLevelMonitoring()
	return &ShowSecondLevelMonitoringInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowStorageUsedSpace 查询实例磁盘空间使用量
//
// 查询实例磁盘空间使用量。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowStorageUsedSpace(request *model.ShowStorageUsedSpaceRequest) (*model.ShowStorageUsedSpaceResponse, error) {
	requestDef := GenReqDefForShowStorageUsedSpace()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowStorageUsedSpaceResponse), nil
	}
}

// ShowStorageUsedSpaceInvoker 查询实例磁盘空间使用量
func (c *RdsClient) ShowStorageUsedSpaceInvoker(request *model.ShowStorageUsedSpaceRequest) *ShowStorageUsedSpaceInvoker {
	requestDef := GenReqDefForShowStorageUsedSpace()
	return &ShowStorageUsedSpaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTaskDetail 获取任务信息
//
// 获取任务信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowTaskDetail(request *model.ShowTaskDetailRequest) (*model.ShowTaskDetailResponse, error) {
	requestDef := GenReqDefForShowTaskDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTaskDetailResponse), nil
	}
}

// ShowTaskDetailInvoker 获取任务信息
func (c *RdsClient) ShowTaskDetailInvoker(request *model.ShowTaskDetailRequest) *ShowTaskDetailInvoker {
	requestDef := GenReqDefForShowTaskDetail()
	return &ShowTaskDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTdeStatus 根据实例id查询TDE状态
//
// 根据实例id查询TDE状态
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowTdeStatus(request *model.ShowTdeStatusRequest) (*model.ShowTdeStatusResponse, error) {
	requestDef := GenReqDefForShowTdeStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTdeStatusResponse), nil
	}
}

// ShowTdeStatusInvoker 根据实例id查询TDE状态
func (c *RdsClient) ShowTdeStatusInvoker(request *model.ShowTdeStatusRequest) *ShowTdeStatusInvoker {
	requestDef := GenReqDefForShowTdeStatus()
	return &ShowTdeStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTopObjects 查询top对象
//
// 查询top对象
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowTopObjects(request *model.ShowTopObjectsRequest) (*model.ShowTopObjectsResponse, error) {
	requestDef := GenReqDefForShowTopObjects()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTopObjectsResponse), nil
	}
}

// ShowTopObjectsInvoker 查询top对象
func (c *RdsClient) ShowTopObjectsInvoker(request *model.ShowTopObjectsRequest) *ShowTopObjectsInvoker {
	requestDef := GenReqDefForShowTopObjects()
	return &ShowTopObjectsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowTransferPolicy 查询自动转储策略
//
// 查询自动转储策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowTransferPolicy(request *model.ShowTransferPolicyRequest) (*model.ShowTransferPolicyResponse, error) {
	requestDef := GenReqDefForShowTransferPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowTransferPolicyResponse), nil
	}
}

// ShowTransferPolicyInvoker 查询自动转储策略
func (c *RdsClient) ShowTransferPolicyInvoker(request *model.ShowTransferPolicyRequest) *ShowTransferPolicyInvoker {
	requestDef := GenReqDefForShowTransferPolicy()
	return &ShowTransferPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowUpgradeDbMajorVersionStatus 查询大版本检查状态或升级状态
//
// 查询大版本检查状态或升级状态。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowUpgradeDbMajorVersionStatus(request *model.ShowUpgradeDbMajorVersionStatusRequest) (*model.ShowUpgradeDbMajorVersionStatusResponse, error) {
	requestDef := GenReqDefForShowUpgradeDbMajorVersionStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowUpgradeDbMajorVersionStatusResponse), nil
	}
}

// ShowUpgradeDbMajorVersionStatusInvoker 查询大版本检查状态或升级状态
func (c *RdsClient) ShowUpgradeDbMajorVersionStatusInvoker(request *model.ShowUpgradeDbMajorVersionStatusRequest) *ShowUpgradeDbMajorVersionStatusInvoker {
	requestDef := GenReqDefForShowUpgradeDbMajorVersionStatus()
	return &ShowUpgradeDbMajorVersionStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowVectorStorageConfig 查询实例的向量存储配置
//
// 查询实例的向量存储配置
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowVectorStorageConfig(request *model.ShowVectorStorageConfigRequest) (*model.ShowVectorStorageConfigResponse, error) {
	requestDef := GenReqDefForShowVectorStorageConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowVectorStorageConfigResponse), nil
	}
}

// ShowVectorStorageConfigInvoker 查询实例的向量存储配置
func (c *RdsClient) ShowVectorStorageConfigInvoker(request *model.ShowVectorStorageConfigRequest) *ShowVectorStorageConfigInvoker {
	requestDef := GenReqDefForShowVectorStorageConfig()
	return &ShowVectorStorageConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartFailover 手动倒换主备
//
// 手动倒换主备.
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartFailover(request *model.StartFailoverRequest) (*model.StartFailoverResponse, error) {
	requestDef := GenReqDefForStartFailover()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartFailoverResponse), nil
	}
}

// StartFailoverInvoker 手动倒换主备
func (c *RdsClient) StartFailoverInvoker(request *model.StartFailoverRequest) *StartFailoverInvoker {
	requestDef := GenReqDefForStartFailover()
	return &StartFailoverInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartInstanceEnlargeVolumeAction 扩容数据库实例的磁盘空间
//
// 扩容数据库实例的磁盘空间。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartInstanceEnlargeVolumeAction(request *model.StartInstanceEnlargeVolumeActionRequest) (*model.StartInstanceEnlargeVolumeActionResponse, error) {
	requestDef := GenReqDefForStartInstanceEnlargeVolumeAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartInstanceEnlargeVolumeActionResponse), nil
	}
}

// StartInstanceEnlargeVolumeActionInvoker 扩容数据库实例的磁盘空间
func (c *RdsClient) StartInstanceEnlargeVolumeActionInvoker(request *model.StartInstanceEnlargeVolumeActionRequest) *StartInstanceEnlargeVolumeActionInvoker {
	requestDef := GenReqDefForStartInstanceEnlargeVolumeAction()
	return &StartInstanceEnlargeVolumeActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartInstanceReduceVolumeAction 数据库实例的磁盘空间缩容
//
// 数据库实例的磁盘空间缩容。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartInstanceReduceVolumeAction(request *model.StartInstanceReduceVolumeActionRequest) (*model.StartInstanceReduceVolumeActionResponse, error) {
	requestDef := GenReqDefForStartInstanceReduceVolumeAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartInstanceReduceVolumeActionResponse), nil
	}
}

// StartInstanceReduceVolumeActionInvoker 数据库实例的磁盘空间缩容
func (c *RdsClient) StartInstanceReduceVolumeActionInvoker(request *model.StartInstanceReduceVolumeActionRequest) *StartInstanceReduceVolumeActionInvoker {
	requestDef := GenReqDefForStartInstanceReduceVolumeAction()
	return &StartInstanceReduceVolumeActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartInstanceRestartAction 重启数据库实例
//
// 重启数据库实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartInstanceRestartAction(request *model.StartInstanceRestartActionRequest) (*model.StartInstanceRestartActionResponse, error) {
	requestDef := GenReqDefForStartInstanceRestartAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartInstanceRestartActionResponse), nil
	}
}

// StartInstanceRestartActionInvoker 重启数据库实例
func (c *RdsClient) StartInstanceRestartActionInvoker(request *model.StartInstanceRestartActionRequest) *StartInstanceRestartActionInvoker {
	requestDef := GenReqDefForStartInstanceRestartAction()
	return &StartInstanceRestartActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartInstanceSingleToHaAction 单机转主备实例
//
// 单机转主备实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartInstanceSingleToHaAction(request *model.StartInstanceSingleToHaActionRequest) (*model.StartInstanceSingleToHaActionResponse, error) {
	requestDef := GenReqDefForStartInstanceSingleToHaAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartInstanceSingleToHaActionResponse), nil
	}
}

// StartInstanceSingleToHaActionInvoker 单机转主备实例
func (c *RdsClient) StartInstanceSingleToHaActionInvoker(request *model.StartInstanceSingleToHaActionRequest) *StartInstanceSingleToHaActionInvoker {
	requestDef := GenReqDefForStartInstanceSingleToHaAction()
	return &StartInstanceSingleToHaActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartRecyclePolicy 设置回收站策略
//
// 设置回收站策略。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartRecyclePolicy(request *model.StartRecyclePolicyRequest) (*model.StartRecyclePolicyResponse, error) {
	requestDef := GenReqDefForStartRecyclePolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartRecyclePolicyResponse), nil
	}
}

// StartRecyclePolicyInvoker 设置回收站策略
func (c *RdsClient) StartRecyclePolicyInvoker(request *model.StartRecyclePolicyRequest) *StartRecyclePolicyInvoker {
	requestDef := GenReqDefForStartRecyclePolicy()
	return &StartRecyclePolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartResizeFlavorAction 变更数据库实例的规格
//
// 变更数据库实例的规格。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartResizeFlavorAction(request *model.StartResizeFlavorActionRequest) (*model.StartResizeFlavorActionResponse, error) {
	requestDef := GenReqDefForStartResizeFlavorAction()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartResizeFlavorActionResponse), nil
	}
}

// StartResizeFlavorActionInvoker 变更数据库实例的规格
func (c *RdsClient) StartResizeFlavorActionInvoker(request *model.StartResizeFlavorActionRequest) *StartResizeFlavorActionInvoker {
	requestDef := GenReqDefForStartResizeFlavorAction()
	return &StartResizeFlavorActionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartupInstance 开启实例
//
// 停止实例以节省费用，在停止数据库实例后，支持手动重新开启实例。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartupInstance(request *model.StartupInstanceRequest) (*model.StartupInstanceResponse, error) {
	requestDef := GenReqDefForStartupInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartupInstanceResponse), nil
	}
}

// StartupInstanceInvoker 开启实例
func (c *RdsClient) StartupInstanceInvoker(request *model.StartupInstanceRequest) *StartupInstanceInvoker {
	requestDef := GenReqDefForStartupInstance()
	return &StartupInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StopBackup 停止备份
//
// 停止创建备份
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StopBackup(request *model.StopBackupRequest) (*model.StopBackupResponse, error) {
	requestDef := GenReqDefForStopBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StopBackupResponse), nil
	}
}

// StopBackupInvoker 停止备份
func (c *RdsClient) StopBackupInvoker(request *model.StopBackupRequest) *StopBackupInvoker {
	requestDef := GenReqDefForStopBackup()
	return &StopBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StopInstance 停止实例
//
// 实例进行关机，通过暂时停止按需实例以节省费用，实例默认停止七天。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StopInstance(request *model.StopInstanceRequest) (*model.StopInstanceResponse, error) {
	requestDef := GenReqDefForStopInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StopInstanceResponse), nil
	}
}

// StopInstanceInvoker 停止实例
func (c *RdsClient) StopInstanceInvoker(request *model.StopInstanceRequest) *StopInstanceInvoker {
	requestDef := GenReqDefForStopInstance()
	return &StopInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchSqlLimit 开启/关闭/禁用所有SQL限流
//
// 开启/关闭/禁用所有SQL限流
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchSqlLimit(request *model.SwitchSqlLimitRequest) (*model.SwitchSqlLimitResponse, error) {
	requestDef := GenReqDefForSwitchSqlLimit()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchSqlLimitResponse), nil
	}
}

// SwitchSqlLimitInvoker 开启/关闭/禁用所有SQL限流
func (c *RdsClient) SwitchSqlLimitInvoker(request *model.SwitchSqlLimitRequest) *SwitchSqlLimitInvoker {
	requestDef := GenReqDefForSwitchSqlLimit()
	return &SwitchSqlLimitInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchSsl 设置SSL数据加密
//
// 设置SSL数据加密。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchSsl(request *model.SwitchSslRequest) (*model.SwitchSslResponse, error) {
	requestDef := GenReqDefForSwitchSsl()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchSslResponse), nil
	}
}

// SwitchSslInvoker 设置SSL数据加密
func (c *RdsClient) SwitchSslInvoker(request *model.SwitchSslRequest) *SwitchSslInvoker {
	requestDef := GenReqDefForSwitchSsl()
	return &SwitchSslInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// TransferBackup 手动转储备份
//
// 手动转储备份
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) TransferBackup(request *model.TransferBackupRequest) (*model.TransferBackupResponse, error) {
	requestDef := GenReqDefForTransferBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.TransferBackupResponse), nil
	}
}

// TransferBackupInvoker 手动转储备份
func (c *RdsClient) TransferBackupInvoker(request *model.TransferBackupRequest) *TransferBackupInvoker {
	requestDef := GenReqDefForTransferBackup()
	return &TransferBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UnlockNodeReadonlyStatus 解除节点只读状态接口
//
// 解除节点只读状态接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UnlockNodeReadonlyStatus(request *model.UnlockNodeReadonlyStatusRequest) (*model.UnlockNodeReadonlyStatusResponse, error) {
	requestDef := GenReqDefForUnlockNodeReadonlyStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UnlockNodeReadonlyStatusResponse), nil
	}
}

// UnlockNodeReadonlyStatusInvoker 解除节点只读状态接口
func (c *RdsClient) UnlockNodeReadonlyStatusInvoker(request *model.UnlockNodeReadonlyStatusRequest) *UnlockNodeReadonlyStatusInvoker {
	requestDef := GenReqDefForUnlockNodeReadonlyStatus()
	return &UnlockNodeReadonlyStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateBackupUsageAlarmConfig 修改备份空间告警配置
//
// 修改备份空间告警配置，包括告警开关、阈值百分比和增量百分比。关闭告警时不需要传阈值和增量参数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateBackupUsageAlarmConfig(request *model.UpdateBackupUsageAlarmConfigRequest) (*model.UpdateBackupUsageAlarmConfigResponse, error) {
	requestDef := GenReqDefForUpdateBackupUsageAlarmConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateBackupUsageAlarmConfigResponse), nil
	}
}

// UpdateBackupUsageAlarmConfigInvoker 修改备份空间告警配置
func (c *RdsClient) UpdateBackupUsageAlarmConfigInvoker(request *model.UpdateBackupUsageAlarmConfigRequest) *UpdateBackupUsageAlarmConfigInvoker {
	requestDef := GenReqDefForUpdateBackupUsageAlarmConfig()
	return &UpdateBackupUsageAlarmConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateConfiguration 修改参数模板参数
//
// 修改参数模板参数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateConfiguration(request *model.UpdateConfigurationRequest) (*model.UpdateConfigurationResponse, error) {
	requestDef := GenReqDefForUpdateConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateConfigurationResponse), nil
	}
}

// UpdateConfigurationInvoker 修改参数模板参数
func (c *RdsClient) UpdateConfigurationInvoker(request *model.UpdateConfigurationRequest) *UpdateConfigurationInvoker {
	requestDef := GenReqDefForUpdateConfiguration()
	return &UpdateConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDataIp 修改内网地址
//
// 修改内网地址
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDataIp(request *model.UpdateDataIpRequest) (*model.UpdateDataIpResponse, error) {
	requestDef := GenReqDefForUpdateDataIp()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDataIpResponse), nil
	}
}

// UpdateDataIpInvoker 修改内网地址
func (c *RdsClient) UpdateDataIpInvoker(request *model.UpdateDataIpRequest) *UpdateDataIpInvoker {
	requestDef := GenReqDefForUpdateDataIp()
	return &UpdateDataIpInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDnsName 修改域名
//
// 修改域名
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDnsName(request *model.UpdateDnsNameRequest) (*model.UpdateDnsNameResponse, error) {
	requestDef := GenReqDefForUpdateDnsName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDnsNameResponse), nil
	}
}

// UpdateDnsNameInvoker 修改域名
func (c *RdsClient) UpdateDnsNameInvoker(request *model.UpdateDnsNameRequest) *UpdateDnsNameInvoker {
	requestDef := GenReqDefForUpdateDnsName()
	return &UpdateDnsNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateIncreBackupPolicy1 修改增备策略
//
// 修改增备策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateIncreBackupPolicy1(request *model.UpdateIncreBackupPolicy1Request) (*model.UpdateIncreBackupPolicy1Response, error) {
	requestDef := GenReqDefForUpdateIncreBackupPolicy1()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateIncreBackupPolicy1Response), nil
	}
}

// UpdateIncreBackupPolicy1Invoker 修改增备策略
func (c *RdsClient) UpdateIncreBackupPolicy1Invoker(request *model.UpdateIncreBackupPolicy1Request) *UpdateIncreBackupPolicy1Invoker {
	requestDef := GenReqDefForUpdateIncreBackupPolicy1()
	return &UpdateIncreBackupPolicy1Invoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstanceAlias 修改实例备注信息
//
// 修改指定数据库实例的备注信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstanceAlias(request *model.UpdateInstanceAliasRequest) (*model.UpdateInstanceAliasResponse, error) {
	requestDef := GenReqDefForUpdateInstanceAlias()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstanceAliasResponse), nil
	}
}

// UpdateInstanceAliasInvoker 修改实例备注信息
func (c *RdsClient) UpdateInstanceAliasInvoker(request *model.UpdateInstanceAliasRequest) *UpdateInstanceAliasInvoker {
	requestDef := GenReqDefForUpdateInstanceAlias()
	return &UpdateInstanceAliasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstanceBackupMethod 切换实例备份方式
//
// 切换实例备份方式
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstanceBackupMethod(request *model.UpdateInstanceBackupMethodRequest) (*model.UpdateInstanceBackupMethodResponse, error) {
	requestDef := GenReqDefForUpdateInstanceBackupMethod()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstanceBackupMethodResponse), nil
	}
}

// UpdateInstanceBackupMethodInvoker 切换实例备份方式
func (c *RdsClient) UpdateInstanceBackupMethodInvoker(request *model.UpdateInstanceBackupMethodRequest) *UpdateInstanceBackupMethodInvoker {
	requestDef := GenReqDefForUpdateInstanceBackupMethod()
	return &UpdateInstanceBackupMethodInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstanceConfiguration 修改指定实例的参数
//
// 修改指定实例的参数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstanceConfiguration(request *model.UpdateInstanceConfigurationRequest) (*model.UpdateInstanceConfigurationResponse, error) {
	requestDef := GenReqDefForUpdateInstanceConfiguration()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstanceConfigurationResponse), nil
	}
}

// UpdateInstanceConfigurationInvoker 修改指定实例的参数
func (c *RdsClient) UpdateInstanceConfigurationInvoker(request *model.UpdateInstanceConfigurationRequest) *UpdateInstanceConfigurationInvoker {
	requestDef := GenReqDefForUpdateInstanceConfiguration()
	return &UpdateInstanceConfigurationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstanceConfigurationAsync 修改指定实例的参数
//
// 修改指定实例的参数。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstanceConfigurationAsync(request *model.UpdateInstanceConfigurationAsyncRequest) (*model.UpdateInstanceConfigurationAsyncResponse, error) {
	requestDef := GenReqDefForUpdateInstanceConfigurationAsync()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstanceConfigurationAsyncResponse), nil
	}
}

// UpdateInstanceConfigurationAsyncInvoker 修改指定实例的参数
func (c *RdsClient) UpdateInstanceConfigurationAsyncInvoker(request *model.UpdateInstanceConfigurationAsyncRequest) *UpdateInstanceConfigurationAsyncInvoker {
	requestDef := GenReqDefForUpdateInstanceConfigurationAsync()
	return &UpdateInstanceConfigurationAsyncInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstanceName 修改实例名称
//
// 修改实例名称。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstanceName(request *model.UpdateInstanceNameRequest) (*model.UpdateInstanceNameResponse, error) {
	requestDef := GenReqDefForUpdateInstanceName()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstanceNameResponse), nil
	}
}

// UpdateInstanceNameInvoker 修改实例名称
func (c *RdsClient) UpdateInstanceNameInvoker(request *model.UpdateInstanceNameRequest) *UpdateInstanceNameInvoker {
	requestDef := GenReqDefForUpdateInstanceName()
	return &UpdateInstanceNameInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePort 修改数据库端口
//
// 修改数据库端口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdatePort(request *model.UpdatePortRequest) (*model.UpdatePortResponse, error) {
	requestDef := GenReqDefForUpdatePort()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePortResponse), nil
	}
}

// UpdatePortInvoker 修改数据库端口
func (c *RdsClient) UpdatePortInvoker(request *model.UpdatePortRequest) *UpdatePortInvoker {
	requestDef := GenReqDefForUpdatePort()
	return &UpdatePortInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSparseBackupPolicy 修改实例稀疏备份策略
//
// 修改实例稀疏备份策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateSparseBackupPolicy(request *model.UpdateSparseBackupPolicyRequest) (*model.UpdateSparseBackupPolicyResponse, error) {
	requestDef := GenReqDefForUpdateSparseBackupPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSparseBackupPolicyResponse), nil
	}
}

// UpdateSparseBackupPolicyInvoker 修改实例稀疏备份策略
func (c *RdsClient) UpdateSparseBackupPolicyInvoker(request *model.UpdateSparseBackupPolicyRequest) *UpdateSparseBackupPolicyInvoker {
	requestDef := GenReqDefForUpdateSparseBackupPolicy()
	return &UpdateSparseBackupPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateSqlLimit 修改SQL限流
//
// 修改SQL限流
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateSqlLimit(request *model.UpdateSqlLimitRequest) (*model.UpdateSqlLimitResponse, error) {
	requestDef := GenReqDefForUpdateSqlLimit()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateSqlLimitResponse), nil
	}
}

// UpdateSqlLimitInvoker 修改SQL限流
func (c *RdsClient) UpdateSqlLimitInvoker(request *model.UpdateSqlLimitRequest) *UpdateSqlLimitInvoker {
	requestDef := GenReqDefForUpdateSqlLimit()
	return &UpdateSqlLimitInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTdeStatus TDE开关
//
// TDE开关。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateTdeStatus(request *model.UpdateTdeStatusRequest) (*model.UpdateTdeStatusResponse, error) {
	requestDef := GenReqDefForUpdateTdeStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTdeStatusResponse), nil
	}
}

// UpdateTdeStatusInvoker TDE开关
func (c *RdsClient) UpdateTdeStatusInvoker(request *model.UpdateTdeStatusRequest) *UpdateTdeStatusInvoker {
	requestDef := GenReqDefForUpdateTdeStatus()
	return &UpdateTdeStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateTimeZone 修改时区
//
// 修改时区
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateTimeZone(request *model.UpdateTimeZoneRequest) (*model.UpdateTimeZoneResponse, error) {
	requestDef := GenReqDefForUpdateTimeZone()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateTimeZoneResponse), nil
	}
}

// UpdateTimeZoneInvoker 修改时区
func (c *RdsClient) UpdateTimeZoneInvoker(request *model.UpdateTimeZoneRequest) *UpdateTimeZoneInvoker {
	requestDef := GenReqDefForUpdateTimeZone()
	return &UpdateTimeZoneInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateToPeriod RDS实例按需转包周期
//
// RDS实例按需转包周期
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateToPeriod(request *model.UpdateToPeriodRequest) (*model.UpdateToPeriodResponse, error) {
	requestDef := GenReqDefForUpdateToPeriod()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateToPeriodResponse), nil
	}
}

// UpdateToPeriodInvoker RDS实例按需转包周期
func (c *RdsClient) UpdateToPeriodInvoker(request *model.UpdateToPeriodRequest) *UpdateToPeriodInvoker {
	requestDef := GenReqDefForUpdateToPeriod()
	return &UpdateToPeriodInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateVectorStorageConfig 修改实例的向量存储配置
//
// 修改实例的向量存储配置，开启或关闭向量存储功能。该接口为异步接口，返回工作流ID。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateVectorStorageConfig(request *model.UpdateVectorStorageConfigRequest) (*model.UpdateVectorStorageConfigResponse, error) {
	requestDef := GenReqDefForUpdateVectorStorageConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateVectorStorageConfigResponse), nil
	}
}

// UpdateVectorStorageConfigInvoker 修改实例的向量存储配置
func (c *RdsClient) UpdateVectorStorageConfigInvoker(request *model.UpdateVectorStorageConfigRequest) *UpdateVectorStorageConfigInvoker {
	requestDef := GenReqDefForUpdateVectorStorageConfig()
	return &UpdateVectorStorageConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeDbMajorVersion PostgreSQL数据库升级大版本
//
// PostgreSQL数据库升级大版本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeDbMajorVersion(request *model.UpgradeDbMajorVersionRequest) (*model.UpgradeDbMajorVersionResponse, error) {
	requestDef := GenReqDefForUpgradeDbMajorVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeDbMajorVersionResponse), nil
	}
}

// UpgradeDbMajorVersionInvoker PostgreSQL数据库升级大版本
func (c *RdsClient) UpgradeDbMajorVersionInvoker(request *model.UpgradeDbMajorVersionRequest) *UpgradeDbMajorVersionInvoker {
	requestDef := GenReqDefForUpgradeDbMajorVersion()
	return &UpgradeDbMajorVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeDbMajorVersionPreCheck 大版本升级前进行升级检查
//
// 大版本升级前进行升级检查。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeDbMajorVersionPreCheck(request *model.UpgradeDbMajorVersionPreCheckRequest) (*model.UpgradeDbMajorVersionPreCheckResponse, error) {
	requestDef := GenReqDefForUpgradeDbMajorVersionPreCheck()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeDbMajorVersionPreCheckResponse), nil
	}
}

// UpgradeDbMajorVersionPreCheckInvoker 大版本升级前进行升级检查
func (c *RdsClient) UpgradeDbMajorVersionPreCheckInvoker(request *model.UpgradeDbMajorVersionPreCheckRequest) *UpgradeDbMajorVersionPreCheckInvoker {
	requestDef := GenReqDefForUpgradeDbMajorVersionPreCheck()
	return &UpgradeDbMajorVersionPreCheckInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeDbVersion 升级内核小版本
//
// 对实例进行小版本升级。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeDbVersion(request *model.UpgradeDbVersionRequest) (*model.UpgradeDbVersionResponse, error) {
	requestDef := GenReqDefForUpgradeDbVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeDbVersionResponse), nil
	}
}

// UpgradeDbVersionInvoker 升级内核小版本
func (c *RdsClient) UpgradeDbVersionInvoker(request *model.UpgradeDbVersionRequest) *UpgradeDbVersionInvoker {
	requestDef := GenReqDefForUpgradeDbVersion()
	return &UpgradeDbVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeDbVersionFinalConfirm 数据库小版本升级后最后确认操作
//
// 数据库小版本升级后最后确认操作
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeDbVersionFinalConfirm(request *model.UpgradeDbVersionFinalConfirmRequest) (*model.UpgradeDbVersionFinalConfirmResponse, error) {
	requestDef := GenReqDefForUpgradeDbVersionFinalConfirm()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeDbVersionFinalConfirmResponse), nil
	}
}

// UpgradeDbVersionFinalConfirmInvoker 数据库小版本升级后最后确认操作
func (c *RdsClient) UpgradeDbVersionFinalConfirmInvoker(request *model.UpgradeDbVersionFinalConfirmRequest) *UpgradeDbVersionFinalConfirmInvoker {
	requestDef := GenReqDefForUpgradeDbVersionFinalConfirm()
	return &UpgradeDbVersionFinalConfirmInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeDbVersionNew 升级内核小版本
//
// 对实例进行小版本升级。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeDbVersionNew(request *model.UpgradeDbVersionNewRequest) (*model.UpgradeDbVersionNewResponse, error) {
	requestDef := GenReqDefForUpgradeDbVersionNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeDbVersionNewResponse), nil
	}
}

// UpgradeDbVersionNewInvoker 升级内核小版本
func (c *RdsClient) UpgradeDbVersionNewInvoker(request *model.UpgradeDbVersionNewRequest) *UpgradeDbVersionNewInvoker {
	requestDef := GenReqDefForUpgradeDbVersionNew()
	return &UpgradeDbVersionNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpgradeLargeVersion MySQL大版本升级
//
// 提供mysql5.7升级mysql8.0的下发接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpgradeLargeVersion(request *model.UpgradeLargeVersionRequest) (*model.UpgradeLargeVersionResponse, error) {
	requestDef := GenReqDefForUpgradeLargeVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpgradeLargeVersionResponse), nil
	}
}

// UpgradeLargeVersionInvoker MySQL大版本升级
func (c *RdsClient) UpgradeLargeVersionInvoker(request *model.UpgradeLargeVersionRequest) *UpgradeLargeVersionInvoker {
	requestDef := GenReqDefForUpgradeLargeVersion()
	return &UpgradeLargeVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UploadHistorySessionAnalyase 上传历史会话分析
//
// 上传历史会话分析
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UploadHistorySessionAnalyase(request *model.UploadHistorySessionAnalyaseRequest) (*model.UploadHistorySessionAnalyaseResponse, error) {
	requestDef := GenReqDefForUploadHistorySessionAnalyase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UploadHistorySessionAnalyaseResponse), nil
	}
}

// UploadHistorySessionAnalyaseInvoker 上传历史会话分析
func (c *RdsClient) UploadHistorySessionAnalyaseInvoker(request *model.UploadHistorySessionAnalyaseRequest) *UploadHistorySessionAnalyaseInvoker {
	requestDef := GenReqDefForUploadHistorySessionAnalyase()
	return &UploadHistorySessionAnalyaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListApiVersion 查询API版本列表
//
// 查询API版本列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListApiVersion(request *model.ListApiVersionRequest) (*model.ListApiVersionResponse, error) {
	requestDef := GenReqDefForListApiVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListApiVersionResponse), nil
	}
}

// ListApiVersionInvoker 查询API版本列表
func (c *RdsClient) ListApiVersionInvoker(request *model.ListApiVersionRequest) *ListApiVersionInvoker {
	requestDef := GenReqDefForListApiVersion()
	return &ListApiVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListApiVersionNew 查询API版本列表
//
// 查询API版本列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListApiVersionNew(request *model.ListApiVersionNewRequest) (*model.ListApiVersionNewResponse, error) {
	requestDef := GenReqDefForListApiVersionNew()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListApiVersionNewResponse), nil
	}
}

// ListApiVersionNewInvoker 查询API版本列表
func (c *RdsClient) ListApiVersionNewInvoker(request *model.ListApiVersionNewRequest) *ListApiVersionNewInvoker {
	requestDef := GenReqDefForListApiVersionNew()
	return &ListApiVersionNewInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowApiVersion 查询指定的API版本信息
//
// 查询指定的API版本信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowApiVersion(request *model.ShowApiVersionRequest) (*model.ShowApiVersionResponse, error) {
	requestDef := GenReqDefForShowApiVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowApiVersionResponse), nil
	}
}

// ShowApiVersionInvoker 查询指定的API版本信息
func (c *RdsClient) ShowApiVersionInvoker(request *model.ShowApiVersionRequest) *ShowApiVersionInvoker {
	requestDef := GenReqDefForShowApiVersion()
	return &ShowApiVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowMsdtcLocalHost 获取msdtc本机信息
//
// 获取msdtc本机信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowMsdtcLocalHost(request *model.ShowMsdtcLocalHostRequest) (*model.ShowMsdtcLocalHostResponse, error) {
	requestDef := GenReqDefForShowMsdtcLocalHost()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowMsdtcLocalHostResponse), nil
	}
}

// ShowMsdtcLocalHostInvoker 获取msdtc本机信息
func (c *RdsClient) ShowMsdtcLocalHostInvoker(request *model.ShowMsdtcLocalHostRequest) *ShowMsdtcLocalHostInvoker {
	requestDef := GenReqDefForShowMsdtcLocalHost()
	return &ShowMsdtcLocalHostInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AllowDbUserPrivilege 授权数据库帐号
//
// 授权数据库帐号。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) AllowDbUserPrivilege(request *model.AllowDbUserPrivilegeRequest) (*model.AllowDbUserPrivilegeResponse, error) {
	requestDef := GenReqDefForAllowDbUserPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AllowDbUserPrivilegeResponse), nil
	}
}

// AllowDbUserPrivilegeInvoker 授权数据库帐号
func (c *RdsClient) AllowDbUserPrivilegeInvoker(request *model.AllowDbUserPrivilegeRequest) *AllowDbUserPrivilegeInvoker {
	requestDef := GenReqDefForAllowDbUserPrivilege()
	return &AllowDbUserPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDatabase 创建数据库
//
// 创建数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDatabase(request *model.CreateDatabaseRequest) (*model.CreateDatabaseResponse, error) {
	requestDef := GenReqDefForCreateDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDatabaseResponse), nil
	}
}

// CreateDatabaseInvoker 创建数据库
func (c *RdsClient) CreateDatabaseInvoker(request *model.CreateDatabaseRequest) *CreateDatabaseInvoker {
	requestDef := GenReqDefForCreateDatabase()
	return &CreateDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDbUser 创建数据库用户
//
// 在指定实例中创建数据库帐号。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDbUser(request *model.CreateDbUserRequest) (*model.CreateDbUserResponse, error) {
	requestDef := GenReqDefForCreateDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDbUserResponse), nil
	}
}

// CreateDbUserInvoker 创建数据库用户
func (c *RdsClient) CreateDbUserInvoker(request *model.CreateDbUserRequest) *CreateDbUserInvoker {
	requestDef := GenReqDefForCreateDbUser()
	return &CreateDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDatabase 删除数据库
//
// 删除数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteDatabase(request *model.DeleteDatabaseRequest) (*model.DeleteDatabaseResponse, error) {
	requestDef := GenReqDefForDeleteDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDatabaseResponse), nil
	}
}

// DeleteDatabaseInvoker 删除数据库
func (c *RdsClient) DeleteDatabaseInvoker(request *model.DeleteDatabaseRequest) *DeleteDatabaseInvoker {
	requestDef := GenReqDefForDeleteDatabase()
	return &DeleteDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDbUser 删除数据库用户
//
// 删除数据库用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteDbUser(request *model.DeleteDbUserRequest) (*model.DeleteDbUserResponse, error) {
	requestDef := GenReqDefForDeleteDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDbUserResponse), nil
	}
}

// DeleteDbUserInvoker 删除数据库用户
func (c *RdsClient) DeleteDbUserInvoker(request *model.DeleteDbUserRequest) *DeleteDbUserInvoker {
	requestDef := GenReqDefForDeleteDbUser()
	return &DeleteDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAuthorizedDatabases 查询指定用户的已授权数据库
//
// 查询指定用户的已授权数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAuthorizedDatabases(request *model.ListAuthorizedDatabasesRequest) (*model.ListAuthorizedDatabasesResponse, error) {
	requestDef := GenReqDefForListAuthorizedDatabases()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAuthorizedDatabasesResponse), nil
	}
}

// ListAuthorizedDatabasesInvoker 查询指定用户的已授权数据库
func (c *RdsClient) ListAuthorizedDatabasesInvoker(request *model.ListAuthorizedDatabasesRequest) *ListAuthorizedDatabasesInvoker {
	requestDef := GenReqDefForListAuthorizedDatabases()
	return &ListAuthorizedDatabasesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAuthorizedDbUsers 查询指定数据库的已授权用户
//
// 查询指定数据库的已授权用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAuthorizedDbUsers(request *model.ListAuthorizedDbUsersRequest) (*model.ListAuthorizedDbUsersResponse, error) {
	requestDef := GenReqDefForListAuthorizedDbUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAuthorizedDbUsersResponse), nil
	}
}

// ListAuthorizedDbUsersInvoker 查询指定数据库的已授权用户
func (c *RdsClient) ListAuthorizedDbUsersInvoker(request *model.ListAuthorizedDbUsersRequest) *ListAuthorizedDbUsersInvoker {
	requestDef := GenReqDefForListAuthorizedDbUsers()
	return &ListAuthorizedDbUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDatabases 查询数据库列表
//
// 查询数据库列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDatabases(request *model.ListDatabasesRequest) (*model.ListDatabasesResponse, error) {
	requestDef := GenReqDefForListDatabases()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDatabasesResponse), nil
	}
}

// ListDatabasesInvoker 查询数据库列表
func (c *RdsClient) ListDatabasesInvoker(request *model.ListDatabasesRequest) *ListDatabasesInvoker {
	requestDef := GenReqDefForListDatabases()
	return &ListDatabasesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDbUsers 查询数据库用户列表
//
// 查询数据库用户列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDbUsers(request *model.ListDbUsersRequest) (*model.ListDbUsersResponse, error) {
	requestDef := GenReqDefForListDbUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDbUsersResponse), nil
	}
}

// ListDbUsersInvoker 查询数据库用户列表
func (c *RdsClient) ListDbUsersInvoker(request *model.ListDbUsersRequest) *ListDbUsersInvoker {
	requestDef := GenReqDefForListDbUsers()
	return &ListDbUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListInstanceAllProxyVersion 查询实例代理节点的引擎版本信息
//
// 获取某个实例下代理节点的引擎版本信息，用于版本升级判断。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListInstanceAllProxyVersion(request *model.ListInstanceAllProxyVersionRequest) (*model.ListInstanceAllProxyVersionResponse, error) {
	requestDef := GenReqDefForListInstanceAllProxyVersion()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListInstanceAllProxyVersionResponse), nil
	}
}

// ListInstanceAllProxyVersionInvoker 查询实例代理节点的引擎版本信息
func (c *RdsClient) ListInstanceAllProxyVersionInvoker(request *model.ListInstanceAllProxyVersionRequest) *ListInstanceAllProxyVersionInvoker {
	requestDef := GenReqDefForListInstanceAllProxyVersion()
	return &ListInstanceAllProxyVersionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetPwd 重置数据库密码
//
// 重置数据库密码.
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ResetPwd(request *model.ResetPwdRequest) (*model.ResetPwdResponse, error) {
	requestDef := GenReqDefForResetPwd()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetPwdResponse), nil
	}
}

// ResetPwdInvoker 重置数据库密码
func (c *RdsClient) ResetPwdInvoker(request *model.ResetPwdRequest) *ResetPwdInvoker {
	requestDef := GenReqDefForResetPwd()
	return &ResetPwdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// Revoke 解除数据库帐号权限
//
// 解除数据库帐号权限。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) Revoke(request *model.RevokeRequest) (*model.RevokeResponse, error) {
	requestDef := GenReqDefForRevoke()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RevokeResponse), nil
	}
}

// RevokeInvoker 解除数据库帐号权限
func (c *RdsClient) RevokeInvoker(request *model.RevokeRequest) *RevokeInvoker {
	requestDef := GenReqDefForRevoke()
	return &RevokeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetDbUserPwd 设置数据库账号密码
//
// 设置数据库账号密码
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetDbUserPwd(request *model.SetDbUserPwdRequest) (*model.SetDbUserPwdResponse, error) {
	requestDef := GenReqDefForSetDbUserPwd()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetDbUserPwdResponse), nil
	}
}

// SetDbUserPwdInvoker 设置数据库账号密码
func (c *RdsClient) SetDbUserPwdInvoker(request *model.SetDbUserPwdRequest) *SetDbUserPwdInvoker {
	requestDef := GenReqDefForSetDbUserPwd()
	return &SetDbUserPwdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetReadOnlySwitch 设置数据库用户只读参数
//
// 根据业务需求，设置数据库用户只读
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetReadOnlySwitch(request *model.SetReadOnlySwitchRequest) (*model.SetReadOnlySwitchResponse, error) {
	requestDef := GenReqDefForSetReadOnlySwitch()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetReadOnlySwitchResponse), nil
	}
}

// SetReadOnlySwitchInvoker 设置数据库用户只读参数
func (c *RdsClient) SetReadOnlySwitchInvoker(request *model.SetReadOnlySwitchRequest) *SetReadOnlySwitchInvoker {
	requestDef := GenReqDefForSetReadOnlySwitch()
	return &SetReadOnlySwitchInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowMySqlProxySlowLogList 查询数据库代理慢日志信息列表
//
// 查询数据库代理慢日志信息列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowMySqlProxySlowLogList(request *model.ShowMySqlProxySlowLogListRequest) (*model.ShowMySqlProxySlowLogListResponse, error) {
	requestDef := GenReqDefForShowMySqlProxySlowLogList()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowMySqlProxySlowLogListResponse), nil
	}
}

// ShowMySqlProxySlowLogListInvoker 查询数据库代理慢日志信息列表
func (c *RdsClient) ShowMySqlProxySlowLogListInvoker(request *model.ShowMySqlProxySlowLogListRequest) *ShowMySqlProxySlowLogListInvoker {
	requestDef := GenReqDefForShowMySqlProxySlowLogList()
	return &ShowMySqlProxySlowLogListInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchMySqlProxyEip 数据库代理绑定解绑弹性公网IP
//
// 数据库代理绑定解绑弹性公网IP。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchMySqlProxyEip(request *model.SwitchMySqlProxyEipRequest) (*model.SwitchMySqlProxyEipResponse, error) {
	requestDef := GenReqDefForSwitchMySqlProxyEip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchMySqlProxyEipResponse), nil
	}
}

// SwitchMySqlProxyEipInvoker 数据库代理绑定解绑弹性公网IP
func (c *RdsClient) SwitchMySqlProxyEipInvoker(request *model.SwitchMySqlProxyEipRequest) *SwitchMySqlProxyEipInvoker {
	requestDef := GenReqDefForSwitchMySqlProxyEip()
	return &SwitchMySqlProxyEipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchMySqlProxySlowLog 更改数据库代理慢日志上报开关
//
// 更改数据库代理慢日志上报开关。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchMySqlProxySlowLog(request *model.SwitchMySqlProxySlowLogRequest) (*model.SwitchMySqlProxySlowLogResponse, error) {
	requestDef := GenReqDefForSwitchMySqlProxySlowLog()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchMySqlProxySlowLogResponse), nil
	}
}

// SwitchMySqlProxySlowLogInvoker 更改数据库代理慢日志上报开关
func (c *RdsClient) SwitchMySqlProxySlowLogInvoker(request *model.SwitchMySqlProxySlowLogRequest) *SwitchMySqlProxySlowLogInvoker {
	requestDef := GenReqDefForSwitchMySqlProxySlowLog()
	return &SwitchMySqlProxySlowLogInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDatabase 修改指定实例的数据库备注
//
// 修改指定实例中的数据库备注。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDatabase(request *model.UpdateDatabaseRequest) (*model.UpdateDatabaseResponse, error) {
	requestDef := GenReqDefForUpdateDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDatabaseResponse), nil
	}
}

// UpdateDatabaseInvoker 修改指定实例的数据库备注
func (c *RdsClient) UpdateDatabaseInvoker(request *model.UpdateDatabaseRequest) *UpdateDatabaseInvoker {
	requestDef := GenReqDefForUpdateDatabase()
	return &UpdateDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDbUserComment 修改数据库用户名备注
//
// 修改数据库用户名备注
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDbUserComment(request *model.UpdateDbUserCommentRequest) (*model.UpdateDbUserCommentResponse, error) {
	requestDef := GenReqDefForUpdateDbUserComment()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDbUserCommentResponse), nil
	}
}

// UpdateDbUserCommentInvoker 修改数据库用户名备注
func (c *RdsClient) UpdateDbUserCommentInvoker(request *model.UpdateDbUserCommentRequest) *UpdateDbUserCommentInvoker {
	requestDef := GenReqDefForUpdateDbUserComment()
	return &UpdateDbUserCommentInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateHostPrivilege 修改实例下用户host信息
//
// 修改实例下用户host信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateHostPrivilege(request *model.UpdateHostPrivilegeRequest) (*model.UpdateHostPrivilegeResponse, error) {
	requestDef := GenReqDefForUpdateHostPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateHostPrivilegeResponse), nil
	}
}

// UpdateHostPrivilegeInvoker 修改实例下用户host信息
func (c *RdsClient) UpdateHostPrivilegeInvoker(request *model.UpdateHostPrivilegeRequest) *UpdateHostPrivilegeInvoker {
	requestDef := GenReqDefForUpdateHostPrivilege()
	return &UpdateHostPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateInstancesProxyPort 修改数据库代理端口号
//
// 修改数据库代理端口号。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateInstancesProxyPort(request *model.UpdateInstancesProxyPortRequest) (*model.UpdateInstancesProxyPortResponse, error) {
	requestDef := GenReqDefForUpdateInstancesProxyPort()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateInstancesProxyPortResponse), nil
	}
}

// UpdateInstancesProxyPortInvoker 修改数据库代理端口号
func (c *RdsClient) UpdateInstancesProxyPortInvoker(request *model.UpdateInstancesProxyPortRequest) *UpdateInstancesProxyPortInvoker {
	requestDef := GenReqDefForUpdateInstancesProxyPort()
	return &UpdateInstancesProxyPortInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AllowDbPrivilege 授权数据库帐号
//
// 在指定实例的数据库中, 设置帐号的权限。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) AllowDbPrivilege(request *model.AllowDbPrivilegeRequest) (*model.AllowDbPrivilegeResponse, error) {
	requestDef := GenReqDefForAllowDbPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AllowDbPrivilegeResponse), nil
	}
}

// AllowDbPrivilegeInvoker 授权数据库帐号
func (c *RdsClient) AllowDbPrivilegeInvoker(request *model.AllowDbPrivilegeRequest) *AllowDbPrivilegeInvoker {
	requestDef := GenReqDefForAllowDbPrivilege()
	return &AllowDbPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeProxyScale 数据库代理规格变更
//
// 数据库代理实例进行规格变更。
//
// - 调用接口前，您需要了解API 认证鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeProxyScale(request *model.ChangeProxyScaleRequest) (*model.ChangeProxyScaleResponse, error) {
	requestDef := GenReqDefForChangeProxyScale()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeProxyScaleResponse), nil
	}
}

// ChangeProxyScaleInvoker 数据库代理规格变更
func (c *RdsClient) ChangeProxyScaleInvoker(request *model.ChangeProxyScaleRequest) *ChangeProxyScaleInvoker {
	requestDef := GenReqDefForChangeProxyScale()
	return &ChangeProxyScaleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ChangeTheDelayThreshold 修改读写分离阈值
//
// 修改指定实例的读写分离延时阈值。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ChangeTheDelayThreshold(request *model.ChangeTheDelayThresholdRequest) (*model.ChangeTheDelayThresholdResponse, error) {
	requestDef := GenReqDefForChangeTheDelayThreshold()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ChangeTheDelayThresholdResponse), nil
	}
}

// ChangeTheDelayThresholdInvoker 修改读写分离阈值
func (c *RdsClient) ChangeTheDelayThresholdInvoker(request *model.ChangeTheDelayThresholdRequest) *ChangeTheDelayThresholdInvoker {
	requestDef := GenReqDefForChangeTheDelayThreshold()
	return &ChangeTheDelayThresholdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePostgresqlDatabase 创建数据库
//
// 在指定实例中创建数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreatePostgresqlDatabase(request *model.CreatePostgresqlDatabaseRequest) (*model.CreatePostgresqlDatabaseResponse, error) {
	requestDef := GenReqDefForCreatePostgresqlDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePostgresqlDatabaseResponse), nil
	}
}

// CreatePostgresqlDatabaseInvoker 创建数据库
func (c *RdsClient) CreatePostgresqlDatabaseInvoker(request *model.CreatePostgresqlDatabaseRequest) *CreatePostgresqlDatabaseInvoker {
	requestDef := GenReqDefForCreatePostgresqlDatabase()
	return &CreatePostgresqlDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePostgresqlDatabaseSchema 创建数据库SCHEMA
//
// 在指定实例的数据库中, 创建数据库schema。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreatePostgresqlDatabaseSchema(request *model.CreatePostgresqlDatabaseSchemaRequest) (*model.CreatePostgresqlDatabaseSchemaResponse, error) {
	requestDef := GenReqDefForCreatePostgresqlDatabaseSchema()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePostgresqlDatabaseSchemaResponse), nil
	}
}

// CreatePostgresqlDatabaseSchemaInvoker 创建数据库SCHEMA
func (c *RdsClient) CreatePostgresqlDatabaseSchemaInvoker(request *model.CreatePostgresqlDatabaseSchemaRequest) *CreatePostgresqlDatabaseSchemaInvoker {
	requestDef := GenReqDefForCreatePostgresqlDatabaseSchema()
	return &CreatePostgresqlDatabaseSchemaInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePostgresqlDbUser 创建数据库用户
//
// 在指定实例中创建数据库用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreatePostgresqlDbUser(request *model.CreatePostgresqlDbUserRequest) (*model.CreatePostgresqlDbUserResponse, error) {
	requestDef := GenReqDefForCreatePostgresqlDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePostgresqlDbUserResponse), nil
	}
}

// CreatePostgresqlDbUserInvoker 创建数据库用户
func (c *RdsClient) CreatePostgresqlDbUserInvoker(request *model.CreatePostgresqlDbUserRequest) *CreatePostgresqlDbUserInvoker {
	requestDef := GenReqDefForCreatePostgresqlDbUser()
	return &CreatePostgresqlDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePostgresqlExtension 创建插件
//
// 在指定数据库上创建插件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreatePostgresqlExtension(request *model.CreatePostgresqlExtensionRequest) (*model.CreatePostgresqlExtensionResponse, error) {
	requestDef := GenReqDefForCreatePostgresqlExtension()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePostgresqlExtensionResponse), nil
	}
}

// CreatePostgresqlExtensionInvoker 创建插件
func (c *RdsClient) CreatePostgresqlExtensionInvoker(request *model.CreatePostgresqlExtensionRequest) *CreatePostgresqlExtensionInvoker {
	requestDef := GenReqDefForCreatePostgresqlExtension()
	return &CreatePostgresqlExtensionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePostgresqlDatabase 删除数据库
//
// 删除数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeletePostgresqlDatabase(request *model.DeletePostgresqlDatabaseRequest) (*model.DeletePostgresqlDatabaseResponse, error) {
	requestDef := GenReqDefForDeletePostgresqlDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePostgresqlDatabaseResponse), nil
	}
}

// DeletePostgresqlDatabaseInvoker 删除数据库
func (c *RdsClient) DeletePostgresqlDatabaseInvoker(request *model.DeletePostgresqlDatabaseRequest) *DeletePostgresqlDatabaseInvoker {
	requestDef := GenReqDefForDeletePostgresqlDatabase()
	return &DeletePostgresqlDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePostgresqlDbUser 删除数据库用户
//
// 删除数据库用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeletePostgresqlDbUser(request *model.DeletePostgresqlDbUserRequest) (*model.DeletePostgresqlDbUserResponse, error) {
	requestDef := GenReqDefForDeletePostgresqlDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePostgresqlDbUserResponse), nil
	}
}

// DeletePostgresqlDbUserInvoker 删除数据库用户
func (c *RdsClient) DeletePostgresqlDbUserInvoker(request *model.DeletePostgresqlDbUserRequest) *DeletePostgresqlDbUserInvoker {
	requestDef := GenReqDefForDeletePostgresqlDbUser()
	return &DeletePostgresqlDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePostgresqlExtension 删除插件
//
// 在指定数据库上删除插件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeletePostgresqlExtension(request *model.DeletePostgresqlExtensionRequest) (*model.DeletePostgresqlExtensionResponse, error) {
	requestDef := GenReqDefForDeletePostgresqlExtension()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePostgresqlExtensionResponse), nil
	}
}

// DeletePostgresqlExtensionInvoker 删除插件
func (c *RdsClient) DeletePostgresqlExtensionInvoker(request *model.DeletePostgresqlExtensionRequest) *DeletePostgresqlExtensionInvoker {
	requestDef := GenReqDefForDeletePostgresqlExtension()
	return &DeletePostgresqlExtensionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecutePrivilegeDatabaseUserRole 授予用户角色
//
// 授予用户角色
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ExecutePrivilegeDatabaseUserRole(request *model.ExecutePrivilegeDatabaseUserRoleRequest) (*model.ExecutePrivilegeDatabaseUserRoleResponse, error) {
	requestDef := GenReqDefForExecutePrivilegeDatabaseUserRole()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecutePrivilegeDatabaseUserRoleResponse), nil
	}
}

// ExecutePrivilegeDatabaseUserRoleInvoker 授予用户角色
func (c *RdsClient) ExecutePrivilegeDatabaseUserRoleInvoker(request *model.ExecutePrivilegeDatabaseUserRoleRequest) *ExecutePrivilegeDatabaseUserRoleInvoker {
	requestDef := GenReqDefForExecutePrivilegeDatabaseUserRole()
	return &ExecutePrivilegeDatabaseUserRoleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExecuteRevokeDatabaseUserRole 撤回用户角色
//
// 撤回用户角色
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ExecuteRevokeDatabaseUserRole(request *model.ExecuteRevokeDatabaseUserRoleRequest) (*model.ExecuteRevokeDatabaseUserRoleResponse, error) {
	requestDef := GenReqDefForExecuteRevokeDatabaseUserRole()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExecuteRevokeDatabaseUserRoleResponse), nil
	}
}

// ExecuteRevokeDatabaseUserRoleInvoker 撤回用户角色
func (c *RdsClient) ExecuteRevokeDatabaseUserRoleInvoker(request *model.ExecuteRevokeDatabaseUserRoleRequest) *ExecuteRevokeDatabaseUserRoleInvoker {
	requestDef := GenReqDefForExecuteRevokeDatabaseUserRole()
	return &ExecuteRevokeDatabaseUserRoleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDatabaseUserRole 查询数据库角色信息
//
// 查询数据库角色信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDatabaseUserRole(request *model.ListDatabaseUserRoleRequest) (*model.ListDatabaseUserRoleResponse, error) {
	requestDef := GenReqDefForListDatabaseUserRole()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDatabaseUserRoleResponse), nil
	}
}

// ListDatabaseUserRoleInvoker 查询数据库角色信息
func (c *RdsClient) ListDatabaseUserRoleInvoker(request *model.ListDatabaseUserRoleRequest) *ListDatabaseUserRoleInvoker {
	requestDef := GenReqDefForListDatabaseUserRole()
	return &ListDatabaseUserRoleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlDatabaseSchemas 查询数据库SCHEMA列表
//
// 查询指定实例的数据库SCHEMA列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlDatabaseSchemas(request *model.ListPostgresqlDatabaseSchemasRequest) (*model.ListPostgresqlDatabaseSchemasResponse, error) {
	requestDef := GenReqDefForListPostgresqlDatabaseSchemas()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlDatabaseSchemasResponse), nil
	}
}

// ListPostgresqlDatabaseSchemasInvoker 查询数据库SCHEMA列表
func (c *RdsClient) ListPostgresqlDatabaseSchemasInvoker(request *model.ListPostgresqlDatabaseSchemasRequest) *ListPostgresqlDatabaseSchemasInvoker {
	requestDef := GenReqDefForListPostgresqlDatabaseSchemas()
	return &ListPostgresqlDatabaseSchemasInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlDatabases 查询数据库列表
//
// 查询指定实例中的数据库列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlDatabases(request *model.ListPostgresqlDatabasesRequest) (*model.ListPostgresqlDatabasesResponse, error) {
	requestDef := GenReqDefForListPostgresqlDatabases()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlDatabasesResponse), nil
	}
}

// ListPostgresqlDatabasesInvoker 查询数据库列表
func (c *RdsClient) ListPostgresqlDatabasesInvoker(request *model.ListPostgresqlDatabasesRequest) *ListPostgresqlDatabasesInvoker {
	requestDef := GenReqDefForListPostgresqlDatabases()
	return &ListPostgresqlDatabasesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlDbUserPaginated 查询数据库用户列表
//
// 在指定实例中查询数据库用户列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlDbUserPaginated(request *model.ListPostgresqlDbUserPaginatedRequest) (*model.ListPostgresqlDbUserPaginatedResponse, error) {
	requestDef := GenReqDefForListPostgresqlDbUserPaginated()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlDbUserPaginatedResponse), nil
	}
}

// ListPostgresqlDbUserPaginatedInvoker 查询数据库用户列表
func (c *RdsClient) ListPostgresqlDbUserPaginatedInvoker(request *model.ListPostgresqlDbUserPaginatedRequest) *ListPostgresqlDbUserPaginatedInvoker {
	requestDef := GenReqDefForListPostgresqlDbUserPaginated()
	return &ListPostgresqlDbUserPaginatedInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPostgresqlExtension 查询插件
//
// 获取指定数据库的插件信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPostgresqlExtension(request *model.ListPostgresqlExtensionRequest) (*model.ListPostgresqlExtensionResponse, error) {
	requestDef := GenReqDefForListPostgresqlExtension()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPostgresqlExtensionResponse), nil
	}
}

// ListPostgresqlExtensionInvoker 查询插件
func (c *RdsClient) ListPostgresqlExtensionInvoker(request *model.ListPostgresqlExtensionRequest) *ListPostgresqlExtensionInvoker {
	requestDef := GenReqDefForListPostgresqlExtension()
	return &ListPostgresqlExtensionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RevokePostgresqlDbPrivilege 解除数据库帐号权限
//
// 解除数据库帐号权限
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RevokePostgresqlDbPrivilege(request *model.RevokePostgresqlDbPrivilegeRequest) (*model.RevokePostgresqlDbPrivilegeResponse, error) {
	requestDef := GenReqDefForRevokePostgresqlDbPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RevokePostgresqlDbPrivilegeResponse), nil
	}
}

// RevokePostgresqlDbPrivilegeInvoker 解除数据库帐号权限
func (c *RdsClient) RevokePostgresqlDbPrivilegeInvoker(request *model.RevokePostgresqlDbPrivilegeRequest) *RevokePostgresqlDbPrivilegeInvoker {
	requestDef := GenReqDefForRevokePostgresqlDbPrivilege()
	return &RevokePostgresqlDbPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SearchQueryScaleComputeFlavors 查询数据库代理可变更的规格
//
// 查询数据库代理可变更的规格信息。
//
// - 调用接口前，您需要了解API 认证鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SearchQueryScaleComputeFlavors(request *model.SearchQueryScaleComputeFlavorsRequest) (*model.SearchQueryScaleComputeFlavorsResponse, error) {
	requestDef := GenReqDefForSearchQueryScaleComputeFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SearchQueryScaleComputeFlavorsResponse), nil
	}
}

// SearchQueryScaleComputeFlavorsInvoker 查询数据库代理可变更的规格
func (c *RdsClient) SearchQueryScaleComputeFlavorsInvoker(request *model.SearchQueryScaleComputeFlavorsRequest) *SearchQueryScaleComputeFlavorsInvoker {
	requestDef := GenReqDefForSearchQueryScaleComputeFlavors()
	return &SearchQueryScaleComputeFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SearchQueryScaleFlavors 查询数据库代理可变更的规格
//
// 查询数据库代理可变更的规格信息。
//
// - 调用接口前，您需要了解API 认证鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SearchQueryScaleFlavors(request *model.SearchQueryScaleFlavorsRequest) (*model.SearchQueryScaleFlavorsResponse, error) {
	requestDef := GenReqDefForSearchQueryScaleFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SearchQueryScaleFlavorsResponse), nil
	}
}

// SearchQueryScaleFlavorsInvoker 查询数据库代理可变更的规格
func (c *RdsClient) SearchQueryScaleFlavorsInvoker(request *model.SearchQueryScaleFlavorsRequest) *SearchQueryScaleFlavorsInvoker {
	requestDef := GenReqDefForSearchQueryScaleFlavors()
	return &SearchQueryScaleFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetDatabaseUserPrivilege 设置数据库用户权限
//
// 设置数据库用户权限：只读或可读写。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetDatabaseUserPrivilege(request *model.SetDatabaseUserPrivilegeRequest) (*model.SetDatabaseUserPrivilegeResponse, error) {
	requestDef := GenReqDefForSetDatabaseUserPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetDatabaseUserPrivilegeResponse), nil
	}
}

// SetDatabaseUserPrivilegeInvoker 设置数据库用户权限
func (c *RdsClient) SetDatabaseUserPrivilegeInvoker(request *model.SetDatabaseUserPrivilegeRequest) *SetDatabaseUserPrivilegeInvoker {
	requestDef := GenReqDefForSetDatabaseUserPrivilege()
	return &SetDatabaseUserPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetPostgresqlDbUserPwd 重置数据库帐号密码
//
// 重置指定数据库帐号的密码。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetPostgresqlDbUserPwd(request *model.SetPostgresqlDbUserPwdRequest) (*model.SetPostgresqlDbUserPwdResponse, error) {
	requestDef := GenReqDefForSetPostgresqlDbUserPwd()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetPostgresqlDbUserPwdResponse), nil
	}
}

// SetPostgresqlDbUserPwdInvoker 重置数据库帐号密码
func (c *RdsClient) SetPostgresqlDbUserPwdInvoker(request *model.SetPostgresqlDbUserPwdRequest) *SetPostgresqlDbUserPwdInvoker {
	requestDef := GenReqDefForSetPostgresqlDbUserPwd()
	return &SetPostgresqlDbUserPwdInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowInformationAboutDatabaseProxy 查询数据库代理信息
//
// 查询指定实例的数据库代理详细信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowInformationAboutDatabaseProxy(request *model.ShowInformationAboutDatabaseProxyRequest) (*model.ShowInformationAboutDatabaseProxyResponse, error) {
	requestDef := GenReqDefForShowInformationAboutDatabaseProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowInformationAboutDatabaseProxyResponse), nil
	}
}

// ShowInformationAboutDatabaseProxyInvoker 查询数据库代理信息
func (c *RdsClient) ShowInformationAboutDatabaseProxyInvoker(request *model.ShowInformationAboutDatabaseProxyRequest) *ShowInformationAboutDatabaseProxyInvoker {
	requestDef := GenReqDefForShowInformationAboutDatabaseProxy()
	return &ShowInformationAboutDatabaseProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowPostgresqlParamValue 获取实例指定参数的值
//
// 获取实例指定参数的值。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowPostgresqlParamValue(request *model.ShowPostgresqlParamValueRequest) (*model.ShowPostgresqlParamValueResponse, error) {
	requestDef := GenReqDefForShowPostgresqlParamValue()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowPostgresqlParamValueResponse), nil
	}
}

// ShowPostgresqlParamValueInvoker 获取实例指定参数的值
func (c *RdsClient) ShowPostgresqlParamValueInvoker(request *model.ShowPostgresqlParamValueRequest) *ShowPostgresqlParamValueInvoker {
	requestDef := GenReqDefForShowPostgresqlParamValue()
	return &ShowPostgresqlParamValueInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowRecoveryTimeWindow 查询wal日志恢复时间窗
//
// 查询wal日志恢复时间窗
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowRecoveryTimeWindow(request *model.ShowRecoveryTimeWindowRequest) (*model.ShowRecoveryTimeWindowResponse, error) {
	requestDef := GenReqDefForShowRecoveryTimeWindow()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowRecoveryTimeWindowResponse), nil
	}
}

// ShowRecoveryTimeWindowInvoker 查询wal日志恢复时间窗
func (c *RdsClient) ShowRecoveryTimeWindowInvoker(request *model.ShowRecoveryTimeWindowRequest) *ShowRecoveryTimeWindowInvoker {
	requestDef := GenReqDefForShowRecoveryTimeWindow()
	return &ShowRecoveryTimeWindowInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowReplayDelayStatus 获取wal日志延迟回放状态
//
// 获取wal日志延迟回放状态
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowReplayDelayStatus(request *model.ShowReplayDelayStatusRequest) (*model.ShowReplayDelayStatusResponse, error) {
	requestDef := GenReqDefForShowReplayDelayStatus()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowReplayDelayStatusResponse), nil
	}
}

// ShowReplayDelayStatusInvoker 获取wal日志延迟回放状态
func (c *RdsClient) ShowReplayDelayStatusInvoker(request *model.ShowReplayDelayStatusRequest) *ShowReplayDelayStatusInvoker {
	requestDef := GenReqDefForShowReplayDelayStatus()
	return &ShowReplayDelayStatusInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartDatabaseProxy 开启数据库代理
//
// 为指定实例开启数据库代理。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartDatabaseProxy(request *model.StartDatabaseProxyRequest) (*model.StartDatabaseProxyResponse, error) {
	requestDef := GenReqDefForStartDatabaseProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartDatabaseProxyResponse), nil
	}
}

// StartDatabaseProxyInvoker 开启数据库代理
func (c *RdsClient) StartDatabaseProxyInvoker(request *model.StartDatabaseProxyRequest) *StartDatabaseProxyInvoker {
	requestDef := GenReqDefForStartDatabaseProxy()
	return &StartDatabaseProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StopDatabaseProxy 关闭数据库代理
//
// 为指定实例关闭数据库代理。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StopDatabaseProxy(request *model.StopDatabaseProxyRequest) (*model.StopDatabaseProxyResponse, error) {
	requestDef := GenReqDefForStopDatabaseProxy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StopDatabaseProxyResponse), nil
	}
}

// StopDatabaseProxyInvoker 关闭数据库代理
func (c *RdsClient) StopDatabaseProxyInvoker(request *model.StopDatabaseProxyRequest) *StopDatabaseProxyInvoker {
	requestDef := GenReqDefForStopDatabaseProxy()
	return &StopDatabaseProxyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchLogReplay 中止/恢复wal日志回放
//
// 中止/恢复wal日志回放
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchLogReplay(request *model.SwitchLogReplayRequest) (*model.SwitchLogReplayResponse, error) {
	requestDef := GenReqDefForSwitchLogReplay()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchLogReplayResponse), nil
	}
}

// SwitchLogReplayInvoker 中止/恢复wal日志回放
func (c *RdsClient) SwitchLogReplayInvoker(request *model.SwitchLogReplayRequest) *SwitchLogReplayInvoker {
	requestDef := GenReqDefForSwitchLogReplay()
	return &SwitchLogReplayInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDatabaseOwner 修改数据库owner
//
// 修改数据库owner
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDatabaseOwner(request *model.UpdateDatabaseOwnerRequest) (*model.UpdateDatabaseOwnerResponse, error) {
	requestDef := GenReqDefForUpdateDatabaseOwner()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDatabaseOwnerResponse), nil
	}
}

// UpdateDatabaseOwnerInvoker 修改数据库owner
func (c *RdsClient) UpdateDatabaseOwnerInvoker(request *model.UpdateDatabaseOwnerRequest) *UpdateDatabaseOwnerInvoker {
	requestDef := GenReqDefForUpdateDatabaseOwner()
	return &UpdateDatabaseOwnerInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateDbUserPrivilege 数据库帐号授权
//
// 数据库帐号授权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateDbUserPrivilege(request *model.UpdateDbUserPrivilegeRequest) (*model.UpdateDbUserPrivilegeResponse, error) {
	requestDef := GenReqDefForUpdateDbUserPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateDbUserPrivilegeResponse), nil
	}
}

// UpdateDbUserPrivilegeInvoker 数据库帐号授权
func (c *RdsClient) UpdateDbUserPrivilegeInvoker(request *model.UpdateDbUserPrivilegeRequest) *UpdateDbUserPrivilegeInvoker {
	requestDef := GenReqDefForUpdateDbUserPrivilege()
	return &UpdateDbUserPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePostgresqlDatabase 修改指定实例的数据库备注
//
// 修改指定实例中的数据库备注。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdatePostgresqlDatabase(request *model.UpdatePostgresqlDatabaseRequest) (*model.UpdatePostgresqlDatabaseResponse, error) {
	requestDef := GenReqDefForUpdatePostgresqlDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePostgresqlDatabaseResponse), nil
	}
}

// UpdatePostgresqlDatabaseInvoker 修改指定实例的数据库备注
func (c *RdsClient) UpdatePostgresqlDatabaseInvoker(request *model.UpdatePostgresqlDatabaseRequest) *UpdatePostgresqlDatabaseInvoker {
	requestDef := GenReqDefForUpdatePostgresqlDatabase()
	return &UpdatePostgresqlDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePostgresqlDbUserComment 修改数据库用户名备注
//
// 修改数据库用户名备注
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdatePostgresqlDbUserComment(request *model.UpdatePostgresqlDbUserCommentRequest) (*model.UpdatePostgresqlDbUserCommentResponse, error) {
	requestDef := GenReqDefForUpdatePostgresqlDbUserComment()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePostgresqlDbUserCommentResponse), nil
	}
}

// UpdatePostgresqlDbUserCommentInvoker 修改数据库用户名备注
func (c *RdsClient) UpdatePostgresqlDbUserCommentInvoker(request *model.UpdatePostgresqlDbUserCommentRequest) *UpdatePostgresqlDbUserCommentInvoker {
	requestDef := GenReqDefForUpdatePostgresqlDbUserComment()
	return &UpdatePostgresqlDbUserCommentInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePostgresqlExtension 更新插件
//
// 在指定数据库上更新插件。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdatePostgresqlExtension(request *model.UpdatePostgresqlExtensionRequest) (*model.UpdatePostgresqlExtensionResponse, error) {
	requestDef := GenReqDefForUpdatePostgresqlExtension()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePostgresqlExtensionResponse), nil
	}
}

// UpdatePostgresqlExtensionInvoker 更新插件
func (c *RdsClient) UpdatePostgresqlExtensionInvoker(request *model.UpdatePostgresqlExtensionRequest) *UpdatePostgresqlExtensionInvoker {
	requestDef := GenReqDefForUpdatePostgresqlExtension()
	return &UpdatePostgresqlExtensionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdatePostgresqlParameterValue 修改实例指定参数的值
//
// 修改实例指定参数的值。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdatePostgresqlParameterValue(request *model.UpdatePostgresqlParameterValueRequest) (*model.UpdatePostgresqlParameterValueResponse, error) {
	requestDef := GenReqDefForUpdatePostgresqlParameterValue()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdatePostgresqlParameterValueResponse), nil
	}
}

// UpdatePostgresqlParameterValueInvoker 修改实例指定参数的值
func (c *RdsClient) UpdatePostgresqlParameterValueInvoker(request *model.UpdatePostgresqlParameterValueRequest) *UpdatePostgresqlParameterValueInvoker {
	requestDef := GenReqDefForUpdatePostgresqlParameterValue()
	return &UpdatePostgresqlParameterValueInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateReadWeight 修改读写分离权重
//
// 修改指定实例的读写分离权重。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateReadWeight(request *model.UpdateReadWeightRequest) (*model.UpdateReadWeightResponse, error) {
	requestDef := GenReqDefForUpdateReadWeight()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateReadWeightResponse), nil
	}
}

// UpdateReadWeightInvoker 修改读写分离权重
func (c *RdsClient) UpdateReadWeightInvoker(request *model.UpdateReadWeightRequest) *UpdateReadWeightInvoker {
	requestDef := GenReqDefForUpdateReadWeight()
	return &UpdateReadWeightInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateIntelligentKillSession 一键kill会话
//
// 一键kill会话
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateIntelligentKillSession(request *model.CreateIntelligentKillSessionRequest) (*model.CreateIntelligentKillSessionResponse, error) {
	requestDef := GenReqDefForCreateIntelligentKillSession()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateIntelligentKillSessionResponse), nil
	}
}

// CreateIntelligentKillSessionInvoker 一键kill会话
func (c *RdsClient) CreateIntelligentKillSessionInvoker(request *model.CreateIntelligentKillSessionRequest) *CreateIntelligentKillSessionInvoker {
	requestDef := GenReqDefForCreateIntelligentKillSession()
	return &CreateIntelligentKillSessionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// GetInstancesNoIndexTables 查询无索引表诊断数据
//
// 查询无索引表诊断数据
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) GetInstancesNoIndexTables(request *model.GetInstancesNoIndexTablesRequest) (*model.GetInstancesNoIndexTablesResponse, error) {
	requestDef := GenReqDefForGetInstancesNoIndexTables()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.GetInstancesNoIndexTablesResponse), nil
	}
}

// GetInstancesNoIndexTablesInvoker 查询无索引表诊断数据
func (c *RdsClient) GetInstancesNoIndexTablesInvoker(request *model.GetInstancesNoIndexTablesRequest) *GetInstancesNoIndexTablesInvoker {
	requestDef := GenReqDefForGetInstancesNoIndexTables()
	return &GetInstancesNoIndexTablesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// GetInstancesOpsResourceUsage 查询资源利用率
//
// 查询资源利用率
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) GetInstancesOpsResourceUsage(request *model.GetInstancesOpsResourceUsageRequest) (*model.GetInstancesOpsResourceUsageResponse, error) {
	requestDef := GenReqDefForGetInstancesOpsResourceUsage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.GetInstancesOpsResourceUsageResponse), nil
	}
}

// GetInstancesOpsResourceUsageInvoker 查询资源利用率
func (c *RdsClient) GetInstancesOpsResourceUsageInvoker(request *model.GetInstancesOpsResourceUsageRequest) *GetInstancesOpsResourceUsageInvoker {
	requestDef := GenReqDefForGetInstancesOpsResourceUsage()
	return &GetInstancesOpsResourceUsageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// QueryAutoSqlLimiting 查询自治限流规则
//
// 查询自治限流规则
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) QueryAutoSqlLimiting(request *model.QueryAutoSqlLimitingRequest) (*model.QueryAutoSqlLimitingResponse, error) {
	requestDef := GenReqDefForQueryAutoSqlLimiting()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.QueryAutoSqlLimitingResponse), nil
	}
}

// QueryAutoSqlLimitingInvoker 查询自治限流规则
func (c *RdsClient) QueryAutoSqlLimitingInvoker(request *model.QueryAutoSqlLimitingRequest) *QueryAutoSqlLimitingInvoker {
	requestDef := GenReqDefForQueryAutoSqlLimiting()
	return &QueryAutoSqlLimitingInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RotateAuditLog 触发审计日志轮转
//
// 触发审计日志轮转
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RotateAuditLog(request *model.RotateAuditLogRequest) (*model.RotateAuditLogResponse, error) {
	requestDef := GenReqDefForRotateAuditLog()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RotateAuditLogResponse), nil
	}
}

// RotateAuditLogInvoker 触发审计日志轮转
func (c *RdsClient) RotateAuditLogInvoker(request *model.RotateAuditLogRequest) *RotateAuditLogInvoker {
	requestDef := GenReqDefForRotateAuditLog()
	return &RotateAuditLogInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAgencyPolicy 查询可收缩委托策略
//
// 查询可收缩委托策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAgencyPolicy(request *model.ShowAgencyPolicyRequest) (*model.ShowAgencyPolicyResponse, error) {
	requestDef := GenReqDefForShowAgencyPolicy()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAgencyPolicyResponse), nil
	}
}

// ShowAgencyPolicyInvoker 查询可收缩委托策略
func (c *RdsClient) ShowAgencyPolicyInvoker(request *model.ShowAgencyPolicyRequest) *ShowAgencyPolicyInvoker {
	requestDef := GenReqDefForShowAgencyPolicy()
	return &ShowAgencyPolicyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowAutoCesAlarm 查询当前用户自动告警配置
//
// 查询当前用户自动告警配置
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowAutoCesAlarm(request *model.ShowAutoCesAlarmRequest) (*model.ShowAutoCesAlarmResponse, error) {
	requestDef := GenReqDefForShowAutoCesAlarm()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowAutoCesAlarmResponse), nil
	}
}

// ShowAutoCesAlarmInvoker 查询当前用户自动告警配置
func (c *RdsClient) ShowAutoCesAlarmInvoker(request *model.ShowAutoCesAlarmRequest) *ShowAutoCesAlarmInvoker {
	requestDef := GenReqDefForShowAutoCesAlarm()
	return &ShowAutoCesAlarmInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowDiskSpaceDiagnosis 查询磁盘容量趋势诊断结果
//
// 查询磁盘容量趋势诊断结果
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowDiskSpaceDiagnosis(request *model.ShowDiskSpaceDiagnosisRequest) (*model.ShowDiskSpaceDiagnosisResponse, error) {
	requestDef := GenReqDefForShowDiskSpaceDiagnosis()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowDiskSpaceDiagnosisResponse), nil
	}
}

// ShowDiskSpaceDiagnosisInvoker 查询磁盘容量趋势诊断结果
func (c *RdsClient) ShowDiskSpaceDiagnosisInvoker(request *model.ShowDiskSpaceDiagnosisRequest) *ShowDiskSpaceDiagnosisInvoker {
	requestDef := GenReqDefForShowDiskSpaceDiagnosis()
	return &ShowDiskSpaceDiagnosisInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowIntelligentKillSessionHistory 查询一键kill会话历史
//
// 查询一键kill会话历史
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowIntelligentKillSessionHistory(request *model.ShowIntelligentKillSessionHistoryRequest) (*model.ShowIntelligentKillSessionHistoryResponse, error) {
	requestDef := GenReqDefForShowIntelligentKillSessionHistory()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowIntelligentKillSessionHistoryResponse), nil
	}
}

// ShowIntelligentKillSessionHistoryInvoker 查询一键kill会话历史
func (c *RdsClient) ShowIntelligentKillSessionHistoryInvoker(request *model.ShowIntelligentKillSessionHistoryRequest) *ShowIntelligentKillSessionHistoryInvoker {
	requestDef := GenReqDefForShowIntelligentKillSessionHistory()
	return &ShowIntelligentKillSessionHistoryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowIntelligentKillSessionStatistic 查询一键kill会话实时统计信息
//
// 查询一键kill会话实时统计信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowIntelligentKillSessionStatistic(request *model.ShowIntelligentKillSessionStatisticRequest) (*model.ShowIntelligentKillSessionStatisticResponse, error) {
	requestDef := GenReqDefForShowIntelligentKillSessionStatistic()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowIntelligentKillSessionStatisticResponse), nil
	}
}

// ShowIntelligentKillSessionStatisticInvoker 查询一键kill会话实时统计信息
func (c *RdsClient) ShowIntelligentKillSessionStatisticInvoker(request *model.ShowIntelligentKillSessionStatisticRequest) *ShowIntelligentKillSessionStatisticInvoker {
	requestDef := GenReqDefForShowIntelligentKillSessionStatistic()
	return &ShowIntelligentKillSessionStatisticInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSqlDiagnosis 查询诊断项sql详情
//
// 查询诊断项sql详情
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowSqlDiagnosis(request *model.ShowSqlDiagnosisRequest) (*model.ShowSqlDiagnosisResponse, error) {
	requestDef := GenReqDefForShowSqlDiagnosis()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSqlDiagnosisResponse), nil
	}
}

// ShowSqlDiagnosisInvoker 查询诊断项sql详情
func (c *RdsClient) ShowSqlDiagnosisInvoker(request *model.ShowSqlDiagnosisRequest) *ShowSqlDiagnosisInvoker {
	requestDef := GenReqDefForShowSqlDiagnosis()
	return &ShowSqlDiagnosisInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AllowSqlserverDbUserPrivilege 授权数据库帐号
//
// 授权数据库帐号。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) AllowSqlserverDbUserPrivilege(request *model.AllowSqlserverDbUserPrivilegeRequest) (*model.AllowSqlserverDbUserPrivilegeResponse, error) {
	requestDef := GenReqDefForAllowSqlserverDbUserPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AllowSqlserverDbUserPrivilegeResponse), nil
	}
}

// AllowSqlserverDbUserPrivilegeInvoker 授权数据库帐号
func (c *RdsClient) AllowSqlserverDbUserPrivilegeInvoker(request *model.AllowSqlserverDbUserPrivilegeRequest) *AllowSqlserverDbUserPrivilegeInvoker {
	requestDef := GenReqDefForAllowSqlserverDbUserPrivilege()
	return &AllowSqlserverDbUserPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchAddMsdtcs 添加MSDTC
//
// 添加MSDTC相关主机host地址
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchAddMsdtcs(request *model.BatchAddMsdtcsRequest) (*model.BatchAddMsdtcsResponse, error) {
	requestDef := GenReqDefForBatchAddMsdtcs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchAddMsdtcsResponse), nil
	}
}

// BatchAddMsdtcsInvoker 添加MSDTC
func (c *RdsClient) BatchAddMsdtcsInvoker(request *model.BatchAddMsdtcsRequest) *BatchAddMsdtcsInvoker {
	requestDef := GenReqDefForBatchAddMsdtcs()
	return &BatchAddMsdtcsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchModifyPublication 批量修改发布
//
// 批量修改发布。只支持批量修改快照策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchModifyPublication(request *model.BatchModifyPublicationRequest) (*model.BatchModifyPublicationResponse, error) {
	requestDef := GenReqDefForBatchModifyPublication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchModifyPublicationResponse), nil
	}
}

// BatchModifyPublicationInvoker 批量修改发布
func (c *RdsClient) BatchModifyPublicationInvoker(request *model.BatchModifyPublicationRequest) *BatchModifyPublicationInvoker {
	requestDef := GenReqDefForBatchModifyPublication()
	return &BatchModifyPublicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchModifySubscription 批量修改订阅
//
// 批量修改订阅
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) BatchModifySubscription(request *model.BatchModifySubscriptionRequest) (*model.BatchModifySubscriptionResponse, error) {
	requestDef := GenReqDefForBatchModifySubscription()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchModifySubscriptionResponse), nil
	}
}

// BatchModifySubscriptionInvoker 批量修改订阅
func (c *RdsClient) BatchModifySubscriptionInvoker(request *model.BatchModifySubscriptionRequest) *BatchModifySubscriptionInvoker {
	requestDef := GenReqDefForBatchModifySubscription()
	return &BatchModifySubscriptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CollectPublicationMonitor 查询发布监控信息
//
// 查询发布监控信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CollectPublicationMonitor(request *model.CollectPublicationMonitorRequest) (*model.CollectPublicationMonitorResponse, error) {
	requestDef := GenReqDefForCollectPublicationMonitor()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CollectPublicationMonitorResponse), nil
	}
}

// CollectPublicationMonitorInvoker 查询发布监控信息
func (c *RdsClient) CollectPublicationMonitorInvoker(request *model.CollectPublicationMonitorRequest) *CollectPublicationMonitorInvoker {
	requestDef := GenReqDefForCollectPublicationMonitor()
	return &CollectPublicationMonitorInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CollectSubscriptionMonitor 查询订阅监控信息
//
// 查询订阅监控信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CollectSubscriptionMonitor(request *model.CollectSubscriptionMonitorRequest) (*model.CollectSubscriptionMonitorResponse, error) {
	requestDef := GenReqDefForCollectSubscriptionMonitor()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CollectSubscriptionMonitorResponse), nil
	}
}

// CollectSubscriptionMonitorInvoker 查询订阅监控信息
func (c *RdsClient) CollectSubscriptionMonitorInvoker(request *model.CollectSubscriptionMonitorRequest) *CollectSubscriptionMonitorInvoker {
	requestDef := GenReqDefForCollectSubscriptionMonitor()
	return &CollectSubscriptionMonitorInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CopyDatabase 复制数据库
//
// 复制数据库
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CopyDatabase(request *model.CopyDatabaseRequest) (*model.CopyDatabaseResponse, error) {
	requestDef := GenReqDefForCopyDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CopyDatabaseResponse), nil
	}
}

// CopyDatabaseInvoker 复制数据库
func (c *RdsClient) CopyDatabaseInvoker(request *model.CopyDatabaseRequest) *CopyDatabaseInvoker {
	requestDef := GenReqDefForCopyDatabase()
	return &CopyDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateDistribution 给当前实例配置分发服务器
//
// 给当前实例配置分发服务器
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateDistribution(request *model.CreateDistributionRequest) (*model.CreateDistributionResponse, error) {
	requestDef := GenReqDefForCreateDistribution()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateDistributionResponse), nil
	}
}

// CreateDistributionInvoker 给当前实例配置分发服务器
func (c *RdsClient) CreateDistributionInvoker(request *model.CreateDistributionRequest) *CreateDistributionInvoker {
	requestDef := GenReqDefForCreateDistribution()
	return &CreateDistributionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateJobSchedule 创建数据库定时任务策略
//
// 创建数据库定时任务策略。每个类型最多只能创建100个自定义策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateJobSchedule(request *model.CreateJobScheduleRequest) (*model.CreateJobScheduleResponse, error) {
	requestDef := GenReqDefForCreateJobSchedule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateJobScheduleResponse), nil
	}
}

// CreateJobScheduleInvoker 创建数据库定时任务策略
func (c *RdsClient) CreateJobScheduleInvoker(request *model.CreateJobScheduleRequest) *CreateJobScheduleInvoker {
	requestDef := GenReqDefForCreateJobSchedule()
	return &CreateJobScheduleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreatePublication 创建发布
//
// 创建发布
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreatePublication(request *model.CreatePublicationRequest) (*model.CreatePublicationResponse, error) {
	requestDef := GenReqDefForCreatePublication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreatePublicationResponse), nil
	}
}

// CreatePublicationInvoker 创建发布
func (c *RdsClient) CreatePublicationInvoker(request *model.CreatePublicationRequest) *CreatePublicationInvoker {
	requestDef := GenReqDefForCreatePublication()
	return &CreatePublicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSqlserverDatabase 创建数据库
//
// 创建数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateSqlserverDatabase(request *model.CreateSqlserverDatabaseRequest) (*model.CreateSqlserverDatabaseResponse, error) {
	requestDef := GenReqDefForCreateSqlserverDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSqlserverDatabaseResponse), nil
	}
}

// CreateSqlserverDatabaseInvoker 创建数据库
func (c *RdsClient) CreateSqlserverDatabaseInvoker(request *model.CreateSqlserverDatabaseRequest) *CreateSqlserverDatabaseInvoker {
	requestDef := GenReqDefForCreateSqlserverDatabase()
	return &CreateSqlserverDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSqlserverDbUser 创建数据库用户
//
// 创建数据库用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateSqlserverDbUser(request *model.CreateSqlserverDbUserRequest) (*model.CreateSqlserverDbUserResponse, error) {
	requestDef := GenReqDefForCreateSqlserverDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSqlserverDbUserResponse), nil
	}
}

// CreateSqlserverDbUserInvoker 创建数据库用户
func (c *RdsClient) CreateSqlserverDbUserInvoker(request *model.CreateSqlserverDbUserRequest) *CreateSqlserverDbUserInvoker {
	requestDef := GenReqDefForCreateSqlserverDbUser()
	return &CreateSqlserverDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSubscription 创建订阅
//
// 创建订阅
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateSubscription(request *model.CreateSubscriptionRequest) (*model.CreateSubscriptionResponse, error) {
	requestDef := GenReqDefForCreateSubscription()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSubscriptionResponse), nil
	}
}

// CreateSubscriptionInvoker 创建订阅
func (c *RdsClient) CreateSubscriptionInvoker(request *model.CreateSubscriptionRequest) *CreateSubscriptionInvoker {
	requestDef := GenReqDefForCreateSubscription()
	return &CreateSubscriptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteDistribution 删除当前实例的分发服务器
//
// 删除当前实例的分发服务器
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteDistribution(request *model.DeleteDistributionRequest) (*model.DeleteDistributionResponse, error) {
	requestDef := GenReqDefForDeleteDistribution()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteDistributionResponse), nil
	}
}

// DeleteDistributionInvoker 删除当前实例的分发服务器
func (c *RdsClient) DeleteDistributionInvoker(request *model.DeleteDistributionRequest) *DeleteDistributionInvoker {
	requestDef := GenReqDefForDeleteDistribution()
	return &DeleteDistributionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteJobSchedule 删除数据库定时任务策略
//
// 删除数据库定时任务策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteJobSchedule(request *model.DeleteJobScheduleRequest) (*model.DeleteJobScheduleResponse, error) {
	requestDef := GenReqDefForDeleteJobSchedule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteJobScheduleResponse), nil
	}
}

// DeleteJobScheduleInvoker 删除数据库定时任务策略
func (c *RdsClient) DeleteJobScheduleInvoker(request *model.DeleteJobScheduleRequest) *DeleteJobScheduleInvoker {
	requestDef := GenReqDefForDeleteJobSchedule()
	return &DeleteJobScheduleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteMsdtcLocalHost 删除MSDTC
//
// 删除MSDTC相关主机host地址
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteMsdtcLocalHost(request *model.DeleteMsdtcLocalHostRequest) (*model.DeleteMsdtcLocalHostResponse, error) {
	requestDef := GenReqDefForDeleteMsdtcLocalHost()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteMsdtcLocalHostResponse), nil
	}
}

// DeleteMsdtcLocalHostInvoker 删除MSDTC
func (c *RdsClient) DeleteMsdtcLocalHostInvoker(request *model.DeleteMsdtcLocalHostRequest) *DeleteMsdtcLocalHostInvoker {
	requestDef := GenReqDefForDeleteMsdtcLocalHost()
	return &DeleteMsdtcLocalHostInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeletePublication 删除发布
//
// 删除发布
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeletePublication(request *model.DeletePublicationRequest) (*model.DeletePublicationResponse, error) {
	requestDef := GenReqDefForDeletePublication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeletePublicationResponse), nil
	}
}

// DeletePublicationInvoker 删除发布
func (c *RdsClient) DeletePublicationInvoker(request *model.DeletePublicationRequest) *DeletePublicationInvoker {
	requestDef := GenReqDefForDeletePublication()
	return &DeletePublicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSqlserverDatabase 删除数据库
//
// 删除数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSqlserverDatabase(request *model.DeleteSqlserverDatabaseRequest) (*model.DeleteSqlserverDatabaseResponse, error) {
	requestDef := GenReqDefForDeleteSqlserverDatabase()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSqlserverDatabaseResponse), nil
	}
}

// DeleteSqlserverDatabaseInvoker 删除数据库
func (c *RdsClient) DeleteSqlserverDatabaseInvoker(request *model.DeleteSqlserverDatabaseRequest) *DeleteSqlserverDatabaseInvoker {
	requestDef := GenReqDefForDeleteSqlserverDatabase()
	return &DeleteSqlserverDatabaseInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSqlserverDatabaseEx 删除数据库
//
// 删除数据库。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSqlserverDatabaseEx(request *model.DeleteSqlserverDatabaseExRequest) (*model.DeleteSqlserverDatabaseExResponse, error) {
	requestDef := GenReqDefForDeleteSqlserverDatabaseEx()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSqlserverDatabaseExResponse), nil
	}
}

// DeleteSqlserverDatabaseExInvoker 删除数据库
func (c *RdsClient) DeleteSqlserverDatabaseExInvoker(request *model.DeleteSqlserverDatabaseExRequest) *DeleteSqlserverDatabaseExInvoker {
	requestDef := GenReqDefForDeleteSqlserverDatabaseEx()
	return &DeleteSqlserverDatabaseExInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSqlserverDbUser 删除数据库用户
//
// 删除数据库用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSqlserverDbUser(request *model.DeleteSqlserverDbUserRequest) (*model.DeleteSqlserverDbUserResponse, error) {
	requestDef := GenReqDefForDeleteSqlserverDbUser()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSqlserverDbUserResponse), nil
	}
}

// DeleteSqlserverDbUserInvoker 删除数据库用户
func (c *RdsClient) DeleteSqlserverDbUserInvoker(request *model.DeleteSqlserverDbUserRequest) *DeleteSqlserverDbUserInvoker {
	requestDef := GenReqDefForDeleteSqlserverDbUser()
	return &DeleteSqlserverDbUserInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSubscription 删除订阅
//
// 删除订阅
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSubscription(request *model.DeleteSubscriptionRequest) (*model.DeleteSubscriptionResponse, error) {
	requestDef := GenReqDefForDeleteSubscription()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSubscriptionResponse), nil
	}
}

// DeleteSubscriptionInvoker 删除订阅
func (c *RdsClient) DeleteSubscriptionInvoker(request *model.DeleteSubscriptionRequest) *DeleteSubscriptionInvoker {
	requestDef := GenReqDefForDeleteSubscription()
	return &DeleteSubscriptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAuthorizedSqlserverDbUsers 查询指定数据库的已授权用户
//
// 查询指定数据库的已授权用户。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAuthorizedSqlserverDbUsers(request *model.ListAuthorizedSqlserverDbUsersRequest) (*model.ListAuthorizedSqlserverDbUsersResponse, error) {
	requestDef := GenReqDefForListAuthorizedSqlserverDbUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAuthorizedSqlserverDbUsersResponse), nil
	}
}

// ListAuthorizedSqlserverDbUsersInvoker 查询指定数据库的已授权用户
func (c *RdsClient) ListAuthorizedSqlserverDbUsersInvoker(request *model.ListAuthorizedSqlserverDbUsersRequest) *ListAuthorizedSqlserverDbUsersInvoker {
	requestDef := GenReqDefForListAuthorizedSqlserverDbUsers()
	return &ListAuthorizedSqlserverDbUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBusinessPartners 查询云市场服务商列表
//
// 查询云市场服务商列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListBusinessPartners(request *model.ListBusinessPartnersRequest) (*model.ListBusinessPartnersResponse, error) {
	requestDef := GenReqDefForListBusinessPartners()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBusinessPartnersResponse), nil
	}
}

// ListBusinessPartnersInvoker 查询云市场服务商列表
func (c *RdsClient) ListBusinessPartnersInvoker(request *model.ListBusinessPartnersRequest) *ListBusinessPartnersInvoker {
	requestDef := GenReqDefForListBusinessPartners()
	return &ListBusinessPartnersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDbAgentJobHistorySteps 查询数据库代理作业执行历史步骤
//
// 查询数据库代理作业执行历史步骤。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDbAgentJobHistorySteps(request *model.ListDbAgentJobHistoryStepsRequest) (*model.ListDbAgentJobHistoryStepsResponse, error) {
	requestDef := GenReqDefForListDbAgentJobHistorySteps()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDbAgentJobHistoryStepsResponse), nil
	}
}

// ListDbAgentJobHistoryStepsInvoker 查询数据库代理作业执行历史步骤
func (c *RdsClient) ListDbAgentJobHistoryStepsInvoker(request *model.ListDbAgentJobHistoryStepsRequest) *ListDbAgentJobHistoryStepsInvoker {
	requestDef := GenReqDefForListDbAgentJobHistorySteps()
	return &ListDbAgentJobHistoryStepsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDbAgentJobHistorys 查询数据库代理作业执行历史
//
// 查询数据库代理作业执行历史。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDbAgentJobHistorys(request *model.ListDbAgentJobHistorysRequest) (*model.ListDbAgentJobHistorysResponse, error) {
	requestDef := GenReqDefForListDbAgentJobHistorys()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDbAgentJobHistorysResponse), nil
	}
}

// ListDbAgentJobHistorysInvoker 查询数据库代理作业执行历史
func (c *RdsClient) ListDbAgentJobHistorysInvoker(request *model.ListDbAgentJobHistorysRequest) *ListDbAgentJobHistorysInvoker {
	requestDef := GenReqDefForListDbAgentJobHistorys()
	return &ListDbAgentJobHistorysInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDbAgentJobs 查询数据库代理作业列表
//
// 查询数据库代理作业列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDbAgentJobs(request *model.ListDbAgentJobsRequest) (*model.ListDbAgentJobsResponse, error) {
	requestDef := GenReqDefForListDbAgentJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDbAgentJobsResponse), nil
	}
}

// ListDbAgentJobsInvoker 查询数据库代理作业列表
func (c *RdsClient) ListDbAgentJobsInvoker(request *model.ListDbAgentJobsRequest) *ListDbAgentJobsInvoker {
	requestDef := GenReqDefForListDbAgentJobs()
	return &ListDbAgentJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDistribution 查询当前实例配置的分发服务器
//
// 查询当前实例配置的分发服务器
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDistribution(request *model.ListDistributionRequest) (*model.ListDistributionResponse, error) {
	requestDef := GenReqDefForListDistribution()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDistributionResponse), nil
	}
}

// ListDistributionInvoker 查询当前实例配置的分发服务器
func (c *RdsClient) ListDistributionInvoker(request *model.ListDistributionRequest) *ListDistributionInvoker {
	requestDef := GenReqDefForListDistribution()
	return &ListDistributionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListDistributorInstances 查询可配置为当前实例分发服务器的实例列表
//
// 查询可配置为当前实例分发服务器的实例列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListDistributorInstances(request *model.ListDistributorInstancesRequest) (*model.ListDistributorInstancesResponse, error) {
	requestDef := GenReqDefForListDistributorInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListDistributorInstancesResponse), nil
	}
}

// ListDistributorInstancesInvoker 查询可配置为当前实例分发服务器的实例列表
func (c *RdsClient) ListDistributorInstancesInvoker(request *model.ListDistributorInstancesRequest) *ListDistributorInstancesInvoker {
	requestDef := GenReqDefForListDistributorInstances()
	return &ListDistributorInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListJobSchedules 查询数据库定时任务策略
//
// 查询数据库定时任务策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListJobSchedules(request *model.ListJobSchedulesRequest) (*model.ListJobSchedulesResponse, error) {
	requestDef := GenReqDefForListJobSchedules()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListJobSchedulesResponse), nil
	}
}

// ListJobSchedulesInvoker 查询数据库定时任务策略
func (c *RdsClient) ListJobSchedulesInvoker(request *model.ListJobSchedulesRequest) *ListJobSchedulesInvoker {
	requestDef := GenReqDefForListJobSchedules()
	return &ListJobSchedulesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMarketplaceEngineProducts 查询云市场引擎商品列表
//
// 查询云市场引擎商品列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListMarketplaceEngineProducts(request *model.ListMarketplaceEngineProductsRequest) (*model.ListMarketplaceEngineProductsResponse, error) {
	requestDef := GenReqDefForListMarketplaceEngineProducts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMarketplaceEngineProductsResponse), nil
	}
}

// ListMarketplaceEngineProductsInvoker 查询云市场引擎商品列表
func (c *RdsClient) ListMarketplaceEngineProductsInvoker(request *model.ListMarketplaceEngineProductsRequest) *ListMarketplaceEngineProductsInvoker {
	requestDef := GenReqDefForListMarketplaceEngineProducts()
	return &ListMarketplaceEngineProductsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListMsdtcHosts 查询MSDTC的hosts信息
//
// 查询MSDTC的hosts信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListMsdtcHosts(request *model.ListMsdtcHostsRequest) (*model.ListMsdtcHostsResponse, error) {
	requestDef := GenReqDefForListMsdtcHosts()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListMsdtcHostsResponse), nil
	}
}

// ListMsdtcHostsInvoker 查询MSDTC的hosts信息
func (c *RdsClient) ListMsdtcHostsInvoker(request *model.ListMsdtcHostsRequest) *ListMsdtcHostsInvoker {
	requestDef := GenReqDefForListMsdtcHosts()
	return &ListMsdtcHostsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPublications 查询实例发布信息
//
// 查询实例发布信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPublications(request *model.ListPublicationsRequest) (*model.ListPublicationsResponse, error) {
	requestDef := GenReqDefForListPublications()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPublicationsResponse), nil
	}
}

// ListPublicationsInvoker 查询实例发布信息
func (c *RdsClient) ListPublicationsInvoker(request *model.ListPublicationsRequest) *ListPublicationsInvoker {
	requestDef := GenReqDefForListPublications()
	return &ListPublicationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListPublications4Subscription 查询实例可选的发布
//
// 查询实例可选的RDS for SQL Server实例的发布
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListPublications4Subscription(request *model.ListPublications4SubscriptionRequest) (*model.ListPublications4SubscriptionResponse, error) {
	requestDef := GenReqDefForListPublications4Subscription()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListPublications4SubscriptionResponse), nil
	}
}

// ListPublications4SubscriptionInvoker 查询实例可选的发布
func (c *RdsClient) ListPublications4SubscriptionInvoker(request *model.ListPublications4SubscriptionRequest) *ListPublications4SubscriptionInvoker {
	requestDef := GenReqDefForListPublications4Subscription()
	return &ListPublications4SubscriptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListRemoteDb 查询远程SQL Server数据库列表
//
// 查询远程SQL Server数据库列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListRemoteDb(request *model.ListRemoteDbRequest) (*model.ListRemoteDbResponse, error) {
	requestDef := GenReqDefForListRemoteDb()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListRemoteDbResponse), nil
	}
}

// ListRemoteDbInvoker 查询远程SQL Server数据库列表
func (c *RdsClient) ListRemoteDbInvoker(request *model.ListRemoteDbRequest) *ListRemoteDbInvoker {
	requestDef := GenReqDefForListRemoteDb()
	return &ListRemoteDbInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListReplicationErrors 查询发布订阅报错列表
//
// 查询发布订阅报错列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListReplicationErrors(request *model.ListReplicationErrorsRequest) (*model.ListReplicationErrorsResponse, error) {
	requestDef := GenReqDefForListReplicationErrors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListReplicationErrorsResponse), nil
	}
}

// ListReplicationErrorsInvoker 查询发布订阅报错列表
func (c *RdsClient) ListReplicationErrorsInvoker(request *model.ListReplicationErrorsRequest) *ListReplicationErrorsInvoker {
	requestDef := GenReqDefForListReplicationErrors()
	return &ListReplicationErrorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListReplicationProfiles 查询发布订阅配置文件列表
//
// 查询发布订阅配置文件列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListReplicationProfiles(request *model.ListReplicationProfilesRequest) (*model.ListReplicationProfilesResponse, error) {
	requestDef := GenReqDefForListReplicationProfiles()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListReplicationProfilesResponse), nil
	}
}

// ListReplicationProfilesInvoker 查询发布订阅配置文件列表
func (c *RdsClient) ListReplicationProfilesInvoker(request *model.ListReplicationProfilesRequest) *ListReplicationProfilesInvoker {
	requestDef := GenReqDefForListReplicationProfiles()
	return &ListReplicationProfilesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSqlserverDatabases 查询数据库列表
//
// 查询数据库列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSqlserverDatabases(request *model.ListSqlserverDatabasesRequest) (*model.ListSqlserverDatabasesResponse, error) {
	requestDef := GenReqDefForListSqlserverDatabases()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSqlserverDatabasesResponse), nil
	}
}

// ListSqlserverDatabasesInvoker 查询数据库列表
func (c *RdsClient) ListSqlserverDatabasesInvoker(request *model.ListSqlserverDatabasesRequest) *ListSqlserverDatabasesInvoker {
	requestDef := GenReqDefForListSqlserverDatabases()
	return &ListSqlserverDatabasesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSqlserverDbUsers 查询数据库用户列表
//
// 查询数据库用户列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSqlserverDbUsers(request *model.ListSqlserverDbUsersRequest) (*model.ListSqlserverDbUsersResponse, error) {
	requestDef := GenReqDefForListSqlserverDbUsers()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSqlserverDbUsersResponse), nil
	}
}

// ListSqlserverDbUsersInvoker 查询数据库用户列表
func (c *RdsClient) ListSqlserverDbUsersInvoker(request *model.ListSqlserverDbUsersRequest) *ListSqlserverDbUsersInvoker {
	requestDef := GenReqDefForListSqlserverDbUsers()
	return &ListSqlserverDbUsersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSubscriberInstances 查询可配置为当前实例订阅服务器的实例列表
//
// 查询可配置为当前实例订阅服务器的实例列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSubscriberInstances(request *model.ListSubscriberInstancesRequest) (*model.ListSubscriberInstancesResponse, error) {
	requestDef := GenReqDefForListSubscriberInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSubscriberInstancesResponse), nil
	}
}

// ListSubscriberInstancesInvoker 查询可配置为当前实例订阅服务器的实例列表
func (c *RdsClient) ListSubscriberInstancesInvoker(request *model.ListSubscriberInstancesRequest) *ListSubscriberInstancesInvoker {
	requestDef := GenReqDefForListSubscriberInstances()
	return &ListSubscriberInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSubscriptions 查询实例订阅信息
//
// 查询实例订阅信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSubscriptions(request *model.ListSubscriptionsRequest) (*model.ListSubscriptionsResponse, error) {
	requestDef := GenReqDefForListSubscriptions()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSubscriptionsResponse), nil
	}
}

// ListSubscriptionsInvoker 查询实例订阅信息
func (c *RdsClient) ListSubscriptionsInvoker(request *model.ListSubscriptionsRequest) *ListSubscriptionsInvoker {
	requestDef := GenReqDefForListSubscriptions()
	return &ListSubscriptionsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyCollation 修改实例字符集
//
// 修改实例字符集。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyCollation(request *model.ModifyCollationRequest) (*model.ModifyCollationResponse, error) {
	requestDef := GenReqDefForModifyCollation()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyCollationResponse), nil
	}
}

// ModifyCollationInvoker 修改实例字符集
func (c *RdsClient) ModifyCollationInvoker(request *model.ModifyCollationRequest) *ModifyCollationInvoker {
	requestDef := GenReqDefForModifyCollation()
	return &ModifyCollationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyDbAgentJob 修改数据库代理作业
//
// 修改数据库代理作业。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyDbAgentJob(request *model.ModifyDbAgentJobRequest) (*model.ModifyDbAgentJobResponse, error) {
	requestDef := GenReqDefForModifyDbAgentJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyDbAgentJobResponse), nil
	}
}

// ModifyDbAgentJobInvoker 修改数据库代理作业
func (c *RdsClient) ModifyDbAgentJobInvoker(request *model.ModifyDbAgentJobRequest) *ModifyDbAgentJobInvoker {
	requestDef := GenReqDefForModifyDbAgentJob()
	return &ModifyDbAgentJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyJobSchedule 修改数据库定时任务策略
//
// 修改数据库定时任务策略
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyJobSchedule(request *model.ModifyJobScheduleRequest) (*model.ModifyJobScheduleResponse, error) {
	requestDef := GenReqDefForModifyJobSchedule()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyJobScheduleResponse), nil
	}
}

// ModifyJobScheduleInvoker 修改数据库定时任务策略
func (c *RdsClient) ModifyJobScheduleInvoker(request *model.ModifyJobScheduleRequest) *ModifyJobScheduleInvoker {
	requestDef := GenReqDefForModifyJobSchedule()
	return &ModifyJobScheduleInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifyPublication 修改发布
//
// 修改发布
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifyPublication(request *model.ModifyPublicationRequest) (*model.ModifyPublicationResponse, error) {
	requestDef := GenReqDefForModifyPublication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifyPublicationResponse), nil
	}
}

// ModifyPublicationInvoker 修改发布
func (c *RdsClient) ModifyPublicationInvoker(request *model.ModifyPublicationRequest) *ModifyPublicationInvoker {
	requestDef := GenReqDefForModifyPublication()
	return &ModifyPublicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RefreshPublicationSnapshot 重新生成发布快照
//
// 重新生成发布快照。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RefreshPublicationSnapshot(request *model.RefreshPublicationSnapshotRequest) (*model.RefreshPublicationSnapshotResponse, error) {
	requestDef := GenReqDefForRefreshPublicationSnapshot()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RefreshPublicationSnapshotResponse), nil
	}
}

// RefreshPublicationSnapshotInvoker 重新生成发布快照
func (c *RdsClient) RefreshPublicationSnapshotInvoker(request *model.RefreshPublicationSnapshotRequest) *RefreshPublicationSnapshotInvoker {
	requestDef := GenReqDefForRefreshPublicationSnapshot()
	return &RefreshPublicationSnapshotInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RefreshSubscription 重新生成订阅
//
// 重新生成订阅。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RefreshSubscription(request *model.RefreshSubscriptionRequest) (*model.RefreshSubscriptionResponse, error) {
	requestDef := GenReqDefForRefreshSubscription()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RefreshSubscriptionResponse), nil
	}
}

// RefreshSubscriptionInvoker 重新生成订阅
func (c *RdsClient) RefreshSubscriptionInvoker(request *model.RefreshSubscriptionRequest) *RefreshSubscriptionInvoker {
	requestDef := GenReqDefForRefreshSubscription()
	return &RefreshSubscriptionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestartDbAgentJob 重启数据库代理作业
//
// 重启数据库代理作业。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestartDbAgentJob(request *model.RestartDbAgentJobRequest) (*model.RestartDbAgentJobResponse, error) {
	requestDef := GenReqDefForRestartDbAgentJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestartDbAgentJobResponse), nil
	}
}

// RestartDbAgentJobInvoker 重启数据库代理作业
func (c *RdsClient) RestartDbAgentJobInvoker(request *model.RestartDbAgentJobRequest) *RestartDbAgentJobInvoker {
	requestDef := GenReqDefForRestartDbAgentJob()
	return &RestartDbAgentJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RevokeSqlserverDbUserPrivilege 解除数据库帐号权限
//
// 解除数据库帐号权限。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RevokeSqlserverDbUserPrivilege(request *model.RevokeSqlserverDbUserPrivilegeRequest) (*model.RevokeSqlserverDbUserPrivilegeResponse, error) {
	requestDef := GenReqDefForRevokeSqlserverDbUserPrivilege()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RevokeSqlserverDbUserPrivilegeResponse), nil
	}
}

// RevokeSqlserverDbUserPrivilegeInvoker 解除数据库帐号权限
func (c *RdsClient) RevokeSqlserverDbUserPrivilegeInvoker(request *model.RevokeSqlserverDbUserPrivilegeRequest) *RevokeSqlserverDbUserPrivilegeInvoker {
	requestDef := GenReqDefForRevokeSqlserverDbUserPrivilege()
	return &RevokeSqlserverDbUserPrivilegeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetInstancesDbShrink 收缩数据库日志
//
// 收缩数据库日志
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetInstancesDbShrink(request *model.SetInstancesDbShrinkRequest) (*model.SetInstancesDbShrinkResponse, error) {
	requestDef := GenReqDefForSetInstancesDbShrink()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetInstancesDbShrinkResponse), nil
	}
}

// SetInstancesDbShrinkInvoker 收缩数据库日志
func (c *RdsClient) SetInstancesDbShrinkInvoker(request *model.SetInstancesDbShrinkRequest) *SetInstancesDbShrinkInvoker {
	requestDef := GenReqDefForSetInstancesDbShrink()
	return &SetInstancesDbShrinkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SetInstancesNewDbShrink 收缩数据库日志
//
// 收缩数据库日志
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SetInstancesNewDbShrink(request *model.SetInstancesNewDbShrinkRequest) (*model.SetInstancesNewDbShrinkResponse, error) {
	requestDef := GenReqDefForSetInstancesNewDbShrink()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SetInstancesNewDbShrinkResponse), nil
	}
}

// SetInstancesNewDbShrinkInvoker 收缩数据库日志
func (c *RdsClient) SetInstancesNewDbShrinkInvoker(request *model.SetInstancesNewDbShrinkRequest) *SetInstancesNewDbShrinkInvoker {
	requestDef := GenReqDefForSetInstancesNewDbShrink()
	return &SetInstancesNewDbShrinkInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchDbAgentJob 禁用启动切换数据库代理作业
//
// 禁用启动切换数据库代理作业。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchDbAgentJob(request *model.SwitchDbAgentJobRequest) (*model.SwitchDbAgentJobResponse, error) {
	requestDef := GenReqDefForSwitchDbAgentJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchDbAgentJobResponse), nil
	}
}

// SwitchDbAgentJobInvoker 禁用启动切换数据库代理作业
func (c *RdsClient) SwitchDbAgentJobInvoker(request *model.SwitchDbAgentJobRequest) *SwitchDbAgentJobInvoker {
	requestDef := GenReqDefForSwitchDbAgentJob()
	return &SwitchDbAgentJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SyncReplicationMetadata 同步发布订阅元数据
//
// 同步发布订阅元数据。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SyncReplicationMetadata(request *model.SyncReplicationMetadataRequest) (*model.SyncReplicationMetadataResponse, error) {
	requestDef := GenReqDefForSyncReplicationMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SyncReplicationMetadataResponse), nil
	}
}

// SyncReplicationMetadataInvoker 同步发布订阅元数据
func (c *RdsClient) SyncReplicationMetadataInvoker(request *model.SyncReplicationMetadataRequest) *SyncReplicationMetadataInvoker {
	requestDef := GenReqDefForSyncReplicationMetadata()
	return &SyncReplicationMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateStatistics 更新统计信息
//
// 更新统计信息
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) UpdateStatistics(request *model.UpdateStatisticsRequest) (*model.UpdateStatisticsResponse, error) {
	requestDef := GenReqDefForUpdateStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateStatisticsResponse), nil
	}
}

// UpdateStatisticsInvoker 更新统计信息
func (c *RdsClient) UpdateStatisticsInvoker(request *model.UpdateStatisticsRequest) *UpdateStatisticsInvoker {
	requestDef := GenReqDefForUpdateStatistics()
	return &UpdateStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ValidateInstanceConnection 登录测试
//
// RDS for SQL Server实例间或与远程SQL Server数据库的连通性测试
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ValidateInstanceConnection(request *model.ValidateInstanceConnectionRequest) (*model.ValidateInstanceConnectionResponse, error) {
	requestDef := GenReqDefForValidateInstanceConnection()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ValidateInstanceConnectionResponse), nil
	}
}

// ValidateInstanceConnectionInvoker 登录测试
func (c *RdsClient) ValidateInstanceConnectionInvoker(request *model.ValidateInstanceConnectionRequest) *ValidateInstanceConnectionInvoker {
	requestDef := GenReqDefForValidateInstanceConnection()
	return &ValidateInstanceConnectionInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CloseAutoSqlLimiting 关闭自治限流
//
// 关闭指定实例的自治限流功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CloseAutoSqlLimiting(request *model.CloseAutoSqlLimitingRequest) (*model.CloseAutoSqlLimitingResponse, error) {
	requestDef := GenReqDefForCloseAutoSqlLimiting()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CloseAutoSqlLimitingResponse), nil
	}
}

// CloseAutoSqlLimitingInvoker 关闭自治限流
func (c *RdsClient) CloseAutoSqlLimitingInvoker(request *model.CloseAutoSqlLimitingRequest) *CloseAutoSqlLimitingInvoker {
	requestDef := GenReqDefForCloseAutoSqlLimiting()
	return &CloseAutoSqlLimitingInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSqlStatistics 查询sql统计列表
//
// 查询sql统计列表
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSqlStatistics(request *model.ListSqlStatisticsRequest) (*model.ListSqlStatisticsResponse, error) {
	requestDef := GenReqDefForListSqlStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSqlStatisticsResponse), nil
	}
}

// ListSqlStatisticsInvoker 查询sql统计列表
func (c *RdsClient) ListSqlStatisticsInvoker(request *model.ListSqlStatisticsRequest) *ListSqlStatisticsInvoker {
	requestDef := GenReqDefForListSqlStatistics()
	return &ListSqlStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// OpenAutoSqlLimiting 设置自治限流
//
// 设置指定实例的自治限流功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) OpenAutoSqlLimiting(request *model.OpenAutoSqlLimitingRequest) (*model.OpenAutoSqlLimitingResponse, error) {
	requestDef := GenReqDefForOpenAutoSqlLimiting()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.OpenAutoSqlLimitingResponse), nil
	}
}

// OpenAutoSqlLimitingInvoker 设置自治限流
func (c *RdsClient) OpenAutoSqlLimitingInvoker(request *model.OpenAutoSqlLimitingRequest) *OpenAutoSqlLimitingInvoker {
	requestDef := GenReqDefForOpenAutoSqlLimiting()
	return &OpenAutoSqlLimitingInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetViewSqlStatistics sql统计视图重置
//
// sql统计视图重置
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ResetViewSqlStatistics(request *model.ResetViewSqlStatisticsRequest) (*model.ResetViewSqlStatisticsResponse, error) {
	requestDef := GenReqDefForResetViewSqlStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetViewSqlStatisticsResponse), nil
	}
}

// ResetViewSqlStatisticsInvoker sql统计视图重置
func (c *RdsClient) ResetViewSqlStatisticsInvoker(request *model.ResetViewSqlStatisticsRequest) *ResetViewSqlStatisticsInvoker {
	requestDef := GenReqDefForResetViewSqlStatistics()
	return &ResetViewSqlStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateSupabaseApplication 创建Supabase应用
//
// 创建Supabase应用。支持两类路径：
// 1) 同时创建托管的PostgreSQL实例（manage_type&#x3D;newly_instance）；
// 2) 关联已有PostgreSQL实例（manage_type&#x3D;existed_instance）。
// 异步接口，返回job_id（按需）或order_id（包周期）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) CreateSupabaseApplication(request *model.CreateSupabaseApplicationRequest) (*model.CreateSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForCreateSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateSupabaseApplicationResponse), nil
	}
}

// CreateSupabaseApplicationInvoker 创建Supabase应用
func (c *RdsClient) CreateSupabaseApplicationInvoker(request *model.CreateSupabaseApplicationRequest) *CreateSupabaseApplicationInvoker {
	requestDef := GenReqDefForCreateSupabaseApplication()
	return &CreateSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteSupabaseApplication 删除Supabase应用
//
// 删除Supabase应用。仅删除应用本身，保留底层PG实例及关联关系。
// 注：HTTP无请求体，delete_instance字段不对外暴露，恒为仅删应用。
// PG级联删除为反向触发（PG删→自动删关联Supabase）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) DeleteSupabaseApplication(request *model.DeleteSupabaseApplicationRequest) (*model.DeleteSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForDeleteSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteSupabaseApplicationResponse), nil
	}
}

// DeleteSupabaseApplicationInvoker 删除Supabase应用
func (c *RdsClient) DeleteSupabaseApplicationInvoker(request *model.DeleteSupabaseApplicationRequest) *DeleteSupabaseApplicationInvoker {
	requestDef := GenReqDefForDeleteSupabaseApplication()
	return &DeleteSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListAiApplications 查询AI应用列表
//
// 查询AI应用列表，含应用状态和关联PG实例信息。删除应用前通常先调此接口定位目标。支持按type过滤Supabase应用。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListAiApplications(request *model.ListAiApplicationsRequest) (*model.ListAiApplicationsResponse, error) {
	requestDef := GenReqDefForListAiApplications()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListAiApplicationsResponse), nil
	}
}

// ListAiApplicationsInvoker 查询AI应用列表
func (c *RdsClient) ListAiApplicationsInvoker(request *model.ListAiApplicationsRequest) *ListAiApplicationsInvoker {
	requestDef := GenReqDefForListAiApplications()
	return &ListAiApplicationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSupabaseApplicationApiKeys 查询Supabase应用ApiKey列表
//
// 分页查询ApiKey元数据。列表不含明文。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSupabaseApplicationApiKeys(request *model.ListSupabaseApplicationApiKeysRequest) (*model.ListSupabaseApplicationApiKeysResponse, error) {
	requestDef := GenReqDefForListSupabaseApplicationApiKeys()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSupabaseApplicationApiKeysResponse), nil
	}
}

// ListSupabaseApplicationApiKeysInvoker 查询Supabase应用ApiKey列表
func (c *RdsClient) ListSupabaseApplicationApiKeysInvoker(request *model.ListSupabaseApplicationApiKeysRequest) *ListSupabaseApplicationApiKeysInvoker {
	requestDef := GenReqDefForListSupabaseApplicationApiKeys()
	return &ListSupabaseApplicationApiKeysInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSupabaseApplicationFlavors 查询Supabase应用规格列表
//
// 查询可用规格，含每个AZ的可售状态和支持版本。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ListSupabaseApplicationFlavors(request *model.ListSupabaseApplicationFlavorsRequest) (*model.ListSupabaseApplicationFlavorsResponse, error) {
	requestDef := GenReqDefForListSupabaseApplicationFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSupabaseApplicationFlavorsResponse), nil
	}
}

// ListSupabaseApplicationFlavorsInvoker 查询Supabase应用规格列表
func (c *RdsClient) ListSupabaseApplicationFlavorsInvoker(request *model.ListSupabaseApplicationFlavorsRequest) *ListSupabaseApplicationFlavorsInvoker {
	requestDef := GenReqDefForListSupabaseApplicationFlavors()
	return &ListSupabaseApplicationFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifySupabaseApplicationAuthConfig 修改Supabase应用Auth配置
//
// 部分更新：仅更新传入的非空字段，省略字段保留原值（@JsonInclude NON_EMPTY）。
// enable_github&#x3D;false时清空github子字段；enable_email_sign_up&#x3D;false时清空smtp_config子字段。
// 秘密字段（smtp_pwd、oauth_client_secret）需通过受控方式输入，show不返回故不会回显覆盖。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifySupabaseApplicationAuthConfig(request *model.ModifySupabaseApplicationAuthConfigRequest) (*model.ModifySupabaseApplicationAuthConfigResponse, error) {
	requestDef := GenReqDefForModifySupabaseApplicationAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifySupabaseApplicationAuthConfigResponse), nil
	}
}

// ModifySupabaseApplicationAuthConfigInvoker 修改Supabase应用Auth配置
func (c *RdsClient) ModifySupabaseApplicationAuthConfigInvoker(request *model.ModifySupabaseApplicationAuthConfigRequest) *ModifySupabaseApplicationAuthConfigInvoker {
	requestDef := GenReqDefForModifySupabaseApplicationAuthConfig()
	return &ModifySupabaseApplicationAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifySupabaseApplicationPassword 修改Supabase应用密码
//
// 可单独修改应用密码或实例密码，但不能同时为空。不修改底层PG其他账号。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifySupabaseApplicationPassword(request *model.ModifySupabaseApplicationPasswordRequest) (*model.ModifySupabaseApplicationPasswordResponse, error) {
	requestDef := GenReqDefForModifySupabaseApplicationPassword()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifySupabaseApplicationPasswordResponse), nil
	}
}

// ModifySupabaseApplicationPasswordInvoker 修改Supabase应用密码
func (c *RdsClient) ModifySupabaseApplicationPasswordInvoker(request *model.ModifySupabaseApplicationPasswordRequest) *ModifySupabaseApplicationPasswordInvoker {
	requestDef := GenReqDefForModifySupabaseApplicationPassword()
	return &ModifySupabaseApplicationPasswordInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ModifySupabaseApplicationStorage 修改Supabase应用Storage配置
//
// enabled&#x3D;false时bucket_name/ak/sk必须全空；enabled&#x3D;true时全必填。
// show不返回sk，故部分更新省略sk即保留。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ModifySupabaseApplicationStorage(request *model.ModifySupabaseApplicationStorageRequest) (*model.ModifySupabaseApplicationStorageResponse, error) {
	requestDef := GenReqDefForModifySupabaseApplicationStorage()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ModifySupabaseApplicationStorageResponse), nil
	}
}

// ModifySupabaseApplicationStorageInvoker 修改Supabase应用Storage配置
func (c *RdsClient) ModifySupabaseApplicationStorageInvoker(request *model.ModifySupabaseApplicationStorageRequest) *ModifySupabaseApplicationStorageInvoker {
	requestDef := GenReqDefForModifySupabaseApplicationStorage()
	return &ModifySupabaseApplicationStorageInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ResetSupabaseApplicationApiKey 重置Supabase应用ApiKey
//
// 异步重置ApiKey。agent异步动作成功后，旧Key置deleted、新Key置normal，同事务原子切换。
// 新Key不沿用旧Key ID。返回job_id，需轮询list_job_info。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ResetSupabaseApplicationApiKey(request *model.ResetSupabaseApplicationApiKeyRequest) (*model.ResetSupabaseApplicationApiKeyResponse, error) {
	requestDef := GenReqDefForResetSupabaseApplicationApiKey()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ResetSupabaseApplicationApiKeyResponse), nil
	}
}

// ResetSupabaseApplicationApiKeyInvoker 重置Supabase应用ApiKey
func (c *RdsClient) ResetSupabaseApplicationApiKeyInvoker(request *model.ResetSupabaseApplicationApiKeyRequest) *ResetSupabaseApplicationApiKeyInvoker {
	requestDef := GenReqDefForResetSupabaseApplicationApiKey()
	return &ResetSupabaseApplicationApiKeyInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestartSupabaseApplication 重启Supabase应用
//
// 异步重启Supabase应用。返回job_id，需轮询list_job_info。无requestBody。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) RestartSupabaseApplication(request *model.RestartSupabaseApplicationRequest) (*model.RestartSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForRestartSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestartSupabaseApplicationResponse), nil
	}
}

// RestartSupabaseApplicationInvoker 重启Supabase应用
func (c *RdsClient) RestartSupabaseApplicationInvoker(request *model.RestartSupabaseApplicationRequest) *RestartSupabaseApplicationInvoker {
	requestDef := GenReqDefForRestartSupabaseApplication()
	return &RestartSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSupabaseApplication 查询Supabase应用详情
//
// 查询Supabase应用详情，含运行状态、关联PG、SSL/EIP/Storage配置等。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowSupabaseApplication(request *model.ShowSupabaseApplicationRequest) (*model.ShowSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForShowSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSupabaseApplicationResponse), nil
	}
}

// ShowSupabaseApplicationInvoker 查询Supabase应用详情
func (c *RdsClient) ShowSupabaseApplicationInvoker(request *model.ShowSupabaseApplicationRequest) *ShowSupabaseApplicationInvoker {
	requestDef := GenReqDefForShowSupabaseApplication()
	return &ShowSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSupabaseApplicationApiKeyValue 查询Supabase应用ApiKey明文值
//
// 受控查看指定ApiKey的明文值。敏感操作，需明确授权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowSupabaseApplicationApiKeyValue(request *model.ShowSupabaseApplicationApiKeyValueRequest) (*model.ShowSupabaseApplicationApiKeyValueResponse, error) {
	requestDef := GenReqDefForShowSupabaseApplicationApiKeyValue()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSupabaseApplicationApiKeyValueResponse), nil
	}
}

// ShowSupabaseApplicationApiKeyValueInvoker 查询Supabase应用ApiKey明文值
func (c *RdsClient) ShowSupabaseApplicationApiKeyValueInvoker(request *model.ShowSupabaseApplicationApiKeyValueRequest) *ShowSupabaseApplicationApiKeyValueInvoker {
	requestDef := GenReqDefForShowSupabaseApplicationApiKeyValue()
	return &ShowSupabaseApplicationApiKeyValueInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowSupabaseApplicationAuthConfig 查询Supabase应用Auth配置
//
// 查询Auth配置。敏感秘密（smtp_pwd、oauth_client_secret）在响应中省略，非脱敏占位。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) ShowSupabaseApplicationAuthConfig(request *model.ShowSupabaseApplicationAuthConfigRequest) (*model.ShowSupabaseApplicationAuthConfigResponse, error) {
	requestDef := GenReqDefForShowSupabaseApplicationAuthConfig()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowSupabaseApplicationAuthConfigResponse), nil
	}
}

// ShowSupabaseApplicationAuthConfigInvoker 查询Supabase应用Auth配置
func (c *RdsClient) ShowSupabaseApplicationAuthConfigInvoker(request *model.ShowSupabaseApplicationAuthConfigRequest) *ShowSupabaseApplicationAuthConfigInvoker {
	requestDef := GenReqDefForShowSupabaseApplicationAuthConfig()
	return &ShowSupabaseApplicationAuthConfigInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StartSupabaseApplication 启动Supabase应用
//
// 异步启动Supabase应用。返回job_id，需轮询list_job_info。无requestBody。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StartSupabaseApplication(request *model.StartSupabaseApplicationRequest) (*model.StartSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForStartSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StartSupabaseApplicationResponse), nil
	}
}

// StartSupabaseApplicationInvoker 启动Supabase应用
func (c *RdsClient) StartSupabaseApplicationInvoker(request *model.StartSupabaseApplicationRequest) *StartSupabaseApplicationInvoker {
	requestDef := GenReqDefForStartSupabaseApplication()
	return &StartSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// StopSupabaseApplication 停止Supabase应用
//
// 异步停止Supabase应用。返回job_id，需轮询list_job_info。无requestBody。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) StopSupabaseApplication(request *model.StopSupabaseApplicationRequest) (*model.StopSupabaseApplicationResponse, error) {
	requestDef := GenReqDefForStopSupabaseApplication()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.StopSupabaseApplicationResponse), nil
	}
}

// StopSupabaseApplicationInvoker 停止Supabase应用
func (c *RdsClient) StopSupabaseApplicationInvoker(request *model.StopSupabaseApplicationRequest) *StopSupabaseApplicationInvoker {
	requestDef := GenReqDefForStopSupabaseApplication()
	return &StopSupabaseApplicationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchSupabaseApplicationEipBind 绑定或解绑Supabase应用EIP
//
// 异步绑定/解绑EIP。is_bind&#x3D;true时public_ip_id和public_ip_address必填。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchSupabaseApplicationEipBind(request *model.SwitchSupabaseApplicationEipBindRequest) (*model.SwitchSupabaseApplicationEipBindResponse, error) {
	requestDef := GenReqDefForSwitchSupabaseApplicationEipBind()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchSupabaseApplicationEipBindResponse), nil
	}
}

// SwitchSupabaseApplicationEipBindInvoker 绑定或解绑Supabase应用EIP
func (c *RdsClient) SwitchSupabaseApplicationEipBindInvoker(request *model.SwitchSupabaseApplicationEipBindRequest) *SwitchSupabaseApplicationEipBindInvoker {
	requestDef := GenReqDefForSwitchSupabaseApplicationEipBind()
	return &SwitchSupabaseApplicationEipBindInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// SwitchSupabaseApplicationSsl 开启或关闭Supabase应用SSL
//
// 异步开关SSL。enable_ssl&#x3D;false时cert_id必须为空；enable_ssl&#x3D;true时cert_id必填。
// SSL切换后需手动同步Auth相关URL协议（http&lt;-&gt;https），否则认证可能故障。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) SwitchSupabaseApplicationSsl(request *model.SwitchSupabaseApplicationSslRequest) (*model.SwitchSupabaseApplicationSslResponse, error) {
	requestDef := GenReqDefForSwitchSupabaseApplicationSsl()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.SwitchSupabaseApplicationSslResponse), nil
	}
}

// SwitchSupabaseApplicationSslInvoker 开启或关闭Supabase应用SSL
func (c *RdsClient) SwitchSupabaseApplicationSslInvoker(request *model.SwitchSupabaseApplicationSslRequest) *SwitchSupabaseApplicationSslInvoker {
	requestDef := GenReqDefForSwitchSupabaseApplicationSsl()
	return &SwitchSupabaseApplicationSslInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// GetAvailableVpcs 根据实例ID和管理网子网信息，返回可用的数据子网
//
// 根据实例ID和管理网子网信息，返回可用的数据子网。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *RdsClient) GetAvailableVpcs(request *model.GetAvailableVpcsRequest) (*model.GetAvailableVpcsResponse, error) {
	requestDef := GenReqDefForGetAvailableVpcs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.GetAvailableVpcsResponse), nil
	}
}

// GetAvailableVpcsInvoker 根据实例ID和管理网子网信息，返回可用的数据子网
func (c *RdsClient) GetAvailableVpcsInvoker(request *model.GetAvailableVpcsRequest) *GetAvailableVpcsInvoker {
	requestDef := GenReqDefForGetAvailableVpcs()
	return &GetAvailableVpcsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}
