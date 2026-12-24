package v3

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/model"
)

type AddPostgresqlHbaConfInvoker struct {
	*invoker.BaseInvoker
}

func (i *AddPostgresqlHbaConfInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AddPostgresqlHbaConfInvoker) Invoke() (*model.AddPostgresqlHbaConfResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AddPostgresqlHbaConfResponse), nil
	}
}

type ApplyConfigurationAsyncInvoker struct {
	*invoker.BaseInvoker
}

func (i *ApplyConfigurationAsyncInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ApplyConfigurationAsyncInvoker) Invoke() (*model.ApplyConfigurationAsyncResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ApplyConfigurationAsyncResponse), nil
	}
}

type AttachEipInvoker struct {
	*invoker.BaseInvoker
}

func (i *AttachEipInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AttachEipInvoker) Invoke() (*model.AttachEipResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AttachEipResponse), nil
	}
}

type BatchDeleteInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDeleteInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDeleteInstanceInvoker) Invoke() (*model.BatchDeleteInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteInstanceResponse), nil
	}
}

type BatchDeleteManualBackupInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDeleteManualBackupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDeleteManualBackupInvoker) Invoke() (*model.BatchDeleteManualBackupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteManualBackupResponse), nil
	}
}

type BatchExecuteEventsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchExecuteEventsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchExecuteEventsInvoker) Invoke() (*model.BatchExecuteEventsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchExecuteEventsResponse), nil
	}
}

type BatchResizeFlavorInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchResizeFlavorInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchResizeFlavorInvoker) Invoke() (*model.BatchResizeFlavorResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchResizeFlavorResponse), nil
	}
}

type BatchRestoreDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchRestoreDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchRestoreDatabaseInvoker) Invoke() (*model.BatchRestoreDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchRestoreDatabaseResponse), nil
	}
}

type BatchRestorePostgreSqlTablesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchRestorePostgreSqlTablesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchRestorePostgreSqlTablesInvoker) Invoke() (*model.BatchRestorePostgreSqlTablesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchRestorePostgreSqlTablesResponse), nil
	}
}

type BatchStopInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchStopInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchStopInstanceInvoker) Invoke() (*model.BatchStopInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchStopInstanceResponse), nil
	}
}

type BatchTagAddActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchTagAddActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchTagAddActionInvoker) Invoke() (*model.BatchTagAddActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchTagAddActionResponse), nil
	}
}

type BatchTagDelActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchTagDelActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchTagDelActionInvoker) Invoke() (*model.BatchTagDelActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchTagDelActionResponse), nil
	}
}

type BatchUpgradeInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchUpgradeInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchUpgradeInstancesInvoker) Invoke() (*model.BatchUpgradeInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchUpgradeInstancesResponse), nil
	}
}

type ChangeBackupConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeBackupConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeBackupConfigInvoker) Invoke() (*model.ChangeBackupConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeBackupConfigResponse), nil
	}
}

type ChangeFailoverModeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeFailoverModeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeFailoverModeInvoker) Invoke() (*model.ChangeFailoverModeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeFailoverModeResponse), nil
	}
}

type ChangeFailoverStrategyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeFailoverStrategyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeFailoverStrategyInvoker) Invoke() (*model.ChangeFailoverStrategyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeFailoverStrategyResponse), nil
	}
}

type ChangeOpsWindowInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeOpsWindowInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeOpsWindowInvoker) Invoke() (*model.ChangeOpsWindowResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeOpsWindowResponse), nil
	}
}

type CheckInstanceForUpgradeInvoker struct {
	*invoker.BaseInvoker
}

func (i *CheckInstanceForUpgradeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CheckInstanceForUpgradeInvoker) Invoke() (*model.CheckInstanceForUpgradeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CheckInstanceForUpgradeResponse), nil
	}
}

type CheckWeakpwdInvoker struct {
	*invoker.BaseInvoker
}

func (i *CheckWeakpwdInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CheckWeakpwdInvoker) Invoke() (*model.CheckWeakpwdResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CheckWeakpwdResponse), nil
	}
}

type CollectInstanceStatisticInvoker struct {
	*invoker.BaseInvoker
}

func (i *CollectInstanceStatisticInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CollectInstanceStatisticInvoker) Invoke() (*model.CollectInstanceStatisticResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CollectInstanceStatisticResponse), nil
	}
}

type CompareConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *CompareConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CompareConfigurationInvoker) Invoke() (*model.CompareConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CompareConfigurationResponse), nil
	}
}

type CopyConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *CopyConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CopyConfigurationInvoker) Invoke() (*model.CopyConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CopyConfigurationResponse), nil
	}
}

type CreateBinlogMergeInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateBinlogMergeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateBinlogMergeInvoker) Invoke() (*model.CreateBinlogMergeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateBinlogMergeResponse), nil
	}
}

type CreateConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateConfigurationInvoker) Invoke() (*model.CreateConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateConfigurationResponse), nil
	}
}

type CreateDiskSpaceDiagnosisInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDiskSpaceDiagnosisInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDiskSpaceDiagnosisInvoker) Invoke() (*model.CreateDiskSpaceDiagnosisResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDiskSpaceDiagnosisResponse), nil
	}
}

type CreateDnsNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDnsNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDnsNameInvoker) Invoke() (*model.CreateDnsNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDnsNameResponse), nil
	}
}

type CreateDrsJobTaskInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDrsJobTaskInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDrsJobTaskInvoker) Invoke() (*model.CreateDrsJobTaskResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDrsJobTaskResponse), nil
	}
}

type CreateInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateInstanceInvoker) Invoke() (*model.CreateInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateInstanceResponse), nil
	}
}

type CreateInstanceIam5Invoker struct {
	*invoker.BaseInvoker
}

func (i *CreateInstanceIam5Invoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateInstanceIam5Invoker) Invoke() (*model.CreateInstanceIam5Response, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateInstanceIam5Response), nil
	}
}

type CreateManualBackupInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateManualBackupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateManualBackupInvoker) Invoke() (*model.CreateManualBackupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateManualBackupResponse), nil
	}
}

type CreateRdSforMySqlProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateRdSforMySqlProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateRdSforMySqlProxyInvoker) Invoke() (*model.CreateRdSforMySqlProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateRdSforMySqlProxyResponse), nil
	}
}

type CreateRebuildSlaveInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateRebuildSlaveInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateRebuildSlaveInvoker) Invoke() (*model.CreateRebuildSlaveResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateRebuildSlaveResponse), nil
	}
}

type CreateRestoreInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateRestoreInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateRestoreInstanceInvoker) Invoke() (*model.CreateRestoreInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateRestoreInstanceResponse), nil
	}
}

type CreateSqlLimitInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateSqlLimitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateSqlLimitInvoker) Invoke() (*model.CreateSqlLimitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateSqlLimitResponse), nil
	}
}

type CreateXelLogDownloadInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateXelLogDownloadInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateXelLogDownloadInvoker) Invoke() (*model.CreateXelLogDownloadResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateXelLogDownloadResponse), nil
	}
}

type DeleteBackupSelectionInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteBackupSelectionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteBackupSelectionInvoker) Invoke() (*model.DeleteBackupSelectionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteBackupSelectionResponse), nil
	}
}

type DeleteBinlogMergeInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteBinlogMergeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteBinlogMergeInvoker) Invoke() (*model.DeleteBinlogMergeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteBinlogMergeResponse), nil
	}
}

type DeleteConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteConfigurationInvoker) Invoke() (*model.DeleteConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteConfigurationResponse), nil
	}
}

type DeleteDisasterRecoveryInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteDisasterRecoveryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteDisasterRecoveryInvoker) Invoke() (*model.DeleteDisasterRecoveryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteDisasterRecoveryResponse), nil
	}
}

type DeleteInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteInstanceInvoker) Invoke() (*model.DeleteInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteInstanceResponse), nil
	}
}

type DeleteJobInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteJobInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteJobInvoker) Invoke() (*model.DeleteJobResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteJobResponse), nil
	}
}

type DeleteLogLtsConfigsInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteLogLtsConfigsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteLogLtsConfigsInvoker) Invoke() (*model.DeleteLogLtsConfigsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteLogLtsConfigsResponse), nil
	}
}

type DeleteManualBackupInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteManualBackupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteManualBackupInvoker) Invoke() (*model.DeleteManualBackupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteManualBackupResponse), nil
	}
}

type DeletePostgresqlHbaConfInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeletePostgresqlHbaConfInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeletePostgresqlHbaConfInvoker) Invoke() (*model.DeletePostgresqlHbaConfResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeletePostgresqlHbaConfResponse), nil
	}
}

type DeleteRdSforMySqlProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteRdSforMySqlProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteRdSforMySqlProxyInvoker) Invoke() (*model.DeleteRdSforMySqlProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteRdSforMySqlProxyResponse), nil
	}
}

type DeleteSqlLimitInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSqlLimitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSqlLimitInvoker) Invoke() (*model.DeleteSqlLimitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSqlLimitResponse), nil
	}
}

type DownloadErrorlogInvoker struct {
	*invoker.BaseInvoker
}

func (i *DownloadErrorlogInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DownloadErrorlogInvoker) Invoke() (*model.DownloadErrorlogResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DownloadErrorlogResponse), nil
	}
}

type DownloadSlowlogInvoker struct {
	*invoker.BaseInvoker
}

func (i *DownloadSlowlogInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DownloadSlowlogInvoker) Invoke() (*model.DownloadSlowlogResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DownloadSlowlogResponse), nil
	}
}

type EnableConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *EnableConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *EnableConfigurationInvoker) Invoke() (*model.EnableConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.EnableConfigurationResponse), nil
	}
}

type ExecuteOptimizeTableSpaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ExecuteOptimizeTableSpaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ExecuteOptimizeTableSpaceInvoker) Invoke() (*model.ExecuteOptimizeTableSpaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ExecuteOptimizeTableSpaceResponse), nil
	}
}

type GetInstancesOpsMetricNamesInvoker struct {
	*invoker.BaseInvoker
}

func (i *GetInstancesOpsMetricNamesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *GetInstancesOpsMetricNamesInvoker) Invoke() (*model.GetInstancesOpsMetricNamesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.GetInstancesOpsMetricNamesResponse), nil
	}
}

type ListAuditlogsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAuditlogsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAuditlogsInvoker) Invoke() (*model.ListAuditlogsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAuditlogsResponse), nil
	}
}

type ListAutoScalingHistoryInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAutoScalingHistoryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAutoScalingHistoryInvoker) Invoke() (*model.ListAutoScalingHistoryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAutoScalingHistoryResponse), nil
	}
}

type ListAutoScalingPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAutoScalingPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAutoScalingPolicyInvoker) Invoke() (*model.ListAutoScalingPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAutoScalingPolicyResponse), nil
	}
}

type ListAvailableManagementIpCidrInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAvailableManagementIpCidrInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAvailableManagementIpCidrInvoker) Invoke() (*model.ListAvailableManagementIpCidrResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAvailableManagementIpCidrResponse), nil
	}
}

type ListBackupTransfersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListBackupTransfersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListBackupTransfersInvoker) Invoke() (*model.ListBackupTransfersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListBackupTransfersResponse), nil
	}
}

type ListBackupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListBackupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListBackupsInvoker) Invoke() (*model.ListBackupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListBackupsResponse), nil
	}
}

type ListCollationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListCollationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListCollationsInvoker) Invoke() (*model.ListCollationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListCollationsResponse), nil
	}
}

type ListComputeResourceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListComputeResourceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListComputeResourceInvoker) Invoke() (*model.ListComputeResourceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListComputeResourceResponse), nil
	}
}

type ListConfigurationApplyHistoriesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListConfigurationApplyHistoriesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListConfigurationApplyHistoriesInvoker) Invoke() (*model.ListConfigurationApplyHistoriesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListConfigurationApplyHistoriesResponse), nil
	}
}

type ListConfigurationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListConfigurationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListConfigurationsInvoker) Invoke() (*model.ListConfigurationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListConfigurationsResponse), nil
	}
}

type ListDatastoresInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDatastoresInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDatastoresInvoker) Invoke() (*model.ListDatastoresResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDatastoresResponse), nil
	}
}

type ListDrInfosInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDrInfosInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDrInfosInvoker) Invoke() (*model.ListDrInfosResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDrInfosResponse), nil
	}
}

type ListDrRelationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDrRelationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDrRelationsInvoker) Invoke() (*model.ListDrRelationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDrRelationsResponse), nil
	}
}

type ListEngineFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListEngineFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListEngineFlavorsInvoker) Invoke() (*model.ListEngineFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListEngineFlavorsResponse), nil
	}
}

type ListErrorLogsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListErrorLogsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListErrorLogsInvoker) Invoke() (*model.ListErrorLogsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListErrorLogsResponse), nil
	}
}

type ListErrorLogsNewInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListErrorLogsNewInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListErrorLogsNewInvoker) Invoke() (*model.ListErrorLogsNewResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListErrorLogsNewResponse), nil
	}
}

type ListErrorlogForLtsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListErrorlogForLtsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListErrorlogForLtsInvoker) Invoke() (*model.ListErrorlogForLtsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListErrorlogForLtsResponse), nil
	}
}

type ListFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListFlavorsInvoker) Invoke() (*model.ListFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListFlavorsResponse), nil
	}
}

type ListFlavorsResizeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListFlavorsResizeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListFlavorsResizeInvoker) Invoke() (*model.ListFlavorsResizeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListFlavorsResizeResponse), nil
	}
}

type ListHistoryDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHistoryDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHistoryDatabaseInvoker) Invoke() (*model.ListHistoryDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHistoryDatabaseResponse), nil
	}
}

type ListHistorySessionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHistorySessionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHistorySessionsInvoker) Invoke() (*model.ListHistorySessionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHistorySessionsResponse), nil
	}
}

type ListHistoryTopSqlsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHistoryTopSqlsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHistoryTopSqlsInvoker) Invoke() (*model.ListHistoryTopSqlsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHistoryTopSqlsResponse), nil
	}
}

type ListHistoryWaitEventsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHistoryWaitEventsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHistoryWaitEventsInvoker) Invoke() (*model.ListHistoryWaitEventsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHistoryWaitEventsResponse), nil
	}
}

type ListInspectionHistoriesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInspectionHistoriesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInspectionHistoriesInvoker) Invoke() (*model.ListInspectionHistoriesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInspectionHistoriesResponse), nil
	}
}

type ListInstanceBackupSummaryInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstanceBackupSummaryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstanceBackupSummaryInvoker) Invoke() (*model.ListInstanceBackupSummaryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstanceBackupSummaryResponse), nil
	}
}

type ListInstanceDiagnosisInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstanceDiagnosisInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstanceDiagnosisInvoker) Invoke() (*model.ListInstanceDiagnosisResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstanceDiagnosisResponse), nil
	}
}

type ListInstanceParamHistoriesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstanceParamHistoriesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstanceParamHistoriesInvoker) Invoke() (*model.ListInstanceParamHistoriesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstanceParamHistoriesResponse), nil
	}
}

type ListInstanceTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstanceTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstanceTagsInvoker) Invoke() (*model.ListInstanceTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstanceTagsResponse), nil
	}
}

type ListInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstancesInvoker) Invoke() (*model.ListInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstancesResponse), nil
	}
}

type ListInstancesConfigurationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstancesConfigurationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstancesConfigurationsInvoker) Invoke() (*model.ListInstancesConfigurationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstancesConfigurationsResponse), nil
	}
}

type ListInstancesInfoDiagnosisInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstancesInfoDiagnosisInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstancesInfoDiagnosisInvoker) Invoke() (*model.ListInstancesInfoDiagnosisResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstancesInfoDiagnosisResponse), nil
	}
}

type ListInstancesResourceMetricsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstancesResourceMetricsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstancesResourceMetricsInvoker) Invoke() (*model.ListInstancesResourceMetricsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstancesResourceMetricsResponse), nil
	}
}

type ListInstancesSupportFastRestoreInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstancesSupportFastRestoreInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstancesSupportFastRestoreInvoker) Invoke() (*model.ListInstancesSupportFastRestoreResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstancesSupportFastRestoreResponse), nil
	}
}

type ListJobInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListJobInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListJobInfoInvoker) Invoke() (*model.ListJobInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListJobInfoResponse), nil
	}
}

type ListJobInfoDetailInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListJobInfoDetailInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListJobInfoDetailInvoker) Invoke() (*model.ListJobInfoDetailResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListJobInfoDetailResponse), nil
	}
}

type ListLogLtsConfigsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListLogLtsConfigsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListLogLtsConfigsInvoker) Invoke() (*model.ListLogLtsConfigsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListLogLtsConfigsResponse), nil
	}
}

type ListMajorVersionFeatureInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListMajorVersionFeatureInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListMajorVersionFeatureInvoker) Invoke() (*model.ListMajorVersionFeatureResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListMajorVersionFeatureResponse), nil
	}
}

type ListOffSiteBackupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListOffSiteBackupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListOffSiteBackupsInvoker) Invoke() (*model.ListOffSiteBackupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListOffSiteBackupsResponse), nil
	}
}

type ListOffSiteInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListOffSiteInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListOffSiteInstancesInvoker) Invoke() (*model.ListOffSiteInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListOffSiteInstancesResponse), nil
	}
}

type ListOffSiteRestoreTimesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListOffSiteRestoreTimesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListOffSiteRestoreTimesInvoker) Invoke() (*model.ListOffSiteRestoreTimesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListOffSiteRestoreTimesResponse), nil
	}
}

type ListOperateRecordInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListOperateRecordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListOperateRecordInvoker) Invoke() (*model.ListOperateRecordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListOperateRecordResponse), nil
	}
}

type ListPackLogInfosInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPackLogInfosInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPackLogInfosInvoker) Invoke() (*model.ListPackLogInfosResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPackLogInfosResponse), nil
	}
}

type ListPostgresqlHbaInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlHbaInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlHbaInfoInvoker) Invoke() (*model.ListPostgresqlHbaInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlHbaInfoResponse), nil
	}
}

type ListPostgresqlHbaInfoHistoryInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlHbaInfoHistoryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlHbaInfoHistoryInvoker) Invoke() (*model.ListPostgresqlHbaInfoHistoryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlHbaInfoHistoryResponse), nil
	}
}

type ListPostgresqlListHistoryTablesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlListHistoryTablesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlListHistoryTablesInvoker) Invoke() (*model.ListPostgresqlListHistoryTablesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlListHistoryTablesResponse), nil
	}
}

type ListPredefinedTagInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPredefinedTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPredefinedTagInvoker) Invoke() (*model.ListPredefinedTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPredefinedTagResponse), nil
	}
}

type ListProjectTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListProjectTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListProjectTagsInvoker) Invoke() (*model.ListProjectTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListProjectTagsResponse), nil
	}
}

type ListRdSforMySqlProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRdSforMySqlProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRdSforMySqlProxyInvoker) Invoke() (*model.ListRdSforMySqlProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRdSforMySqlProxyResponse), nil
	}
}

type ListRdSforMysqlProxyFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRdSforMysqlProxyFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRdSforMysqlProxyFlavorsInvoker) Invoke() (*model.ListRdSforMysqlProxyFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRdSforMysqlProxyFlavorsResponse), nil
	}
}

type ListReadOnlyReplayDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListReadOnlyReplayDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListReadOnlyReplayDatabaseInvoker) Invoke() (*model.ListReadOnlyReplayDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListReadOnlyReplayDatabaseResponse), nil
	}
}

type ListRecycleInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRecycleInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRecycleInstancesInvoker) Invoke() (*model.ListRecycleInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRecycleInstancesResponse), nil
	}
}

type ListRestoreTimesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRestoreTimesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRestoreTimesInvoker) Invoke() (*model.ListRestoreTimesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRestoreTimesResponse), nil
	}
}

type ListRetainBackupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRetainBackupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRetainBackupsInvoker) Invoke() (*model.ListRetainBackupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRetainBackupsResponse), nil
	}
}

type ListScheduleEventsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListScheduleEventsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListScheduleEventsInvoker) Invoke() (*model.ListScheduleEventsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListScheduleEventsResponse), nil
	}
}

type ListScheduleTasksInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListScheduleTasksInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListScheduleTasksInvoker) Invoke() (*model.ListScheduleTasksResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListScheduleTasksResponse), nil
	}
}

type ListShareBackupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListShareBackupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListShareBackupsInvoker) Invoke() (*model.ListShareBackupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListShareBackupsResponse), nil
	}
}

type ListSimplifiedInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSimplifiedInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSimplifiedInstancesInvoker) Invoke() (*model.ListSimplifiedInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSimplifiedInstancesResponse), nil
	}
}

type ListSlowLogFileInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowLogFileInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowLogFileInvoker) Invoke() (*model.ListSlowLogFileResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowLogFileResponse), nil
	}
}

type ListSlowLogStatisticsForLtsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowLogStatisticsForLtsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowLogStatisticsForLtsInvoker) Invoke() (*model.ListSlowLogStatisticsForLtsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowLogStatisticsForLtsResponse), nil
	}
}

type ListSlowLogsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowLogsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowLogsInvoker) Invoke() (*model.ListSlowLogsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowLogsResponse), nil
	}
}

type ListSlowLogsNewInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowLogsNewInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowLogsNewInvoker) Invoke() (*model.ListSlowLogsNewResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowLogsNewResponse), nil
	}
}

type ListSlowlogForLtsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowlogForLtsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowlogForLtsInvoker) Invoke() (*model.ListSlowlogForLtsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowlogForLtsResponse), nil
	}
}

type ListSlowlogStatisticsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSlowlogStatisticsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSlowlogStatisticsInvoker) Invoke() (*model.ListSlowlogStatisticsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSlowlogStatisticsResponse), nil
	}
}

type ListSmallVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSmallVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSmallVersionInvoker) Invoke() (*model.ListSmallVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSmallVersionResponse), nil
	}
}

type ListSparseBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSparseBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSparseBackupPolicyInvoker) Invoke() (*model.ListSparseBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSparseBackupPolicyResponse), nil
	}
}

type ListSqlLimitInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSqlLimitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSqlLimitInvoker) Invoke() (*model.ListSqlLimitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSqlLimitResponse), nil
	}
}

type ListSslCertDownloadLinkInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSslCertDownloadLinkInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSslCertDownloadLinkInvoker) Invoke() (*model.ListSslCertDownloadLinkResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSslCertDownloadLinkResponse), nil
	}
}

type ListStorageTypesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListStorageTypesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListStorageTypesInvoker) Invoke() (*model.ListStorageTypesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListStorageTypesResponse), nil
	}
}

type ListTasksInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListTasksInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListTasksInvoker) Invoke() (*model.ListTasksResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListTasksResponse), nil
	}
}

type ListTopSqlsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListTopSqlsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListTopSqlsInvoker) Invoke() (*model.ListTopSqlsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListTopSqlsResponse), nil
	}
}

type ListUpdateBackupEnhancePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListUpdateBackupEnhancePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListUpdateBackupEnhancePolicyInvoker) Invoke() (*model.ListUpdateBackupEnhancePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListUpdateBackupEnhancePolicyResponse), nil
	}
}

type ListUpgradeHistoriesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListUpgradeHistoriesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListUpgradeHistoriesInvoker) Invoke() (*model.ListUpgradeHistoriesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListUpgradeHistoriesResponse), nil
	}
}

type ListVolumeInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListVolumeInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListVolumeInfoInvoker) Invoke() (*model.ListVolumeInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListVolumeInfoResponse), nil
	}
}

type ListXellogFilesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListXellogFilesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListXellogFilesInvoker) Invoke() (*model.ListXellogFilesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListXellogFilesResponse), nil
	}
}

type MigrateFollowerInvoker struct {
	*invoker.BaseInvoker
}

func (i *MigrateFollowerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *MigrateFollowerInvoker) Invoke() (*model.MigrateFollowerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.MigrateFollowerResponse), nil
	}
}

type ModifyNewBackupEncryptInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyNewBackupEncryptInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyNewBackupEncryptInvoker) Invoke() (*model.ModifyNewBackupEncryptResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyNewBackupEncryptResponse), nil
	}
}

type ModifyPostgresqlHbaConfInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyPostgresqlHbaConfInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyPostgresqlHbaConfInvoker) Invoke() (*model.ModifyPostgresqlHbaConfResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyPostgresqlHbaConfResponse), nil
	}
}

type ModifyRdSforMySqlProxyRouteModeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyRdSforMySqlProxyRouteModeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyRdSforMySqlProxyRouteModeInvoker) Invoke() (*model.ModifyRdSforMySqlProxyRouteModeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyRdSforMySqlProxyRouteModeResponse), nil
	}
}

type NotifyReplaceNodeInvoker struct {
	*invoker.BaseInvoker
}

func (i *NotifyReplaceNodeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *NotifyReplaceNodeInvoker) Invoke() (*model.NotifyReplaceNodeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NotifyReplaceNodeResponse), nil
	}
}

type QueryNewBackupEncryptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *QueryNewBackupEncryptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *QueryNewBackupEncryptionInvoker) Invoke() (*model.QueryNewBackupEncryptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.QueryNewBackupEncryptionResponse), nil
	}
}

type ResetConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResetConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResetConfigurationInvoker) Invoke() (*model.ResetConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResetConfigurationResponse), nil
	}
}

type RestoreExistInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestoreExistInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestoreExistInstanceInvoker) Invoke() (*model.RestoreExistInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestoreExistInstanceResponse), nil
	}
}

type RestoreLogReplayDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestoreLogReplayDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestoreLogReplayDatabaseInvoker) Invoke() (*model.RestoreLogReplayDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestoreLogReplayDatabaseResponse), nil
	}
}

type RestoreTablesInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestoreTablesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestoreTablesInvoker) Invoke() (*model.RestoreTablesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestoreTablesResponse), nil
	}
}

type RestoreTablesNewInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestoreTablesNewInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestoreTablesNewInvoker) Invoke() (*model.RestoreTablesNewResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestoreTablesNewResponse), nil
	}
}

type RestoreToExistingInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestoreToExistingInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestoreToExistingInstanceInvoker) Invoke() (*model.RestoreToExistingInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestoreToExistingInstanceResponse), nil
	}
}

type SetAuditlogPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetAuditlogPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetAuditlogPolicyInvoker) Invoke() (*model.SetAuditlogPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetAuditlogPolicyResponse), nil
	}
}

type SetAutoEnlargePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetAutoEnlargePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetAutoEnlargePolicyInvoker) Invoke() (*model.SetAutoEnlargePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetAutoEnlargePolicyResponse), nil
	}
}

type SetAutoScalingPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetAutoScalingPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetAutoScalingPolicyInvoker) Invoke() (*model.SetAutoScalingPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetAutoScalingPolicyResponse), nil
	}
}

type SetAutoUpgradePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetAutoUpgradePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetAutoUpgradePolicyInvoker) Invoke() (*model.SetAutoUpgradePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetAutoUpgradePolicyResponse), nil
	}
}

type SetBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetBackupPolicyInvoker) Invoke() (*model.SetBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetBackupPolicyResponse), nil
	}
}

type SetBackupRetainPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetBackupRetainPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetBackupRetainPolicyInvoker) Invoke() (*model.SetBackupRetainPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetBackupRetainPolicyResponse), nil
	}
}

type SetBinlogClearPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetBinlogClearPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetBinlogClearPolicyInvoker) Invoke() (*model.SetBinlogClearPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetBinlogClearPolicyResponse), nil
	}
}

type SetInstancesProxyRestartInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetInstancesProxyRestartInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetInstancesProxyRestartInvoker) Invoke() (*model.SetInstancesProxyRestartResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetInstancesProxyRestartResponse), nil
	}
}

type SetLogLtsConfigsInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetLogLtsConfigsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetLogLtsConfigsInvoker) Invoke() (*model.SetLogLtsConfigsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetLogLtsConfigsResponse), nil
	}
}

type SetOffSiteBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetOffSiteBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetOffSiteBackupPolicyInvoker) Invoke() (*model.SetOffSiteBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetOffSiteBackupPolicyResponse), nil
	}
}

type SetRdsDBFaultPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetRdsDBFaultPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetRdsDBFaultPolicyInvoker) Invoke() (*model.SetRdsDbFaultPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetRdsDbFaultPolicyResponse), nil
	}
}

type SetSecondLevelMonitorInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetSecondLevelMonitorInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetSecondLevelMonitorInvoker) Invoke() (*model.SetSecondLevelMonitorResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetSecondLevelMonitorResponse), nil
	}
}

type SetSecurityGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetSecurityGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetSecurityGroupInvoker) Invoke() (*model.SetSecurityGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetSecurityGroupResponse), nil
	}
}

type SetSensitiveSlowLogInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetSensitiveSlowLogInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetSensitiveSlowLogInvoker) Invoke() (*model.SetSensitiveSlowLogResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetSensitiveSlowLogResponse), nil
	}
}

type SetTransferPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetTransferPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetTransferPolicyInvoker) Invoke() (*model.SetTransferPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetTransferPolicyResponse), nil
	}
}

type ShowAuditlogDownloadLinkInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAuditlogDownloadLinkInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAuditlogDownloadLinkInvoker) Invoke() (*model.ShowAuditlogDownloadLinkResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAuditlogDownloadLinkResponse), nil
	}
}

type ShowAuditlogPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAuditlogPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAuditlogPolicyInvoker) Invoke() (*model.ShowAuditlogPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAuditlogPolicyResponse), nil
	}
}

type ShowAutoEnlargePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAutoEnlargePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAutoEnlargePolicyInvoker) Invoke() (*model.ShowAutoEnlargePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAutoEnlargePolicyResponse), nil
	}
}

type ShowAutoUpgradePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAutoUpgradePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAutoUpgradePolicyInvoker) Invoke() (*model.ShowAutoUpgradePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAutoUpgradePolicyResponse), nil
	}
}

type ShowAvailableBuildDrInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAvailableBuildDrInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAvailableBuildDrInstanceInvoker) Invoke() (*model.ShowAvailableBuildDrInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAvailableBuildDrInstanceResponse), nil
	}
}

type ShowAvailableCorsVpcsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAvailableCorsVpcsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAvailableCorsVpcsInvoker) Invoke() (*model.ShowAvailableCorsVpcsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAvailableCorsVpcsResponse), nil
	}
}

type ShowAvailableVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAvailableVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAvailableVersionInvoker) Invoke() (*model.ShowAvailableVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAvailableVersionResponse), nil
	}
}

type ShowBackupConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupConfigInvoker) Invoke() (*model.ShowBackupConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupConfigResponse), nil
	}
}

type ShowBackupDownloadLinkInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupDownloadLinkInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupDownloadLinkInvoker) Invoke() (*model.ShowBackupDownloadLinkResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupDownloadLinkResponse), nil
	}
}

type ShowBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupPolicyInvoker) Invoke() (*model.ShowBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupPolicyResponse), nil
	}
}

type ShowBackupRetainPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupRetainPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupRetainPolicyInvoker) Invoke() (*model.ShowBackupRetainPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupRetainPolicyResponse), nil
	}
}

type ShowBackupUsageInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupUsageInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupUsageInvoker) Invoke() (*model.ShowBackupUsageResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupUsageResponse), nil
	}
}

type ShowBackupUsageAlarmConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupUsageAlarmConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupUsageAlarmConfigInvoker) Invoke() (*model.ShowBackupUsageAlarmConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupUsageAlarmConfigResponse), nil
	}
}

type ShowBackupUsageExceededInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBackupUsageExceededInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBackupUsageExceededInstancesInvoker) Invoke() (*model.ShowBackupUsageExceededInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBackupUsageExceededInstancesResponse), nil
	}
}

type ShowBinlogClearPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowBinlogClearPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowBinlogClearPolicyInvoker) Invoke() (*model.ShowBinlogClearPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowBinlogClearPolicyResponse), nil
	}
}

type ShowConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowConfigurationInvoker) Invoke() (*model.ShowConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowConfigurationResponse), nil
	}
}

type ShowDatabaseLevelDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDatabaseLevelDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDatabaseLevelDatabaseInvoker) Invoke() (*model.ShowDatabaseLevelDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDatabaseLevelDatabaseResponse), nil
	}
}

type ShowDnsNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDnsNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDnsNameInvoker) Invoke() (*model.ShowDnsNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDnsNameResponse), nil
	}
}

type ShowDomainNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDomainNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDomainNameInvoker) Invoke() (*model.ShowDomainNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDomainNameResponse), nil
	}
}

type ShowDrReplicaStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDrReplicaStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDrReplicaStatusInvoker) Invoke() (*model.ShowDrReplicaStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDrReplicaStatusResponse), nil
	}
}

type ShowDrsJobNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDrsJobNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDrsJobNameInvoker) Invoke() (*model.ShowDrsJobNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDrsJobNameResponse), nil
	}
}

type ShowHistorySessionAnalyseDownloadInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowHistorySessionAnalyseDownloadInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowHistorySessionAnalyseDownloadInfoInvoker) Invoke() (*model.ShowHistorySessionAnalyseDownloadInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowHistorySessionAnalyseDownloadInfoResponse), nil
	}
}

type ShowHotClodSeparationStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowHotClodSeparationStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowHotClodSeparationStatusInvoker) Invoke() (*model.ShowHotClodSeparationStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowHotClodSeparationStatusResponse), nil
	}
}

type ShowIncreBackupPolicy1Invoker struct {
	*invoker.BaseInvoker
}

func (i *ShowIncreBackupPolicy1Invoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowIncreBackupPolicy1Invoker) Invoke() (*model.ShowIncreBackupPolicy1Response, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowIncreBackupPolicy1Response), nil
	}
}

type ShowInstanceConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowInstanceConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowInstanceConfigurationInvoker) Invoke() (*model.ShowInstanceConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowInstanceConfigurationResponse), nil
	}
}

type ShowOffSiteBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowOffSiteBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowOffSiteBackupPolicyInvoker) Invoke() (*model.ShowOffSiteBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowOffSiteBackupPolicyResponse), nil
	}
}

type ShowPrecheckResultInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowPrecheckResultInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowPrecheckResultInvoker) Invoke() (*model.ShowPrecheckResultResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowPrecheckResultResponse), nil
	}
}

type ShowQuotasInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowQuotasInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowQuotasInvoker) Invoke() (*model.ShowQuotasResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowQuotasResponse), nil
	}
}

type ShowRebuildSlaveStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRebuildSlaveStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRebuildSlaveStatusInvoker) Invoke() (*model.ShowRebuildSlaveStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRebuildSlaveStatusResponse), nil
	}
}

type ShowRecyclePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRecyclePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRecyclePolicyInvoker) Invoke() (*model.ShowRecyclePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRecyclePolicyResponse), nil
	}
}

type ShowReplicationStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowReplicationStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowReplicationStatusInvoker) Invoke() (*model.ShowReplicationStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowReplicationStatusResponse), nil
	}
}

type ShowRestartPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRestartPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRestartPolicyInvoker) Invoke() (*model.ShowRestartPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRestartPolicyResponse), nil
	}
}

type ShowRestoreTablesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRestoreTablesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRestoreTablesInvoker) Invoke() (*model.ShowRestoreTablesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRestoreTablesResponse), nil
	}
}

type ShowRiskInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRiskInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRiskInfoInvoker) Invoke() (*model.ShowRiskInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRiskInfoResponse), nil
	}
}

type ShowSecondLevelMonitoringInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSecondLevelMonitoringInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSecondLevelMonitoringInvoker) Invoke() (*model.ShowSecondLevelMonitoringResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSecondLevelMonitoringResponse), nil
	}
}

type ShowStorageUsedSpaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowStorageUsedSpaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowStorageUsedSpaceInvoker) Invoke() (*model.ShowStorageUsedSpaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowStorageUsedSpaceResponse), nil
	}
}

type ShowTaskDetailInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowTaskDetailInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowTaskDetailInvoker) Invoke() (*model.ShowTaskDetailResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowTaskDetailResponse), nil
	}
}

type ShowTdeStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowTdeStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowTdeStatusInvoker) Invoke() (*model.ShowTdeStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowTdeStatusResponse), nil
	}
}

type ShowTopObjectsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowTopObjectsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowTopObjectsInvoker) Invoke() (*model.ShowTopObjectsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowTopObjectsResponse), nil
	}
}

type ShowTransferPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowTransferPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowTransferPolicyInvoker) Invoke() (*model.ShowTransferPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowTransferPolicyResponse), nil
	}
}

type ShowUpgradeDbMajorVersionStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowUpgradeDbMajorVersionStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowUpgradeDbMajorVersionStatusInvoker) Invoke() (*model.ShowUpgradeDbMajorVersionStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowUpgradeDbMajorVersionStatusResponse), nil
	}
}

type ShowVectorStorageConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowVectorStorageConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowVectorStorageConfigInvoker) Invoke() (*model.ShowVectorStorageConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowVectorStorageConfigResponse), nil
	}
}

type StartFailoverInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartFailoverInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartFailoverInvoker) Invoke() (*model.StartFailoverResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartFailoverResponse), nil
	}
}

type StartInstanceEnlargeVolumeActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartInstanceEnlargeVolumeActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartInstanceEnlargeVolumeActionInvoker) Invoke() (*model.StartInstanceEnlargeVolumeActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartInstanceEnlargeVolumeActionResponse), nil
	}
}

type StartInstanceReduceVolumeActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartInstanceReduceVolumeActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartInstanceReduceVolumeActionInvoker) Invoke() (*model.StartInstanceReduceVolumeActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartInstanceReduceVolumeActionResponse), nil
	}
}

type StartInstanceRestartActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartInstanceRestartActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartInstanceRestartActionInvoker) Invoke() (*model.StartInstanceRestartActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartInstanceRestartActionResponse), nil
	}
}

type StartInstanceSingleToHaActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartInstanceSingleToHaActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartInstanceSingleToHaActionInvoker) Invoke() (*model.StartInstanceSingleToHaActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartInstanceSingleToHaActionResponse), nil
	}
}

type StartRecyclePolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartRecyclePolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartRecyclePolicyInvoker) Invoke() (*model.StartRecyclePolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartRecyclePolicyResponse), nil
	}
}

type StartResizeFlavorActionInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartResizeFlavorActionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartResizeFlavorActionInvoker) Invoke() (*model.StartResizeFlavorActionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartResizeFlavorActionResponse), nil
	}
}

type StartupInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartupInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartupInstanceInvoker) Invoke() (*model.StartupInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartupInstanceResponse), nil
	}
}

type StopBackupInvoker struct {
	*invoker.BaseInvoker
}

func (i *StopBackupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StopBackupInvoker) Invoke() (*model.StopBackupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StopBackupResponse), nil
	}
}

type StopInstanceInvoker struct {
	*invoker.BaseInvoker
}

func (i *StopInstanceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StopInstanceInvoker) Invoke() (*model.StopInstanceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StopInstanceResponse), nil
	}
}

type SwitchSqlLimitInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchSqlLimitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchSqlLimitInvoker) Invoke() (*model.SwitchSqlLimitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchSqlLimitResponse), nil
	}
}

type SwitchSslInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchSslInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchSslInvoker) Invoke() (*model.SwitchSslResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchSslResponse), nil
	}
}

type TransferBackupInvoker struct {
	*invoker.BaseInvoker
}

func (i *TransferBackupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *TransferBackupInvoker) Invoke() (*model.TransferBackupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.TransferBackupResponse), nil
	}
}

type UnlockNodeReadonlyStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *UnlockNodeReadonlyStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UnlockNodeReadonlyStatusInvoker) Invoke() (*model.UnlockNodeReadonlyStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UnlockNodeReadonlyStatusResponse), nil
	}
}

type UpdateBackupUsageAlarmConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateBackupUsageAlarmConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateBackupUsageAlarmConfigInvoker) Invoke() (*model.UpdateBackupUsageAlarmConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateBackupUsageAlarmConfigResponse), nil
	}
}

type UpdateConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateConfigurationInvoker) Invoke() (*model.UpdateConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateConfigurationResponse), nil
	}
}

type UpdateDataIpInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDataIpInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDataIpInvoker) Invoke() (*model.UpdateDataIpResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDataIpResponse), nil
	}
}

type UpdateDnsNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDnsNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDnsNameInvoker) Invoke() (*model.UpdateDnsNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDnsNameResponse), nil
	}
}

type UpdateIncreBackupPolicy1Invoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateIncreBackupPolicy1Invoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateIncreBackupPolicy1Invoker) Invoke() (*model.UpdateIncreBackupPolicy1Response, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateIncreBackupPolicy1Response), nil
	}
}

type UpdateInstanceAliasInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstanceAliasInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstanceAliasInvoker) Invoke() (*model.UpdateInstanceAliasResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstanceAliasResponse), nil
	}
}

type UpdateInstanceBackupMethodInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstanceBackupMethodInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstanceBackupMethodInvoker) Invoke() (*model.UpdateInstanceBackupMethodResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstanceBackupMethodResponse), nil
	}
}

type UpdateInstanceConfigurationInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstanceConfigurationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstanceConfigurationInvoker) Invoke() (*model.UpdateInstanceConfigurationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstanceConfigurationResponse), nil
	}
}

type UpdateInstanceConfigurationAsyncInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstanceConfigurationAsyncInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstanceConfigurationAsyncInvoker) Invoke() (*model.UpdateInstanceConfigurationAsyncResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstanceConfigurationAsyncResponse), nil
	}
}

type UpdateInstanceNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstanceNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstanceNameInvoker) Invoke() (*model.UpdateInstanceNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstanceNameResponse), nil
	}
}

type UpdatePortInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdatePortInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdatePortInvoker) Invoke() (*model.UpdatePortResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdatePortResponse), nil
	}
}

type UpdateSparseBackupPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateSparseBackupPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateSparseBackupPolicyInvoker) Invoke() (*model.UpdateSparseBackupPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateSparseBackupPolicyResponse), nil
	}
}

type UpdateSqlLimitInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateSqlLimitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateSqlLimitInvoker) Invoke() (*model.UpdateSqlLimitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateSqlLimitResponse), nil
	}
}

type UpdateTdeStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateTdeStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateTdeStatusInvoker) Invoke() (*model.UpdateTdeStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateTdeStatusResponse), nil
	}
}

type UpdateTimeZoneInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateTimeZoneInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateTimeZoneInvoker) Invoke() (*model.UpdateTimeZoneResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateTimeZoneResponse), nil
	}
}

type UpdateToPeriodInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateToPeriodInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateToPeriodInvoker) Invoke() (*model.UpdateToPeriodResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateToPeriodResponse), nil
	}
}

type UpdateVectorStorageConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateVectorStorageConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateVectorStorageConfigInvoker) Invoke() (*model.UpdateVectorStorageConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateVectorStorageConfigResponse), nil
	}
}

type UpgradeDbMajorVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeDbMajorVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeDbMajorVersionInvoker) Invoke() (*model.UpgradeDbMajorVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeDbMajorVersionResponse), nil
	}
}

type UpgradeDbMajorVersionPreCheckInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeDbMajorVersionPreCheckInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeDbMajorVersionPreCheckInvoker) Invoke() (*model.UpgradeDbMajorVersionPreCheckResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeDbMajorVersionPreCheckResponse), nil
	}
}

type UpgradeDbVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeDbVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeDbVersionInvoker) Invoke() (*model.UpgradeDbVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeDbVersionResponse), nil
	}
}

type UpgradeDbVersionFinalConfirmInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeDbVersionFinalConfirmInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeDbVersionFinalConfirmInvoker) Invoke() (*model.UpgradeDbVersionFinalConfirmResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeDbVersionFinalConfirmResponse), nil
	}
}

type UpgradeDbVersionNewInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeDbVersionNewInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeDbVersionNewInvoker) Invoke() (*model.UpgradeDbVersionNewResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeDbVersionNewResponse), nil
	}
}

type UpgradeLargeVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpgradeLargeVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpgradeLargeVersionInvoker) Invoke() (*model.UpgradeLargeVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpgradeLargeVersionResponse), nil
	}
}

type UploadHistorySessionAnalyaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *UploadHistorySessionAnalyaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UploadHistorySessionAnalyaseInvoker) Invoke() (*model.UploadHistorySessionAnalyaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UploadHistorySessionAnalyaseResponse), nil
	}
}

type ListApiVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListApiVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListApiVersionInvoker) Invoke() (*model.ListApiVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListApiVersionResponse), nil
	}
}

type ListApiVersionNewInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListApiVersionNewInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListApiVersionNewInvoker) Invoke() (*model.ListApiVersionNewResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListApiVersionNewResponse), nil
	}
}

type ShowApiVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowApiVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowApiVersionInvoker) Invoke() (*model.ShowApiVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowApiVersionResponse), nil
	}
}

type ShowMsdtcLocalHostInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowMsdtcLocalHostInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowMsdtcLocalHostInvoker) Invoke() (*model.ShowMsdtcLocalHostResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowMsdtcLocalHostResponse), nil
	}
}

type AllowDbUserPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *AllowDbUserPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AllowDbUserPrivilegeInvoker) Invoke() (*model.AllowDbUserPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AllowDbUserPrivilegeResponse), nil
	}
}

type CreateDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDatabaseInvoker) Invoke() (*model.CreateDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDatabaseResponse), nil
	}
}

type CreateDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDbUserInvoker) Invoke() (*model.CreateDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDbUserResponse), nil
	}
}

type DeleteDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteDatabaseInvoker) Invoke() (*model.DeleteDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteDatabaseResponse), nil
	}
}

type DeleteDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteDbUserInvoker) Invoke() (*model.DeleteDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteDbUserResponse), nil
	}
}

type ListAuthorizedDatabasesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAuthorizedDatabasesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAuthorizedDatabasesInvoker) Invoke() (*model.ListAuthorizedDatabasesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAuthorizedDatabasesResponse), nil
	}
}

type ListAuthorizedDbUsersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAuthorizedDbUsersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAuthorizedDbUsersInvoker) Invoke() (*model.ListAuthorizedDbUsersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAuthorizedDbUsersResponse), nil
	}
}

type ListDatabasesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDatabasesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDatabasesInvoker) Invoke() (*model.ListDatabasesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDatabasesResponse), nil
	}
}

type ListDbUsersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDbUsersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDbUsersInvoker) Invoke() (*model.ListDbUsersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDbUsersResponse), nil
	}
}

type ListInstanceAllProxyVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListInstanceAllProxyVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListInstanceAllProxyVersionInvoker) Invoke() (*model.ListInstanceAllProxyVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListInstanceAllProxyVersionResponse), nil
	}
}

type ResetPwdInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResetPwdInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResetPwdInvoker) Invoke() (*model.ResetPwdResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResetPwdResponse), nil
	}
}

type RevokeInvoker struct {
	*invoker.BaseInvoker
}

func (i *RevokeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RevokeInvoker) Invoke() (*model.RevokeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RevokeResponse), nil
	}
}

type SetDbUserPwdInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetDbUserPwdInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetDbUserPwdInvoker) Invoke() (*model.SetDbUserPwdResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetDbUserPwdResponse), nil
	}
}

type SetReadOnlySwitchInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetReadOnlySwitchInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetReadOnlySwitchInvoker) Invoke() (*model.SetReadOnlySwitchResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetReadOnlySwitchResponse), nil
	}
}

type ShowMySqlProxySlowLogListInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowMySqlProxySlowLogListInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowMySqlProxySlowLogListInvoker) Invoke() (*model.ShowMySqlProxySlowLogListResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowMySqlProxySlowLogListResponse), nil
	}
}

type SwitchMySqlProxyEipInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchMySqlProxyEipInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchMySqlProxyEipInvoker) Invoke() (*model.SwitchMySqlProxyEipResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchMySqlProxyEipResponse), nil
	}
}

type SwitchMySqlProxySlowLogInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchMySqlProxySlowLogInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchMySqlProxySlowLogInvoker) Invoke() (*model.SwitchMySqlProxySlowLogResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchMySqlProxySlowLogResponse), nil
	}
}

type UpdateDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDatabaseInvoker) Invoke() (*model.UpdateDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDatabaseResponse), nil
	}
}

type UpdateDbUserCommentInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDbUserCommentInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDbUserCommentInvoker) Invoke() (*model.UpdateDbUserCommentResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDbUserCommentResponse), nil
	}
}

type UpdateHostPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateHostPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateHostPrivilegeInvoker) Invoke() (*model.UpdateHostPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateHostPrivilegeResponse), nil
	}
}

type UpdateInstancesProxyPortInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateInstancesProxyPortInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateInstancesProxyPortInvoker) Invoke() (*model.UpdateInstancesProxyPortResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateInstancesProxyPortResponse), nil
	}
}

type AllowDbPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *AllowDbPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AllowDbPrivilegeInvoker) Invoke() (*model.AllowDbPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AllowDbPrivilegeResponse), nil
	}
}

type ChangeProxyScaleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeProxyScaleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeProxyScaleInvoker) Invoke() (*model.ChangeProxyScaleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeProxyScaleResponse), nil
	}
}

type ChangeTheDelayThresholdInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeTheDelayThresholdInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeTheDelayThresholdInvoker) Invoke() (*model.ChangeTheDelayThresholdResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeTheDelayThresholdResponse), nil
	}
}

type CreatePostgresqlDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePostgresqlDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePostgresqlDatabaseInvoker) Invoke() (*model.CreatePostgresqlDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePostgresqlDatabaseResponse), nil
	}
}

type CreatePostgresqlDatabaseSchemaInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePostgresqlDatabaseSchemaInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePostgresqlDatabaseSchemaInvoker) Invoke() (*model.CreatePostgresqlDatabaseSchemaResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePostgresqlDatabaseSchemaResponse), nil
	}
}

type CreatePostgresqlDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePostgresqlDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePostgresqlDbUserInvoker) Invoke() (*model.CreatePostgresqlDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePostgresqlDbUserResponse), nil
	}
}

type CreatePostgresqlExtensionInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePostgresqlExtensionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePostgresqlExtensionInvoker) Invoke() (*model.CreatePostgresqlExtensionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePostgresqlExtensionResponse), nil
	}
}

type DeletePostgresqlDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeletePostgresqlDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeletePostgresqlDatabaseInvoker) Invoke() (*model.DeletePostgresqlDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeletePostgresqlDatabaseResponse), nil
	}
}

type DeletePostgresqlDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeletePostgresqlDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeletePostgresqlDbUserInvoker) Invoke() (*model.DeletePostgresqlDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeletePostgresqlDbUserResponse), nil
	}
}

type DeletePostgresqlExtensionInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeletePostgresqlExtensionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeletePostgresqlExtensionInvoker) Invoke() (*model.DeletePostgresqlExtensionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeletePostgresqlExtensionResponse), nil
	}
}

type ExecutePrivilegeDatabaseUserRoleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ExecutePrivilegeDatabaseUserRoleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ExecutePrivilegeDatabaseUserRoleInvoker) Invoke() (*model.ExecutePrivilegeDatabaseUserRoleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ExecutePrivilegeDatabaseUserRoleResponse), nil
	}
}

type ExecuteRevokeDatabaseUserRoleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ExecuteRevokeDatabaseUserRoleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ExecuteRevokeDatabaseUserRoleInvoker) Invoke() (*model.ExecuteRevokeDatabaseUserRoleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ExecuteRevokeDatabaseUserRoleResponse), nil
	}
}

type ListDatabaseUserRoleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDatabaseUserRoleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDatabaseUserRoleInvoker) Invoke() (*model.ListDatabaseUserRoleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDatabaseUserRoleResponse), nil
	}
}

type ListPostgresqlDatabaseSchemasInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlDatabaseSchemasInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlDatabaseSchemasInvoker) Invoke() (*model.ListPostgresqlDatabaseSchemasResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlDatabaseSchemasResponse), nil
	}
}

type ListPostgresqlDatabasesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlDatabasesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlDatabasesInvoker) Invoke() (*model.ListPostgresqlDatabasesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlDatabasesResponse), nil
	}
}

type ListPostgresqlDbUserPaginatedInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlDbUserPaginatedInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlDbUserPaginatedInvoker) Invoke() (*model.ListPostgresqlDbUserPaginatedResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlDbUserPaginatedResponse), nil
	}
}

type ListPostgresqlExtensionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPostgresqlExtensionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPostgresqlExtensionInvoker) Invoke() (*model.ListPostgresqlExtensionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPostgresqlExtensionResponse), nil
	}
}

type RevokePostgresqlDbPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *RevokePostgresqlDbPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RevokePostgresqlDbPrivilegeInvoker) Invoke() (*model.RevokePostgresqlDbPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RevokePostgresqlDbPrivilegeResponse), nil
	}
}

type SearchQueryScaleComputeFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *SearchQueryScaleComputeFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SearchQueryScaleComputeFlavorsInvoker) Invoke() (*model.SearchQueryScaleComputeFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SearchQueryScaleComputeFlavorsResponse), nil
	}
}

type SearchQueryScaleFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *SearchQueryScaleFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SearchQueryScaleFlavorsInvoker) Invoke() (*model.SearchQueryScaleFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SearchQueryScaleFlavorsResponse), nil
	}
}

type SetDatabaseUserPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetDatabaseUserPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetDatabaseUserPrivilegeInvoker) Invoke() (*model.SetDatabaseUserPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetDatabaseUserPrivilegeResponse), nil
	}
}

type SetPostgresqlDbUserPwdInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetPostgresqlDbUserPwdInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetPostgresqlDbUserPwdInvoker) Invoke() (*model.SetPostgresqlDbUserPwdResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetPostgresqlDbUserPwdResponse), nil
	}
}

type ShowInformationAboutDatabaseProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowInformationAboutDatabaseProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowInformationAboutDatabaseProxyInvoker) Invoke() (*model.ShowInformationAboutDatabaseProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowInformationAboutDatabaseProxyResponse), nil
	}
}

type ShowPostgresqlParamValueInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowPostgresqlParamValueInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowPostgresqlParamValueInvoker) Invoke() (*model.ShowPostgresqlParamValueResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowPostgresqlParamValueResponse), nil
	}
}

type ShowRecoveryTimeWindowInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRecoveryTimeWindowInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRecoveryTimeWindowInvoker) Invoke() (*model.ShowRecoveryTimeWindowResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRecoveryTimeWindowResponse), nil
	}
}

type ShowReplayDelayStatusInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowReplayDelayStatusInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowReplayDelayStatusInvoker) Invoke() (*model.ShowReplayDelayStatusResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowReplayDelayStatusResponse), nil
	}
}

type StartDatabaseProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartDatabaseProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartDatabaseProxyInvoker) Invoke() (*model.StartDatabaseProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartDatabaseProxyResponse), nil
	}
}

type StopDatabaseProxyInvoker struct {
	*invoker.BaseInvoker
}

func (i *StopDatabaseProxyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StopDatabaseProxyInvoker) Invoke() (*model.StopDatabaseProxyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StopDatabaseProxyResponse), nil
	}
}

type SwitchLogReplayInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchLogReplayInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchLogReplayInvoker) Invoke() (*model.SwitchLogReplayResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchLogReplayResponse), nil
	}
}

type UpdateDatabaseOwnerInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDatabaseOwnerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDatabaseOwnerInvoker) Invoke() (*model.UpdateDatabaseOwnerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDatabaseOwnerResponse), nil
	}
}

type UpdateDbUserPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateDbUserPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateDbUserPrivilegeInvoker) Invoke() (*model.UpdateDbUserPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateDbUserPrivilegeResponse), nil
	}
}

type UpdatePostgresqlDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdatePostgresqlDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdatePostgresqlDatabaseInvoker) Invoke() (*model.UpdatePostgresqlDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdatePostgresqlDatabaseResponse), nil
	}
}

type UpdatePostgresqlDbUserCommentInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdatePostgresqlDbUserCommentInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdatePostgresqlDbUserCommentInvoker) Invoke() (*model.UpdatePostgresqlDbUserCommentResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdatePostgresqlDbUserCommentResponse), nil
	}
}

type UpdatePostgresqlExtensionInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdatePostgresqlExtensionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdatePostgresqlExtensionInvoker) Invoke() (*model.UpdatePostgresqlExtensionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdatePostgresqlExtensionResponse), nil
	}
}

type UpdatePostgresqlParameterValueInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdatePostgresqlParameterValueInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdatePostgresqlParameterValueInvoker) Invoke() (*model.UpdatePostgresqlParameterValueResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdatePostgresqlParameterValueResponse), nil
	}
}

type UpdateReadWeightInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateReadWeightInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateReadWeightInvoker) Invoke() (*model.UpdateReadWeightResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateReadWeightResponse), nil
	}
}

type CreateIntelligentKillSessionInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateIntelligentKillSessionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateIntelligentKillSessionInvoker) Invoke() (*model.CreateIntelligentKillSessionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateIntelligentKillSessionResponse), nil
	}
}

type GetInstancesNoIndexTablesInvoker struct {
	*invoker.BaseInvoker
}

func (i *GetInstancesNoIndexTablesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *GetInstancesNoIndexTablesInvoker) Invoke() (*model.GetInstancesNoIndexTablesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.GetInstancesNoIndexTablesResponse), nil
	}
}

type GetInstancesOpsResourceUsageInvoker struct {
	*invoker.BaseInvoker
}

func (i *GetInstancesOpsResourceUsageInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *GetInstancesOpsResourceUsageInvoker) Invoke() (*model.GetInstancesOpsResourceUsageResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.GetInstancesOpsResourceUsageResponse), nil
	}
}

type QueryAutoSqlLimitingInvoker struct {
	*invoker.BaseInvoker
}

func (i *QueryAutoSqlLimitingInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *QueryAutoSqlLimitingInvoker) Invoke() (*model.QueryAutoSqlLimitingResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.QueryAutoSqlLimitingResponse), nil
	}
}

type RotateAuditLogInvoker struct {
	*invoker.BaseInvoker
}

func (i *RotateAuditLogInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RotateAuditLogInvoker) Invoke() (*model.RotateAuditLogResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RotateAuditLogResponse), nil
	}
}

type ShowAgencyPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAgencyPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAgencyPolicyInvoker) Invoke() (*model.ShowAgencyPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAgencyPolicyResponse), nil
	}
}

type ShowAutoCesAlarmInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAutoCesAlarmInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAutoCesAlarmInvoker) Invoke() (*model.ShowAutoCesAlarmResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAutoCesAlarmResponse), nil
	}
}

type ShowDiskSpaceDiagnosisInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowDiskSpaceDiagnosisInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowDiskSpaceDiagnosisInvoker) Invoke() (*model.ShowDiskSpaceDiagnosisResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowDiskSpaceDiagnosisResponse), nil
	}
}

type ShowIntelligentKillSessionHistoryInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowIntelligentKillSessionHistoryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowIntelligentKillSessionHistoryInvoker) Invoke() (*model.ShowIntelligentKillSessionHistoryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowIntelligentKillSessionHistoryResponse), nil
	}
}

type ShowIntelligentKillSessionStatisticInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowIntelligentKillSessionStatisticInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowIntelligentKillSessionStatisticInvoker) Invoke() (*model.ShowIntelligentKillSessionStatisticResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowIntelligentKillSessionStatisticResponse), nil
	}
}

type ShowSqlDiagnosisInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSqlDiagnosisInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSqlDiagnosisInvoker) Invoke() (*model.ShowSqlDiagnosisResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSqlDiagnosisResponse), nil
	}
}

type AllowSqlserverDbUserPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *AllowSqlserverDbUserPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AllowSqlserverDbUserPrivilegeInvoker) Invoke() (*model.AllowSqlserverDbUserPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AllowSqlserverDbUserPrivilegeResponse), nil
	}
}

type BatchAddMsdtcsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchAddMsdtcsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchAddMsdtcsInvoker) Invoke() (*model.BatchAddMsdtcsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchAddMsdtcsResponse), nil
	}
}

type BatchModifyPublicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchModifyPublicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchModifyPublicationInvoker) Invoke() (*model.BatchModifyPublicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchModifyPublicationResponse), nil
	}
}

type BatchModifySubscriptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchModifySubscriptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchModifySubscriptionInvoker) Invoke() (*model.BatchModifySubscriptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchModifySubscriptionResponse), nil
	}
}

type CollectPublicationMonitorInvoker struct {
	*invoker.BaseInvoker
}

func (i *CollectPublicationMonitorInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CollectPublicationMonitorInvoker) Invoke() (*model.CollectPublicationMonitorResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CollectPublicationMonitorResponse), nil
	}
}

type CollectSubscriptionMonitorInvoker struct {
	*invoker.BaseInvoker
}

func (i *CollectSubscriptionMonitorInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CollectSubscriptionMonitorInvoker) Invoke() (*model.CollectSubscriptionMonitorResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CollectSubscriptionMonitorResponse), nil
	}
}

type CopyDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *CopyDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CopyDatabaseInvoker) Invoke() (*model.CopyDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CopyDatabaseResponse), nil
	}
}

type CreateDistributionInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateDistributionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateDistributionInvoker) Invoke() (*model.CreateDistributionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateDistributionResponse), nil
	}
}

type CreateJobScheduleInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateJobScheduleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateJobScheduleInvoker) Invoke() (*model.CreateJobScheduleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateJobScheduleResponse), nil
	}
}

type CreatePublicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePublicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePublicationInvoker) Invoke() (*model.CreatePublicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePublicationResponse), nil
	}
}

type CreateSqlserverDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateSqlserverDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateSqlserverDatabaseInvoker) Invoke() (*model.CreateSqlserverDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateSqlserverDatabaseResponse), nil
	}
}

type CreateSqlserverDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateSqlserverDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateSqlserverDbUserInvoker) Invoke() (*model.CreateSqlserverDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateSqlserverDbUserResponse), nil
	}
}

type CreateSubscriptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateSubscriptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateSubscriptionInvoker) Invoke() (*model.CreateSubscriptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateSubscriptionResponse), nil
	}
}

type DeleteDistributionInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteDistributionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteDistributionInvoker) Invoke() (*model.DeleteDistributionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteDistributionResponse), nil
	}
}

type DeleteJobScheduleInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteJobScheduleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteJobScheduleInvoker) Invoke() (*model.DeleteJobScheduleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteJobScheduleResponse), nil
	}
}

type DeleteMsdtcLocalHostInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteMsdtcLocalHostInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteMsdtcLocalHostInvoker) Invoke() (*model.DeleteMsdtcLocalHostResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteMsdtcLocalHostResponse), nil
	}
}

type DeletePublicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeletePublicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeletePublicationInvoker) Invoke() (*model.DeletePublicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeletePublicationResponse), nil
	}
}

type DeleteSqlserverDatabaseInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSqlserverDatabaseInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSqlserverDatabaseInvoker) Invoke() (*model.DeleteSqlserverDatabaseResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSqlserverDatabaseResponse), nil
	}
}

type DeleteSqlserverDatabaseExInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSqlserverDatabaseExInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSqlserverDatabaseExInvoker) Invoke() (*model.DeleteSqlserverDatabaseExResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSqlserverDatabaseExResponse), nil
	}
}

type DeleteSqlserverDbUserInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSqlserverDbUserInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSqlserverDbUserInvoker) Invoke() (*model.DeleteSqlserverDbUserResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSqlserverDbUserResponse), nil
	}
}

type DeleteSubscriptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSubscriptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSubscriptionInvoker) Invoke() (*model.DeleteSubscriptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSubscriptionResponse), nil
	}
}

type ListAuthorizedSqlserverDbUsersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAuthorizedSqlserverDbUsersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAuthorizedSqlserverDbUsersInvoker) Invoke() (*model.ListAuthorizedSqlserverDbUsersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAuthorizedSqlserverDbUsersResponse), nil
	}
}

type ListBusinessPartnersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListBusinessPartnersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListBusinessPartnersInvoker) Invoke() (*model.ListBusinessPartnersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListBusinessPartnersResponse), nil
	}
}

type ListDbAgentJobHistoryStepsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDbAgentJobHistoryStepsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDbAgentJobHistoryStepsInvoker) Invoke() (*model.ListDbAgentJobHistoryStepsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDbAgentJobHistoryStepsResponse), nil
	}
}

type ListDbAgentJobHistorysInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDbAgentJobHistorysInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDbAgentJobHistorysInvoker) Invoke() (*model.ListDbAgentJobHistorysResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDbAgentJobHistorysResponse), nil
	}
}

type ListDbAgentJobsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDbAgentJobsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDbAgentJobsInvoker) Invoke() (*model.ListDbAgentJobsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDbAgentJobsResponse), nil
	}
}

type ListDistributionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDistributionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDistributionInvoker) Invoke() (*model.ListDistributionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDistributionResponse), nil
	}
}

type ListDistributorInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListDistributorInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListDistributorInstancesInvoker) Invoke() (*model.ListDistributorInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListDistributorInstancesResponse), nil
	}
}

type ListJobSchedulesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListJobSchedulesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListJobSchedulesInvoker) Invoke() (*model.ListJobSchedulesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListJobSchedulesResponse), nil
	}
}

type ListMarketplaceEngineProductsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListMarketplaceEngineProductsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListMarketplaceEngineProductsInvoker) Invoke() (*model.ListMarketplaceEngineProductsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListMarketplaceEngineProductsResponse), nil
	}
}

type ListMsdtcHostsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListMsdtcHostsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListMsdtcHostsInvoker) Invoke() (*model.ListMsdtcHostsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListMsdtcHostsResponse), nil
	}
}

type ListPublicationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPublicationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPublicationsInvoker) Invoke() (*model.ListPublicationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPublicationsResponse), nil
	}
}

type ListPublications4SubscriptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListPublications4SubscriptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListPublications4SubscriptionInvoker) Invoke() (*model.ListPublications4SubscriptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListPublications4SubscriptionResponse), nil
	}
}

type ListRemoteDbInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRemoteDbInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRemoteDbInvoker) Invoke() (*model.ListRemoteDbResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRemoteDbResponse), nil
	}
}

type ListReplicationErrorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListReplicationErrorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListReplicationErrorsInvoker) Invoke() (*model.ListReplicationErrorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListReplicationErrorsResponse), nil
	}
}

type ListReplicationProfilesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListReplicationProfilesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListReplicationProfilesInvoker) Invoke() (*model.ListReplicationProfilesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListReplicationProfilesResponse), nil
	}
}

type ListSqlserverDatabasesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSqlserverDatabasesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSqlserverDatabasesInvoker) Invoke() (*model.ListSqlserverDatabasesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSqlserverDatabasesResponse), nil
	}
}

type ListSqlserverDbUsersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSqlserverDbUsersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSqlserverDbUsersInvoker) Invoke() (*model.ListSqlserverDbUsersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSqlserverDbUsersResponse), nil
	}
}

type ListSubscriberInstancesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSubscriberInstancesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSubscriberInstancesInvoker) Invoke() (*model.ListSubscriberInstancesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSubscriberInstancesResponse), nil
	}
}

type ListSubscriptionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSubscriptionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSubscriptionsInvoker) Invoke() (*model.ListSubscriptionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSubscriptionsResponse), nil
	}
}

type ModifyCollationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyCollationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyCollationInvoker) Invoke() (*model.ModifyCollationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyCollationResponse), nil
	}
}

type ModifyDbAgentJobInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyDbAgentJobInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyDbAgentJobInvoker) Invoke() (*model.ModifyDbAgentJobResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyDbAgentJobResponse), nil
	}
}

type ModifyJobScheduleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyJobScheduleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyJobScheduleInvoker) Invoke() (*model.ModifyJobScheduleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyJobScheduleResponse), nil
	}
}

type ModifyPublicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifyPublicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifyPublicationInvoker) Invoke() (*model.ModifyPublicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifyPublicationResponse), nil
	}
}

type RefreshPublicationSnapshotInvoker struct {
	*invoker.BaseInvoker
}

func (i *RefreshPublicationSnapshotInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RefreshPublicationSnapshotInvoker) Invoke() (*model.RefreshPublicationSnapshotResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RefreshPublicationSnapshotResponse), nil
	}
}

type RefreshSubscriptionInvoker struct {
	*invoker.BaseInvoker
}

func (i *RefreshSubscriptionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RefreshSubscriptionInvoker) Invoke() (*model.RefreshSubscriptionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RefreshSubscriptionResponse), nil
	}
}

type RestartDbAgentJobInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestartDbAgentJobInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestartDbAgentJobInvoker) Invoke() (*model.RestartDbAgentJobResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestartDbAgentJobResponse), nil
	}
}

type RevokeSqlserverDbUserPrivilegeInvoker struct {
	*invoker.BaseInvoker
}

func (i *RevokeSqlserverDbUserPrivilegeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RevokeSqlserverDbUserPrivilegeInvoker) Invoke() (*model.RevokeSqlserverDbUserPrivilegeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RevokeSqlserverDbUserPrivilegeResponse), nil
	}
}

type SetInstancesDbShrinkInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetInstancesDbShrinkInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetInstancesDbShrinkInvoker) Invoke() (*model.SetInstancesDbShrinkResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetInstancesDbShrinkResponse), nil
	}
}

type SetInstancesNewDbShrinkInvoker struct {
	*invoker.BaseInvoker
}

func (i *SetInstancesNewDbShrinkInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SetInstancesNewDbShrinkInvoker) Invoke() (*model.SetInstancesNewDbShrinkResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SetInstancesNewDbShrinkResponse), nil
	}
}

type SwitchDbAgentJobInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchDbAgentJobInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchDbAgentJobInvoker) Invoke() (*model.SwitchDbAgentJobResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchDbAgentJobResponse), nil
	}
}

type SyncReplicationMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *SyncReplicationMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SyncReplicationMetadataInvoker) Invoke() (*model.SyncReplicationMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SyncReplicationMetadataResponse), nil
	}
}

type UpdateStatisticsInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateStatisticsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateStatisticsInvoker) Invoke() (*model.UpdateStatisticsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateStatisticsResponse), nil
	}
}

type ValidateInstanceConnectionInvoker struct {
	*invoker.BaseInvoker
}

func (i *ValidateInstanceConnectionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ValidateInstanceConnectionInvoker) Invoke() (*model.ValidateInstanceConnectionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ValidateInstanceConnectionResponse), nil
	}
}

type CloseAutoSqlLimitingInvoker struct {
	*invoker.BaseInvoker
}

func (i *CloseAutoSqlLimitingInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CloseAutoSqlLimitingInvoker) Invoke() (*model.CloseAutoSqlLimitingResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CloseAutoSqlLimitingResponse), nil
	}
}

type ListSqlStatisticsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSqlStatisticsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSqlStatisticsInvoker) Invoke() (*model.ListSqlStatisticsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSqlStatisticsResponse), nil
	}
}

type OpenAutoSqlLimitingInvoker struct {
	*invoker.BaseInvoker
}

func (i *OpenAutoSqlLimitingInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *OpenAutoSqlLimitingInvoker) Invoke() (*model.OpenAutoSqlLimitingResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.OpenAutoSqlLimitingResponse), nil
	}
}

type ResetViewSqlStatisticsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResetViewSqlStatisticsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResetViewSqlStatisticsInvoker) Invoke() (*model.ResetViewSqlStatisticsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResetViewSqlStatisticsResponse), nil
	}
}

type CreateSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateSupabaseApplicationInvoker) Invoke() (*model.CreateSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateSupabaseApplicationResponse), nil
	}
}

type DeleteSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteSupabaseApplicationInvoker) Invoke() (*model.DeleteSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteSupabaseApplicationResponse), nil
	}
}

type ListAiApplicationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListAiApplicationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListAiApplicationsInvoker) Invoke() (*model.ListAiApplicationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListAiApplicationsResponse), nil
	}
}

type ListSupabaseApplicationApiKeysInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSupabaseApplicationApiKeysInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSupabaseApplicationApiKeysInvoker) Invoke() (*model.ListSupabaseApplicationApiKeysResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSupabaseApplicationApiKeysResponse), nil
	}
}

type ListSupabaseApplicationFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSupabaseApplicationFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSupabaseApplicationFlavorsInvoker) Invoke() (*model.ListSupabaseApplicationFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSupabaseApplicationFlavorsResponse), nil
	}
}

type ModifySupabaseApplicationAuthConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifySupabaseApplicationAuthConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifySupabaseApplicationAuthConfigInvoker) Invoke() (*model.ModifySupabaseApplicationAuthConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifySupabaseApplicationAuthConfigResponse), nil
	}
}

type ModifySupabaseApplicationPasswordInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifySupabaseApplicationPasswordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifySupabaseApplicationPasswordInvoker) Invoke() (*model.ModifySupabaseApplicationPasswordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifySupabaseApplicationPasswordResponse), nil
	}
}

type ModifySupabaseApplicationStorageInvoker struct {
	*invoker.BaseInvoker
}

func (i *ModifySupabaseApplicationStorageInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ModifySupabaseApplicationStorageInvoker) Invoke() (*model.ModifySupabaseApplicationStorageResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ModifySupabaseApplicationStorageResponse), nil
	}
}

type ResetSupabaseApplicationApiKeyInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResetSupabaseApplicationApiKeyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResetSupabaseApplicationApiKeyInvoker) Invoke() (*model.ResetSupabaseApplicationApiKeyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResetSupabaseApplicationApiKeyResponse), nil
	}
}

type RestartSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *RestartSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RestartSupabaseApplicationInvoker) Invoke() (*model.RestartSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RestartSupabaseApplicationResponse), nil
	}
}

type ShowSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSupabaseApplicationInvoker) Invoke() (*model.ShowSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSupabaseApplicationResponse), nil
	}
}

type ShowSupabaseApplicationApiKeyValueInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSupabaseApplicationApiKeyValueInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSupabaseApplicationApiKeyValueInvoker) Invoke() (*model.ShowSupabaseApplicationApiKeyValueResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSupabaseApplicationApiKeyValueResponse), nil
	}
}

type ShowSupabaseApplicationAuthConfigInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSupabaseApplicationAuthConfigInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSupabaseApplicationAuthConfigInvoker) Invoke() (*model.ShowSupabaseApplicationAuthConfigResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSupabaseApplicationAuthConfigResponse), nil
	}
}

type StartSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *StartSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StartSupabaseApplicationInvoker) Invoke() (*model.StartSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StartSupabaseApplicationResponse), nil
	}
}

type StopSupabaseApplicationInvoker struct {
	*invoker.BaseInvoker
}

func (i *StopSupabaseApplicationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *StopSupabaseApplicationInvoker) Invoke() (*model.StopSupabaseApplicationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.StopSupabaseApplicationResponse), nil
	}
}

type SwitchSupabaseApplicationEipBindInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchSupabaseApplicationEipBindInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchSupabaseApplicationEipBindInvoker) Invoke() (*model.SwitchSupabaseApplicationEipBindResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchSupabaseApplicationEipBindResponse), nil
	}
}

type SwitchSupabaseApplicationSslInvoker struct {
	*invoker.BaseInvoker
}

func (i *SwitchSupabaseApplicationSslInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *SwitchSupabaseApplicationSslInvoker) Invoke() (*model.SwitchSupabaseApplicationSslResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.SwitchSupabaseApplicationSslResponse), nil
	}
}

type GetAvailableVpcsInvoker struct {
	*invoker.BaseInvoker
}

func (i *GetAvailableVpcsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *GetAvailableVpcsInvoker) Invoke() (*model.GetAvailableVpcsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.GetAvailableVpcsResponse), nil
	}
}
