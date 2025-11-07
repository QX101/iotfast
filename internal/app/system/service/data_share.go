/*
* @desc:数据共享服务
* @url:www.ddsiot.cn
* @Author: dwx
* @Date:   2023/10/10 14:46
*/

package service

import (
	"context"
	"time"

	"github.com/xiaodingding/iotfast/internal/app/system/dao"
	"github.com/xiaodingding/iotfast/internal/app/system/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type IDataShare interface {
	// CreateShare 创建数据共享规则
	CreateShare(ctx context.Context, req *entity.SysDataShare) (err error)
	// UpdateShare 更新数据共享规则
	UpdateShare(ctx context.Context, req *entity.SysDataShare) (err error)
	// DeleteShare 删除数据共享规则
	DeleteShare(ctx context.Context, id uint64) (err error)
	// GetShare 获取数据共享规则
	GetShare(ctx context.Context, id uint64) (share *entity.SysDataShare, err error)
	// ListShares 获取数据共享规则列表
	ListShares(ctx context.Context, sourceTenantId uint64, targetTenantId uint64, dataScope string) (list []*entity.SysDataShare, err error)
	// CheckSharePermission 检查数据共享权限
	CheckSharePermission(ctx context.Context, sourceTenantId uint64, targetTenantId uint64, dataScope string, action string) (hasPermission bool, err error)
	// GetSharedDataScopes 获取目标租户可访问的数据范围
	GetSharedDataScopes(ctx context.Context, sourceTenantId uint64, targetTenantId uint64) (scopes []string, err error)
}

type dataShareImpl struct{}

var dataShareService = dataShareImpl{}

func DataShare() IDataShare {
	return &dataShareService
}

// CreateShare 创建数据共享规则
func (s *dataShareImpl) CreateShare(ctx context.Context, req *entity.SysDataShare) (err error) {
	if req.SourceTenantId == 0 || req.TargetTenantId == 0 || req.DataScope == "" {
		err = gerror.New("参数错误")
		return
	}
	// 检查共享规则是否已存在
	count, err := dao.SysDataShare.Ctx(ctx).Where(dao.SysDataShare.Columns().SourceTenantId, req.SourceTenantId).
		Where(dao.SysDataShare.Columns().TargetTenantId, req.TargetTenantId).
		Where(dao.SysDataShare.Columns().DataScope, req.DataScope).
		Count()
	if err != nil {
		return
	}
	if count > 0 {
		err = gerror.New("共享规则已存在")
		return
	}
	// 默认状态为启用
	if req.Status == 0 {
		req.Status = 1
	}
	_, err = dao.SysDataShare.Ctx(ctx).Insert(req)
	return
}

// UpdateShare 更新数据共享规则
func (s *dataShareImpl) UpdateShare(ctx context.Context, req *entity.SysDataShare) (err error) {
	if req.Id == 0 {
		err = gerror.New("参数错误")
		return
	}
	_, err = dao.SysDataShare.Ctx(ctx).Where(dao.SysDataShare.Columns().Id, req.Id).Update(req)
	return
}

// DeleteShare 删除数据共享规则
func (s *dataShareImpl) DeleteShare(ctx context.Context, id uint64) (err error) {
	if id == 0 {
		err = gerror.New("参数错误")
		return
	}
	_, err = dao.SysDataShare.Ctx(ctx).Where(dao.SysDataShare.Columns().Id, id).Delete()
	return
}

// GetShare 获取数据共享规则
func (s *dataShareImpl) GetShare(ctx context.Context, id uint64) (share *entity.SysDataShare, err error) {
	if id == 0 {
		err = gerror.New("参数错误")
		return
	}
	share = &entity.SysDataShare{}
	err = dao.SysDataShare.Ctx(ctx).Where(dao.SysDataShare.Columns().Id, id).Scan(share)
	return
}

// ListShares 获取数据共享规则列表
func (s *dataShareImpl) ListShares(ctx context.Context, sourceTenantId uint64, targetTenantId uint64, dataScope string) (list []*entity.SysDataShare, err error) {
	m := dao.SysDataShare.Ctx(ctx)
	if sourceTenantId > 0 {
		m = m.Where(dao.SysDataShare.Columns().SourceTenantId, sourceTenantId)
	}
	if targetTenantId > 0 {
		m = m.Where(dao.SysDataShare.Columns().TargetTenantId, targetTenantId)
	}
	if dataScope != "" {
		m = m.Where(dao.SysDataShare.Columns().DataScope, dataScope)
	}
	// 只返回启用的共享规则
	m = m.Where(dao.SysDataShare.Columns().Status, 1)
	// 检查有效期
	now := time.Now()
	m = m.Where(dao.SysDataShare.Columns().StartTime+" <= ? or " + dao.SysDataShare.Columns().StartTime + " is null", now)
	m = m.Where(dao.SysDataShare.Columns().EndTime+" >= ? or " + dao.SysDataShare.Columns().EndTime + " is null", now)
	err = m.Scan(&list)
	return
}

// CheckSharePermission 检查数据共享权限
func (s *dataShareImpl) CheckSharePermission(ctx context.Context, sourceTenantId uint64, targetTenantId uint64, dataScope string, action string) (hasPermission bool, err error) {
	if sourceTenantId == 0 || targetTenantId == 0 || dataScope == "" || action == "" {
		err = gerror.New("参数错误")
		return
	}
	// 获取有效的共享规则
	list, err := s.ListShares(ctx, sourceTenantId, targetTenantId, dataScope)
	if err != nil {
		return
	}
	if len(list) == 0 {
		return false, nil
	}
	// 检查操作权限
	for _, share := range list {
		if action == "read" && share.ShareType >= 1 {
			hasPermission = true
			return
		}
		if action == "write" && share.ShareType >= 2 {
			hasPermission = true
			return
		}
	}
	return
}

// GetSharedDataScopes 获取目标租户可访问的数据范围
func (s *dataShareImpl) GetSharedDataScopes(ctx context.Context, sourceTenantId uint64, targetTenantId uint64) (scopes []string, err error) {
	if sourceTenantId == 0 || targetTenantId == 0 {
		err = gerror.New("参数错误")
		return
	}
	// 获取有效的共享规则
	list, err := s.ListShares(ctx, sourceTenantId, targetTenantId, "")
	if err != nil {
		return
	}
	// 提取数据范围
	scopeMap := make(map[string]bool)
	for _, share := range list {
		if !scopeMap[share.DataScope] {
			scopeMap[share.DataScope] = true
			scopes = append(scopes, share.DataScope)
		}
	}
	return
}
