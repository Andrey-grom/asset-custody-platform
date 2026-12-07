import { MongoClient } from "mongodb";

const defaultSelectionTimeoutMS = 2_000;

// The driver closes its topology when the first connection attempt fails, and a
// closed client rejects every later operation. Readiness has to be able to
// recover, so a failed ping drops the client and the next check opens a new one.
export class MongoChecker {
  private client: MongoClient | undefined;

  constructor(
    private readonly uri: string,
    private readonly selectionTimeoutMS = defaultSelectionTimeoutMS,
  ) {}

  async ping(): Promise<void> {
    const client = this.ensureClient();
    try {
      await client.db("admin").command({ ping: 1 });
    } catch (err) {
      await this.discardClient();
      throw err;
    }
  }

  async close(): Promise<void> {
    await this.discardClient();
  }

  private ensureClient(): MongoClient {
    if (this.client) {
      return this.client;
    }
    const client = new MongoClient(this.uri, {
      serverSelectionTimeoutMS: this.selectionTimeoutMS,
    });
    this.client = client;
    return client;
  }

  private async discardClient(): Promise<void> {
    const client = this.client;
    this.client = undefined;
    if (!client) {
      return;
    }
    try {
      await client.close();
    } catch {
      // The pool is already unusable after a failed ping.
    }
  }
}
