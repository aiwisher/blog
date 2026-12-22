package cyberdebate

import (
	"encoding/json"
	"errors"
	"time"

	"blog/dao"
	"blog/dao/model"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("cyber debate not found")

func decodeResult(d *model.CyberDebate) {
	if d == nil || d.ResultJSON == "" {
		return
	}
	var v model.CyberDebateVerdict
	if err := json.Unmarshal([]byte(d.ResultJSON), &v); err == nil {
		d.Result = &v
	}
}

func CreateDebate(d *model.CyberDebate) error {
	return dao.Db.Create(d).Error
}

// ListDebates 返回最近的非草稿比赛；创建者本人（或管理员）额外能看到自己的草稿。
func ListDebates(limit int, viewerID int64, includeDrafts bool) ([]model.CyberDebate, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	list := make([]model.CyberDebate, 0, limit)
	query := dao.Db.Model(&model.CyberDebate{})
	if includeDrafts {
		// 管理员可查看全部草稿
	} else if viewerID > 0 {
		query = query.Where("status <> ? OR user_id = ?", model.CyberDebateStatusDraft, viewerID)
	} else {
		query = query.Where("status <> ?", model.CyberDebateStatusDraft)
	}
	if err := query.Order("created_at DESC").Limit(limit).Find(&list).Error; err != nil {
		return nil, err
	}
	for i := range list {
		decodeResult(&list[i])
	}
	return list, nil
}

// CountDraftsByUser 统计用户当前未开始的草稿数量，用于限制草稿堆积。
func CountDraftsByUser(userID int64) (int64, error) {
	var count int64
	err := dao.Db.Model(&model.CyberDebate{}).
		Where("user_id = ? AND status = ?", userID, model.CyberDebateStatusDraft).
		Count(&count).Error
	return count, err
}

// LastStartedAt 返回用户最近一次开赛时间，没有开赛记录时返回零值。
func LastStartedAt(userID int64) (time.Time, error) {
	var d model.CyberDebate
	err := dao.Db.Select("started_at").
		Where("user_id = ? AND started_at IS NOT NULL", userID).
		Order("started_at DESC").
		First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	if d.StartedAt == nil {
		return time.Time{}, nil
	}
	return *d.StartedAt, nil
}

// CountStartedSince 统计 since 之后开赛的场次；userID=0 表示全站统计。
func CountStartedSince(userID int64, since time.Time) (int64, error) {
	var count int64
	query := dao.Db.Model(&model.CyberDebate{}).
		Where("started_at IS NOT NULL AND started_at >= ?", since)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	err := query.Count(&count).Error
	return count, err
}

// CleanupExpiredDrafts 清理 before 之前创建且从未开始的草稿及其消息。
func CleanupExpiredDrafts(before time.Time) (int, error) {
	total := 0
	for {
		var ids []string
		err := dao.Db.Model(&model.CyberDebate{}).
			Where("status = ? AND created_at < ?", model.CyberDebateStatusDraft, before).
			Limit(200).
			Pluck("id", &ids).Error
		if err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		err = dao.Db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("debate_id IN ?", ids).Delete(&model.CyberDebateMessage{}).Error; err != nil {
				return err
			}
			return tx.Where("id IN ?", ids).Delete(&model.CyberDebate{}).Error
		})
		if err != nil {
			return total, err
		}
		total += len(ids)
		if len(ids) < 200 {
			return total, nil
		}
	}
}

func GetDebate(id string) (*model.CyberDebate, error) {
	var d model.CyberDebate
	err := dao.Db.Where("id = ?", id).First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	decodeResult(&d)
	return &d, nil
}

func ListMessages(debateID string) ([]model.CyberDebateMessage, error) {
	list := make([]model.CyberDebateMessage, 0)
	if err := dao.Db.Where("debate_id = ?", debateID).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func InsertMessage(m *model.CyberDebateMessage) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	return dao.Db.Create(m).Error
}

func SetRunning(id string) error {
	return dao.Db.Model(&model.CyberDebate{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":     model.CyberDebateStatusRunning,
			"stage":      "准备开场",
			"started_at": gorm.Expr("COALESCE(started_at, ?)", time.Now()),
		}).Error
}

func SetStage(id, stage string) error {
	return dao.Db.Model(&model.CyberDebate{}).Where("id = ?", id).Update("stage", stage).Error
}

func SetFinished(id, status, stage, resultJSON string) error {
	updates := map[string]any{
		"status":      status,
		"stage":       stage,
		"finished_at": time.Now(),
	}
	if resultJSON != "" {
		updates["result_json"] = resultJSON
	}
	return dao.Db.Model(&model.CyberDebate{}).Where("id = ?", id).Updates(updates).Error
}

func DeleteDebate(id string) error {
	return dao.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("debate_id = ?", id).Delete(&model.CyberDebateMessage{}).Error; err != nil {
			return err
		}
		res := tx.Where("id = ?", id).Delete(&model.CyberDebate{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func EncodeResult(v *model.CyberDebateVerdict) (string, error) {
	if v == nil {
		return "", nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// RecoverStaleRuns 在服务启动时把上次进程遗留的 running 比赛标记为中断，避免永久卡在进行中。
func RecoverStaleRuns() error {
	return dao.Db.Model(&model.CyberDebate{}).
		Where("status = ?", model.CyberDebateStatusRunning).
		Updates(map[string]any{
			"status":      model.CyberDebateStatusFailed,
			"stage":       "比赛中断",
			"finished_at": time.Now(),
		}).Error
}
