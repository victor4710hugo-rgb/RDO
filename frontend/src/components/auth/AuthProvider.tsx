"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { usePathname, useRouter } from "next/navigation";
import { ApiError } from "@/lib/api";
import {
  clearAuthToken,
  getAuthToken,
  getCachedUser,
  setAuthToken,
  setCachedUser,
  UNAUTHORIZED_EVENT,
} from "@/lib/auth-storage";
import { authService } from "@/services/auth";
import type { User } from "@/types";

interface AuthContextValue {
  user: User | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const logout = useCallback(() => {
    clearAuthToken();
    setUser(null);
    router.replace("/login");
  }, [router]);

  useEffect(() => {
    let alive = true;
    const token = getAuthToken();
    const cached = getCachedUser();

    if (!token) {
      Promise.resolve().then(() => {
        if (alive) setLoading(false);
      });
      return () => {
        alive = false;
      };
    }

    // Hidrata sessão local imediatamente para permitir uso 100% offline sem travar.
    if (cached) {
      Promise.resolve().then(() => {
        if (alive) {
          setUser(cached);
          setLoading(false);
        }
      });
    }

    // Revalida com o servidor em segundo plano; só limpa sessão em 401/403 reais.
    authService
      .me()
      .then((me) => {
        if (!alive) return;
        setCachedUser(me);
        setUser(me);
      })
      .catch((err: unknown) => {
        if (!alive) return;
        if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
          clearAuthToken();
          setUser(null);
        } else if (!cached) {
          setUser(null);
        }
      })
      .finally(() => {
        if (alive) setLoading(false);
      });

    return () => {
      alive = false;
    };
  }, []);

  useEffect(() => {
    const onUnauthorized = () => {
      setUser(null);
      router.replace("/login");
    };
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
  }, [router]);

  useEffect(() => {
    if (loading) return;
    if (!user && pathname !== "/login") router.replace("/login");
    if (user && pathname === "/login") router.replace("/");
  }, [loading, user, pathname, router]);

  const login = useCallback(
    async (email: string, password: string) => {
      const res = await authService.login(email, password);
      setAuthToken(res.token);
      setCachedUser(res.user);
      setUser(res.user);
      router.replace("/");
    },
    [router],
  );

  return (
    <AuthContext.Provider value={{ user, loading, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth deve ser usado dentro de AuthProvider");
  }
  return ctx;
}
