export type Theme = "light" | "dark";

const THEME_KEY = "rdo_theme";

export const THEME_INIT_SCRIPT = `(function () {
  var theme;
  try {
    var savedTheme = localStorage.getItem("${THEME_KEY}");
    if (savedTheme === "light" || savedTheme === "dark") theme = savedTheme;
  } catch (error) {
    console.error("Não foi possível ler a preferência de tema.", error);
  }
  if (!theme) {
    try {
      theme = window.matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light";
    } catch (error) {
      console.error("Não foi possível detectar o tema do sistema.", error);
      theme = "light";
    }
  }
  document.documentElement.dataset.theme = theme;
})();`;

export function toggleTheme(): Theme {
  const root = document.documentElement;
  const next: Theme = root.dataset.theme === "dark" ? "light" : "dark";
  root.dataset.theme = next;
  try {
    window.localStorage.setItem(THEME_KEY, next);
  } catch (error) {
    console.error("Não foi possível salvar a preferência de tema.", error);
  }
  return next;
}
