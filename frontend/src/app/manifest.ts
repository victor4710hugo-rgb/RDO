import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Plataforma RDO · Operações de Campo",
    short_name: "RDO Campo",
    description:
      "Gestão offline-first de obras, ordens de serviço, atividades e Relatórios Diários de Obra.",
    start_url: "/",
    display: "standalone",
    background_color: "#0e1523",
    theme_color: "#b30f2a",
    lang: "pt-BR",
    icons: [
      {
        src: "/icons/icon.svg",
        sizes: "any",
        type: "image/svg+xml",
        purpose: "any",
      },
    ],
  };
}
