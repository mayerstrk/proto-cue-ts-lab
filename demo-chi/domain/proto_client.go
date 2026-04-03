package domain

type CreateOfferResponse struct {
	OK           bool               `json:"ok"`
	ForwardedVia string             `json:"forwardedVia"`
	Request      CreateOfferRequest `json:"request"`
}

// TODO: Replace this stub with generated Go protobuf client code once the
// shared domain package emits Go proto bindings.
func ProxyCreateOffer(request CreateOfferRequest) (CreateOfferResponse, error) {
	return CreateOfferResponse{
		OK:           true,
		ForwardedVia: "proto-client-stub",
		Request:      request,
	}, nil
}
