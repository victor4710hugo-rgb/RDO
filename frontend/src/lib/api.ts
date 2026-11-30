import { useCallback, useEffect, useState } from "react";
import type {
  Activity,
  CreateUserInput,
  FieldReport,
  FieldReportInput,
  LoginResponse,
  Project,
  UpdateUserInput,
  User,
  WorkOrder,
} from "../types";
import {
  clearAuthToken,
  getAuthToken,
  notifyUnauthorized,
} from "./auth-storage";

const BASE = process.env.NEXT_PUBLIC_API_URL ?? "/api/v1";

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function request<T>(
  path: string,
  options: {
    method?: "GET" | "POST" | "PUT" | "DELETE";
    body?: unknown;
    skipAuthRedirect?: boolean;
  } = {}
): Promise<T> {
  const { method = "GET", body, skipAuthRedirect = false } = options;
  const headers: Record<string, string> = { Accept: "application/json" };

  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  const token = getAuthToken();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (!response.ok) {
    let message = `Erro ${response.status} ao acessar ${path}`;
    try {
      const payload = (await response.json()) as { erro?: string };
      if (payload?.erro) message = payload.erro;
    } catch {
      // Mantém mensagem padrão se o corpo não for JSON
    }

    if (response.status === 401 && !skipAuthRedirect) {
      clearAuthToken();
      notifyUnauthorized();
    }

    throw new ApiError(message, response.status);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return (await response.json()) as T;
}

export const api = {
  login: (email: string, password: string) =>
    request<LoginResponse>("/auth/login", {
      method: "POST",
      body: { email, password },
      skipAuthRedirect: true,
    }),
  me: () => request<User>("/auth/me"),
  projects: () => request<Project[]>("/projects"),
  workOrders: () => request<WorkOrder[]>("/work-orders"),
  activities: () => request<Activity[]>("/activities"),
  fieldReports: () => request<FieldReport[]>("/field-reports"),
  saveFieldReport: (report: FieldReportInput) =>
    request<FieldReport>("/field-reports", { method: "POST", body: report }),
  users: () => request<User[]>("/users"),
  createUser: (input: CreateUserInput) =>
    request<User>("/users", { method: "POST", body: input }),
  updateUser: (id: string, input: UpdateUserInput) =>
    request<User>(`/users/${id}`, { method: "PUT", body: input }),
  deleteUser: (id: string) =>
    request<void>(`/users/${id}`, { method: "DELETE" }),
};

export function useApi<T>(loader: () => Promise<T>) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [tick, setTick] = useState(0);

  const reload = useCallback(() => {
    setLoading(true);
    setError(null);
    setTick((prev) => prev + 1);
  }, []);

  useEffect(() => {
    let alive = true;

    loader()
      .then((result) => {
        if (alive) setData(result);
      })
      .catch((err: Error) => {
        if (alive) setError(err.message);
      })
      .finally(() => {
        if (alive) setLoading(false);
      });

    return () => {
      alive = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tick]);

  return { data, error, loading, reload };
}