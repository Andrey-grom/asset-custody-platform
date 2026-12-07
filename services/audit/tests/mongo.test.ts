import { describe, expect, it } from "vitest";
import { MongoChecker } from "../src/mongo.js";

describe("MongoChecker", () => {
  it("tries again after a failed ping instead of staying closed", async () => {
    const checker = new MongoChecker("mongodb://127.0.0.1:1", 400);

    const first = await failedPing(checker);
    const second = await failedPing(checker);
    await checker.close();

    expect(first.message).not.toMatch(/Topology is closed/);
    expect(second.message).not.toMatch(/Topology is closed/);
  });
});

async function failedPing(checker: MongoChecker): Promise<Error> {
  try {
    await checker.ping();
  } catch (err) {
    if (err instanceof Error) {
      return err;
    }
    return new Error("ping failed");
  }
  throw new Error("ping succeeded against a closed port");
}
