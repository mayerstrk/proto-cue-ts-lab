import type { CreateOfferRequest } from "./index.js";

type CreateOfferResponse = {
  ok: true;
  forwardedVia: "proto-client-stub";
  request: CreateOfferRequest;
};

// TODO: Replace this with generated TS protobuf client code once the shared
// domain package grows a TS proto-client backend.
export async function proxyCreateOffer(
  request: CreateOfferRequest,
): Promise<CreateOfferResponse> {
  return {
    ok: true,
    forwardedVia: "proto-client-stub",
    request,
  };
}
