"use client";

import { useState, type FormEvent } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import { ApiError } from "@/lib/api";

export default function LoginPage() {
  const { login, loading } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await login(email.trim(), password);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Não foi possível conectar ao servidor."
      );
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) {
    return (
      <div style={{ minHeight: "100vh", display: "grid", placeItems: "center" }}>
        <p>Carregando...</p>
      </div>
    );
  }

  return (
    <main
      style={{
        minHeight: "100vh",
        display: "grid",
        placeItems: "center",
        padding: "1.5rem",
      }}
    >
      <section
        style={{
          width: "100%",
          maxWidth: "380px",
          padding: "2rem",
          borderRadius: "12px",
          border: "1px solid currentColor",
          display: "grid",
          gap: "1rem",
        }}
      >
        <h1 style={{ margin: 0, fontSize: "1.4rem" }}>Plataforma RDO</h1>
        <form onSubmit={handleSubmit} style={{ display: "grid", gap: "0.9rem" }}>
          <label style={{ display: "grid", gap: "0.3rem" }}>
            <span>E-mail</span>
            <input
              type="email"
              required
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="admin@rdo.local"
              style={{
                padding: "0.6rem",
                borderRadius: "8px",
                border: "1px solid currentColor",
                background: "transparent",
                color: "inherit",
              }}
            />
          </label>
          <label style={{ display: "grid", gap: "0.3rem" }}>
            <span>Senha</span>
            <input
              type="password"
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              style={{
                padding: "0.6rem",
                borderRadius: "8px",
                border: "1px solid currentColor",
                background: "transparent",
                color: "inherit",
              }}
            />
          </label>
          {error && (
            <div role="alert" style={{ color: "#b91c1c", fontSize: "0.9rem" }}>
              {error}
            </div>
          )}
          <button type="submit" disabled={submitting} className="chip">
            {submitting ? "Entrando..." : "Entrar"}
          </button>
        </form>
      </section>
    </main>
  );
}
