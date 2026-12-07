export interface Config {
  port: number;
  mongodbUri: string;
  logLevel: string;
  shutdownTimeoutMs: number;
}

const logLevels = new Set([
  "fatal",
  "error",
  "warn",
  "info",
  "debug",
  "trace",
  "silent",
]);

export function loadConfig(env: NodeJS.ProcessEnv = process.env): Config {
  const mongodbUri = env.MONGODB_URI?.trim() ?? "";
  if (mongodbUri === "") {
    throw new Error("MONGODB_URI is required");
  }

  const logLevel = (env.LOG_LEVEL?.trim() || "info").toLowerCase();
  if (!logLevels.has(logLevel)) {
    throw new Error(
      `invalid LOG_LEVEL "${logLevel}" (want fatal, error, warn, info, debug, trace, or silent)`,
    );
  }

  return {
    port: parsePort(env.PORT),
    mongodbUri,
    logLevel,
    shutdownTimeoutMs: parsePositiveInt(env.SHUTDOWN_TIMEOUT_MS, 10_000, "SHUTDOWN_TIMEOUT_MS"),
  };
}

function parsePort(raw: string | undefined): number {
  const value = raw === undefined || raw.trim() === "" ? "8081" : raw.trim();
  if (!/^[0-9]+$/.test(value)) {
    throw new Error("PORT must be an integer from 1 to 65535");
  }
  const port = Number(value);
  if (port < 1 || port > 65535) {
    throw new Error("PORT must be an integer from 1 to 65535");
  }
  return port;
}

function parsePositiveInt(raw: string | undefined, fallback: number, name: string): number {
  if (raw === undefined || raw.trim() === "") {
    return fallback;
  }
  const value = raw.trim();
  if (!/^[0-9]+$/.test(value) || Number(value) <= 0) {
    throw new Error(`${name} must be a positive integer`);
  }
  return Number(value);
}
