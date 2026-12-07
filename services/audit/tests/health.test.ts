import request from "supertest";
import { pino } from "pino";
import { describe, expect, it } from "vitest";
import { createApp } from "../src/app.js";

function appWith(checkReady: () => Promise<void>) {
  return createApp({
    checkReady,
    logger: pino({ level: "silent" }),
  });
}

function ready(): Promise<void> {
  return Promise.resolve();
}

describe("GET /healthz", () => {
  it("returns ok", async () => {
    const response = await request(appWith(ready)).get("/healthz");

    expect(response.status).toBe(200);
    expect(response.headers["content-type"]).toMatch(/application\/json/);
    expect(response.body).toEqual({ status: "ok" });
  });
});

describe("GET /readyz", () => {
  it("returns ok when the dependency check passes", async () => {
    const response = await request(appWith(ready)).get("/readyz");

    expect(response.status).toBe(200);
    expect(response.body).toEqual({ status: "ok" });
  });

  it("returns 503 and does not leak the checker error", async () => {
    const secret = "mongo-password-in-error";
    const response = await request(
      appWith(() => Promise.reject(new Error(secret))),
    ).get("/readyz");

    expect(response.status).toBe(503);
    expect(response.body).toEqual({ status: "not_ready" });
    expect(JSON.stringify(response.body)).not.toContain(secret);
  });
});
