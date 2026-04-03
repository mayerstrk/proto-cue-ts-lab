import { Hono } from "hono";
import { proxyCreateOffer, validateCreateOfferRequest } from "./domain/index.js";

const app = new Hono();

app.post("/offers", async (c) => {
  const payload = await c.req.json();
  const request = await validateCreateOfferRequest(payload);
  const response = await proxyCreateOffer(request);
  return c.json(response);
});

export default app;
