(() => {
  try {
    const stored = localStorage.getItem("hanabi.theme");
    let preference =
      stored === "light" || stored === "dark" || stored === "system" ? stored : "system";
    if (preference === "system") {
      preference = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    }
    document.documentElement.setAttribute("data-bs-theme", preference);
  } catch {
    document.documentElement.setAttribute("data-bs-theme", "light");
  }
})();
