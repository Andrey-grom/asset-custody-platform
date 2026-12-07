import express, { type Response } from "express";
import type { Logger } from "pino";

export interface AppDeps {
  checkReady: () => Promise<void>;
  logger: Logger;
}

export function createApp(deps: AppDeps): express.Express {
  const app = express();
  app.disable("x-powered-by");

  app.get("/healthz", (_req, res) => {
    res.status(200).json({ status: "ok" });
  });

  app.get("/readyz", (_req, res) => {
    void respondReady(deps, res);
  });

  return app;
}

async function respondReady(deps: AppDeps, res: Response): Promise<void> {
  try {
    await deps.checkReady();
    res.status(200).json({ status: "ok" });
  } catch (err: unknown) {
    deps.logger.error({ err }, "readiness check failed");
    if (res.headersSent) {
      return;
    }
    res.status(503).json({ status: "not_ready" });
  }
}
