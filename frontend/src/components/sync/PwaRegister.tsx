"use client";

import { useEffect } from "react";
import { getAuthToken } from "@/lib/auth-storage";
import { notifySyncChanged, syncNow } from "@/lib/sync-engine";

export function PwaRegister() {
  useEffect(() => {
    if ("serviceWorker" in navigator) {
      navigator.serviceWorker.register("/sw.js").catch(() => {
        // Ignora erro de registro em ambientes sem suporte a SW
      });
    }

    const onOnline = () => {
      notifySyncChanged();
      if (getAuthToken()) {
        syncNow().catch(() => {});
      }
    };
    const onOffline = () => notifySyncChanged();

    window.addEventListener("online", onOnline);
    window.addEventListener("offline", onOffline);
    return () => {
      window.removeEventListener("online", onOnline);
      window.removeEventListener("offline", onOffline);
    };
  }, []);

  return null;
}
