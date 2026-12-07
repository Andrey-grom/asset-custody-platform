import { describe, expect, it } from "vitest";
import { loadConfig } from "../src/config.js";

describe("loadConfig", () => {
  it("applies defaults", () => {
    const config = loadConfig({ MONGODB_URI: "mongodb://localhost:27017/audit" });

    expect(config.port).toBe(8081);
    expect(config.logLevel).toBe("info");
    expect(config.shutdownTimeoutMs).toBe(10_000);
    expect(config.mongodbUri).toBe("mongodb://localhost:27017/audit");
  });

  it("reads explicit values", () => {
    const config = loadConfig({
      PORT: "9091",
      MONGODB_URI: "mongodb://localhost:27017/audit",
      LOG_LEVEL: "debug",
      SHUTDOWN_TIMEOUT_MS: "3000",
    });

    expect(config.port).toBe(9091);
    expect(config.logLevel).toBe("debug");
    expect(config.shutdownTimeoutMs).toBe(3000);
  });

  it("rejects a missing MongoDB URI", () => {
    expect(() => loadConfig({ MONGODB_URI: " " })).toThrow(/MONGODB_URI is required/);
  });

  it("rejects invalid values", () => {
    const uri = { MONGODB_URI: "mongodb://localhost:27017/audit" };
    expect(() => loadConfig({ ...uri, PORT: "0" })).toThrow(/PORT/);
    expect(() => loadConfig({ ...uri, LOG_LEVEL: "verbose" })).toThrow(/LOG_LEVEL/);
    expect(() => loadConfig({ ...uri, SHUTDOWN_TIMEOUT_MS: "-1" })).toThrow(/SHUTDOWN_TIMEOUT_MS/);
  });
});
