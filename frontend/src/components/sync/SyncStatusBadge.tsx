"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { IconSync } from "@/components/ui/Icons";
import { getSyncStats, SYNC_EVENT } from "@/lib/sync-engine";

export function SyncStatusBadge() {
  const [online, setOnline] = useState(true);
  const [pending, setPending] = useState(0);
  const [conflicts, setConflicts] = useState(0);

  useEffect(() => {
    const refresh = () => {
      setOnline(typeof navigator === "undefined" ? true : navigator.onLine);
      getSyncStats()
        .then((s) => {
          setPending(s.pendingCount);
          setConflicts(s.conflictCount);
        })
        .catch(() => {});
    };

    refresh();
    window.addEventListener("online", refresh);
    window.addEventListener("offline", refresh);
    window.addEventListener(SYNC_EVENT, refresh);
    return () => {
      window.removeEventListener("online", refresh);
      window.removeEventListener("offline", refresh);
      window.removeEventListener(SYNC_EVENT, refresh);
    };
  }, []);

  const badgeClass = conflicts > 0 ? "blocked" : !online ? "rejected" : pending > 0 ? "submitted" : "done";
  const label = conflicts > 0
    ? `${conflicts} conflito(s)`
    : !online
      ? pending > 0 ? `Offline · ${pending} fila` : "Offline"
      : pending > 0
        ? `${pending} pendente(s)`
        : "Online";

  return (
    <Link
      href="/sincronizacao"
      className={`badge ${badgeClass}`}
      style={{ display: "inline-flex", alignItems: "center", gap: 5, textDecoration: "none", padding: "4px 10px" }}
      title="Abrir painel de sincronização offline"
    >
      <IconSync />
      <span>{label}</span>
    </Link>
  );
}
