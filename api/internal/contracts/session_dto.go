package contracts

import "com.tomerab1.mclawdog/internal/models"

type CreateSessionReq struct {
	Command     string               `json:"command" validate:"required,gt=0,lte=120"`
	Dir         string               `json:"dir"`
	Matcher     models.MatcherConfig `json:"matcher"`
	Interactive bool                 `json:"interactive,omitempty"`
}

type SessionResp struct {
	Pid int64 `json:"pid"`
}

type SendInputReq struct {
	Data []byte `json:"data" validate:"required"`
}
