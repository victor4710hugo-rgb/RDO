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
          : "Não foi possível conectar ao servidor.",
      );
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) {
    return (
      <div style={{ minHeight: "100vh", display: "grid", placeItems: "center" }}>
        <p>Carregando sessão...</p>
      </div>
    );
  }

  return (
    <div className="login-shell">
      <aside className="login-hero">
        <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
          <span className="brand-mark" style={{ width: 40, height: 40, fontSize: 15 }}>RDO</span>
          <div>
            <b style={{ fontSize: 18 }}>Plataforma RDO</b>
            <small style={{ display: "block", color: "var(--pastel)" }}>Operações de Campo & Obras</small>
          </div>
        </div>

        <div style={{ maxWidth: 440 }}>
          <span className="badge" style={{ background: "var(--accent-soft)", borderColor: "var(--accent)", color: "var(--on-dark)", marginBottom: 14 }}>
            Versão Alfa · Controle de Obra em Tempo Real
          </span>
          <h1 style={{ fontSize: 32, lineHeight: 1.18, margin: "0 0 14px", color: "var(--on-dark)" }}>
            Relatórios Diários, Ordens de Serviço e Avanço Físico no mesmo painel.
          </h1>
          <p style={{ margin: 0, color: "var(--pastel)", fontSize: 14.5, lineHeight: 1.6 }}>
            Acompanhe frentes de trabalho, efetivo por equipe, checklists de segurança e aprovações gerenciais com rastreabilidade completa.
          </p>
        </div>

        <small style={{ color: "var(--pastel)", opacity: 0.78 }}>
          Acesso autenticado via JWT + controle de permissões dinâmico.
        </small>
      </aside>

      <main className="login-panel">
        <section className="form-card fade-in" style={{ width: "100%", maxWidth: 400, marginBottom: 0 }}>
          <div>
            <h2 style={{ fontSize: 22, marginBottom: 4 }}>Entrar na plataforma</h2>
            <p style={{ margin: 0, color: "var(--mu)", fontSize: 13 }}>
              Informe suas credenciais operacionais para continuar.
            </p>
          </div>
          <form onSubmit={handleSubmit} style={{ display: "grid", gap: 12 }}>
            <label className="field">
              E-mail
              <input
                type="email"
                required
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="admin@rdo.local"
              />
            </label>
            <label className="field">
              Senha
              <input
                type="password"
                required
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
              />
            </label>
            {error && <div role="alert" className="alert alert-err">{error}</div>}
            <button type="submit" disabled={submitting} className="btn-primary" style={{ width: "100%", minHeight: 42 }}>
              {submitting ? "Entrando..." : "Acessar painel"}
            </button>
          </form>
        </section>
      </main>
    </div>
  );
}
