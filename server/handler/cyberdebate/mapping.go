package cyberdebate

import (
	api "blog/api/cyberdebate"
	"blog/dao/model"
)

func toVerdict(v *model.CyberDebateVerdict) *api.CyberDebateVerdict {
	if v == nil {
		return nil
	}
	return &api.CyberDebateVerdict{
		Winner:      v.Winner,
		ProScore:    v.ProScore,
		ConScore:    v.ConScore,
		BestDebater: v.BestDebater,
		Reason:      v.Reason,
		Summary:     v.Summary,
	}
}

func toCyberDebateItem(d *model.CyberDebate) api.CyberDebateItem {
	if d == nil {
		return api.CyberDebateItem{}
	}
	item := api.CyberDebateItem{
		ID:         d.ID,
		IsOwner:    d.IsOwner,
		Motion:     d.Motion,
		ProStance:  d.ProStance,
		ConStance:  d.ConStance,
		Format:     d.Format,
		Status:     d.Status,
		Stage:      d.Stage,
		Result:     toVerdict(d.Result),
		CreatedAt:  d.CreatedAt,
		StartedAt:  d.StartedAt,
		FinishedAt: d.FinishedAt,
	}
	if d.Messages != nil {
		messages := make([]api.CyberDebateMessage, 0, len(*d.Messages))
		for _, msg := range *d.Messages {
			messages = append(messages, api.CyberDebateMessage{
				ID:        msg.ID,
				DebateID:  msg.DebateID,
				Role:      msg.Role,
				Side:      msg.Side,
				Speaker:   msg.Speaker,
				Content:   msg.Content,
				Stage:     msg.Stage,
				CreatedAt: msg.CreatedAt,
			})
		}
		item.Messages = &messages
	}
	return item
}
