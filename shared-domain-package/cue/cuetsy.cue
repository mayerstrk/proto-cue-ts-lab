package schema

Status: "draft" | "sent" | "signed" | "expired" @cuetsy(kind="type")

DurationMonths: 6 | 8 | 10 | 12 @cuetsy(kind="type")

CreateOfferRequest: {
	id:             string
	programCode:    string
	durationMonths: DurationMonths
	status:         Status
	signedAt?:      string
} @cuetsy(kind="type")
