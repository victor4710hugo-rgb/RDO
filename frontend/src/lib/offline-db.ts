import type { OutboxEntry } from "@/types";

const DB_NAME = "rdo_offline_v1";
const DB_VERSION = 1;
const STORES = { cache: "cache", outbox: "outbox", meta: "meta" } as const;

function hasIDB(): boolean {
  return typeof window !== "undefined" && typeof window.indexedDB !== "undefined";
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = window.indexedDB.open(DB_NAME, DB_VERSION);
    req.onupgradeneeded = () => {
      const db = req.result;
      if (!db.objectStoreNames.contains(STORES.cache)) db.createObjectStore(STORES.cache);
      if (!db.objectStoreNames.contains(STORES.outbox)) db.createObjectStore(STORES.outbox, { keyPath: "id" });
      if (!db.objectStoreNames.contains(STORES.meta)) db.createObjectStore(STORES.meta);
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

async function runTx<T>(
  storeName: string,
  mode: IDBTransactionMode,
  work: (store: IDBObjectStore) => IDBRequest<T>,
): Promise<T | undefined> {
  if (!hasIDB()) return undefined;
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(storeName, mode);
    const req = work(tx.objectStore(storeName));
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
    tx.oncomplete = () => db.close();
  });
}

export async function cacheSet<T>(key: string, value: T): Promise<void> {
  await runTx(STORES.cache, "readwrite", (s) => s.put(value, key));
}

export async function cacheGet<T>(key: string): Promise<T | null> {
  const res = await runTx<T>(STORES.cache, "readonly", (s) => s.get(key));
  return res ?? null;
}

export async function metaSet(key: string, value: string): Promise<void> {
  await runTx(STORES.meta, "readwrite", (s) => s.put(value, key));
}

export async function metaGet(key: string): Promise<string | null> {
  const res = await runTx<string>(STORES.meta, "readonly", (s) => s.get(key));
  return res ?? null;
}

export async function getOrCreateDeviceId(): Promise<string> {
  const existing = await metaGet("device_id");
  if (existing) return existing;
  const id = typeof crypto !== "undefined" && crypto.randomUUID
    ? `dev-${crypto.randomUUID()}`
    : `dev-${Date.now()}`;
  await metaSet("device_id", id);
  return id;
}

export async function outboxPut(entry: OutboxEntry): Promise<void> {
  await runTx(STORES.outbox, "readwrite", (s) => s.put(entry));
}

export async function outboxDelete(id: string): Promise<void> {
  await runTx(STORES.outbox, "readwrite", (s) => s.delete(id));
}

export async function outboxList(): Promise<OutboxEntry[]> {
  const res = await runTx<OutboxEntry[]>(STORES.outbox, "readonly", (s) => s.getAll());
  return (res ?? []).sort((a, b) => b.updated_at.localeCompare(a.updated_at));
}
