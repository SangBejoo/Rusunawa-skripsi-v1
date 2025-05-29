package entity

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// QualificationScore represents a tenant's qualification score for rusunawa
type QualificationScore struct {
	ID            int     `db:"qualification_id" json:"qualification_id"`
	TenantID      int     `db:"tenant_id" json:"tenant_id"`
	Rank          int     `db:"rank" json:"rank"`
	DistanceScore float64 `db:"distance_score" json:"distance_score"`
	TotalScore    float64 `db:"total_score" json:"total_score"`
	Qualified     bool    `db:"qualified" json:"qualified"`
	Notes         string  `db:"notes" json:"notes"`
	Tenant        *Tenant `json:"tenant"`
}

// ToProto converts a QualificationScore entity to a QualificationScore proto message
func (q *QualificationScore) ToProto() *base.QualificationScore {
	if q == nil {
		return nil
	}

	score := &base.QualificationScore{
		QualificationId: int32(q.ID),
		TenantId:        int32(q.TenantID),
		Rank:            int32(q.Rank),
		DistanceScore:   q.DistanceScore,
		TotalScore:      q.TotalScore,
		Qualified:       q.Qualified,
		Notes:           q.Notes,
	}

	if q.Tenant != nil {
		score.Tenant = q.Tenant.ToProto()
	}

	return score
}

// QualificationScoreList represents a list of qualification scores
type QualificationScoreList []*QualificationScore

// ToProto converts a QualificationScoreList to a slice of proto QualificationScore messages
func (ql QualificationScoreList) ToProto() []*base.QualificationScore {
	if ql == nil {
		return nil
	}

	scores := make([]*base.QualificationScore, len(ql))
	for i, score := range ql {
		scores[i] = score.ToProto()
	}

	return scores
}
