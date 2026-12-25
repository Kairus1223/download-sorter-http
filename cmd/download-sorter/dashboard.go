package main

const dashboardHTML = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Download Sorter — статус</title>
  <style>
    :root { color-scheme: dark; font-family: system-ui, sans-serif; background: #101722; color: #e8eef7; }
    body { margin: 0; padding: 32px 18px; }
    main { max-width: 760px; margin: 0 auto; }
    header, section, .metric { background: #182231; border: 1px solid #29374a; border-radius: 14px; }
    header { padding: 22px 24px; margin-bottom: 16px; }
    h1 { margin: 0 0 8px; font-size: 1.55rem; }
    p, small { color: #9eacc0; }
    header p { margin: 0; }
    .state { display: inline-flex; align-items: center; gap: 8px; margin-top: 16px; font-size: .9rem; }
    .dot { width: 9px; height: 9px; border-radius: 50%; background: #7c8ba1; }
    .dot.active { background: #41d69a; box-shadow: 0 0 10px #41d69a88; }
    .metrics { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; margin-bottom: 16px; }
    .metric { padding: 16px 18px; }
    .metric span { display: block; color: #9eacc0; font-size: .85rem; }
    .metric strong { display: block; margin-top: 6px; font-size: 1.7rem; }
    section { padding: 20px 24px; }
    h2 { margin: 0 0 18px; font-size: 1.05rem; }
    .category { display: grid; grid-template-columns: 115px 1fr 34px; align-items: center; gap: 12px; margin: 14px 0; }
    .track { height: 10px; background: #29374a; border-radius: 99px; overflow: hidden; }
    .fill { height: 100%; width: 0; background: linear-gradient(90deg, #42d6a0, #48a9ff); border-radius: inherit; transition: width .35s ease; }
    .count { text-align: right; font-variant-numeric: tabular-nums; }
    .details { margin: 18px 0 0; font-size: .85rem; }
    #error { min-height: 1.2em; color: #ff9e9e; }
    footer { margin: 14px 4px; color: #7f8da2; font-size: .8rem; }
    a { color: #73bdff; }
    @media (max-width: 520px) {
      body { padding: 18px 12px; }
      .metrics { gap: 8px; }
      .metric { padding: 13px 10px; }
      .metric strong { font-size: 1.4rem; }
      section { padding: 18px 14px; }
      .category { grid-template-columns: 92px 1fr 28px; gap: 8px; }
    }
  </style>
</head>
<body>
  <main>
    <header>
      <h1>Download Sorter</h1>
      <p>Статистика сортировки файлов</p>
      <div class="state"><span id="state-dot" class="dot"></span><span id="state">Подключение…</span></div>
    </header>
    <div class="metrics">
      <div class="metric"><span>Перемещено</span><strong id="processed">—</strong></div>
      <div class="metric"><span>Запусков</span><strong id="runs">—</strong></div>
      <div class="metric"><span>Ошибок</span><strong id="errors">—</strong></div>
    </div>
    <section>
      <h2>Перемещения по категориям</h2>
      <div id="categories"></div>
      <p class="details">Последняя сортировка: <span id="last-run">—</span></p>
      <p id="error" role="status" aria-live="polite"></p>
    </section>
    <footer>Обновление каждые 5 секунд · <a href="/status">JSON API</a></footer>
  </main>
  <script>
    const categories = [
      ["Images", "Изображения"],
      ["Documents", "Документы"],
      ["Videos", "Видео"],
      ["Archives", "Архивы"]
    ];

    async function refresh() {
      try {
        const response = await fetch("/status", { cache: "no-store" });
        if (!response.ok) throw new Error("HTTP " + response.status);
        const data = await response.json();
        document.querySelector("#processed").textContent = data.processed;
        document.querySelector("#runs").textContent = data.runs;
        document.querySelector("#errors").textContent = data.errors;
        document.querySelector("#state").textContent = data.running ? "Сортировка выполняется" : "Ожидание следующего запуска";
        document.querySelector("#state-dot").classList.toggle("active", data.running);
        document.querySelector("#last-run").textContent = data.last_run_finished_at
          ? new Date(data.last_run_finished_at).toLocaleString()
          : "Ещё не запускалась";
        document.querySelector("#error").textContent = data.last_run_error || "";

        const counts = data.by_category || {};
        const max = Math.max(0, ...categories.map(([key]) => Number(counts[key]) || 0));
        const container = document.querySelector("#categories");
        container.replaceChildren();
        for (const [key, label] of categories) {
          const count = Number(counts[key]) || 0;
          const row = document.createElement("div");
          row.className = "category";
          const name = document.createElement("span");
          name.textContent = label;
          const track = document.createElement("div");
          track.className = "track";
          const fill = document.createElement("div");
          fill.className = "fill";
          fill.style.width = (max ? count / max * 100 : 0) + "%";
          track.append(fill);
          const value = document.createElement("span");
          value.className = "count";
          value.textContent = count;
          row.append(name, track, value);
          container.append(row);
        }
      } catch (error) {
        document.querySelector("#state").textContent = "Нет соединения с API";
        document.querySelector("#state-dot").classList.remove("active");
        document.querySelector("#error").textContent = error.message;
      }
    }

    refresh();
    setInterval(refresh, 5000);
  </script>
</body>
</html>
`
