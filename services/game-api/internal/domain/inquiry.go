package domain

import "time"

type PlayerInputMode string

const (
	InputSay   PlayerInputMode = "say"
	InputAct   PlayerInputMode = "act"
	InputAskDM PlayerInputMode = "ask_dm"
)

type DMInquiryType string

const (
	InquiryClarifyScene    DMInquiryType = "clarify_scene"
	InquiryClarifyMechanic DMInquiryType = "clarify_mechanic"
	InquiryClarifyPosition DMInquiryType = "clarify_position"
	InquiryInspectAtGlance DMInquiryType = "inspect_at_glance"
	InquiryAskPossibility  DMInquiryType = "ask_possibility"
	InquiryAskRisk         DMInquiryType = "ask_risk"
	InquiryAskRule         DMInquiryType = "ask_rule"
)

type SubmitDMInquiryRequest struct {
	CampaignID  string `json:"campaignId"`
	CharacterID string `json:"characterId"`
	SceneID     string `json:"sceneId"`
	Question    string `json:"question"`
}

type SubmitDMInquiryResponse struct {
	InquiryID        string            `json:"inquiryId"`
	InquiryType      DMInquiryType     `json:"inquiryType"`
	Messages         []GameMessage     `json:"messages"`
	Contracts        []DMContract      `json:"contracts,omitempty"`
	SuggestedActions []SuggestedAction `json:"suggestedActions,omitempty"`
}

type DMInquiry struct {
	ID          string        `json:"id"`
	CampaignID  string        `json:"campaignId"`
	CharacterID string        `json:"characterId"`
	SceneID     string        `json:"sceneId"`
	Question    string        `json:"question"`
	InquiryType DMInquiryType `json:"inquiryType"`
	CreatedAt   time.Time     `json:"createdAt"`
}
