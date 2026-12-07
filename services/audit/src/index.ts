import { createApp } from "./app.js";
import { loadConfig } from "./config.js";
import { createLogger } from "./logger.js";
import { MongoChecker } from "./mongo.js";

function start(): void {
  let config;
  try {
    config = loadConfig();
  } catch (err: unknown) {
    const message = err instanceof Error ? err.message : "invalid configuration";
    process.stderr.write(`configuration error: ${message}\n`);
    process.exit(1);
  }

  const logger = createLogger(config.logLevel);
  const mongo = new MongoChecker(config.mongodbUri);
  const app = createApp({
    checkReady: () => mongo.ping(),
    logger,
  });

  const server = app.listen(config.port, () => {
    logger.info({ port: config.port }, "listening");
  });

  let shuttingDown = false;

  const shutdown = (signal: string): void => {
    if (shuttingDown) {
      return;
    }
    shuttingDown = true;
    logger.info({ signal }, "shutting down");

    const timer = setTimeout(() => {
      logger.error("shutdown timed out");
      process.exit(1);
    }, config.shutdownTimeoutMs);
    timer.unref();

    server.close((closeErr) => {
      if (closeErr) {
        logger.error({ err: closeErr }, "http server close failed");
        process.exit(1);
      }

      void mongo.close().then(
        () => {
          clearTimeout(timer);
          process.exit(0);
        },
        (mongoErr: unknown) => {
          logger.error({ err: mongoErr }, "mongo close failed");
          process.exit(1);
        },
      );
    });
  };

  process.on("SIGINT", () => {
    shutdown("SIGINT");
  });
  process.on("SIGTERM", () => {
    shutdown("SIGTERM");
  });
}

start();
