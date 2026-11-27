const api = "/api/v1";

function getId() {
  const params = new URLSearchParams(window.location.search);
  return params.get("applicant_id");
}

function getSessionId() {
  const params = new URLSearchParams(window.location.search);
  return params.get("session_id");
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function modelSourceLabel(source) {
  switch ((source || "").trim()) {
    case "ml":
      return "ML (balho 2022-2024)";
    case "legacy_csv_engine":
      return "Муҳаррики CSV";
    case "legacy_store":
      return "Анбори пешина";
    default:
      return "Номаълум";
  }
}

function levelClass(percent) {
  if (percent >= 80) return "p-high";
  if (percent >= 60) return "p-mid";
  if (percent >= 40) return "p-low";
  return "p-bad";
}

function animateNumber(el, to, duration = 700, suffix = "%") {
  const start = performance.now();
  const target = Math.max(0, Math.round(Number(to) || 0));

  function step(now) {
    const p = Math.min(1, (now - start) / duration);
    const val = Math.round(target * p);
    el.textContent = `${val}${suffix}`;
    if (p < 1) requestAnimationFrame(step);
  }

  requestAnimationFrame(step);
}

function animateBar(barId, valueId, value, duration = 800) {
  const bar = document.getElementById(barId);
  const label = document.getElementById(valueId);
  const target = Math.max(0, Math.min(100, Number(value) || 0));
  const start = performance.now();

  function step(now) {
    const p = Math.min(1, (now - start) / duration);
    const cur = Math.round(target * p);
    bar.style.width = `${cur}%`;
    label.textContent = `${cur}%`;
    if (p < 1) requestAnimationFrame(step);
  }

  bar.style.width = "0%";
  label.textContent = "0%";
  requestAnimationFrame(step);
}

function drawRadar(values) {
  const canvas = document.getElementById("radar");
  if (!canvas) return;

  const ctx = canvas.getContext("2d");
  const w = canvas.width;
  const h = canvas.height;
  const cx = w / 2;
  const cy = h / 2 + 10;
  const r = Math.min(w, h) * 0.35;

  ctx.clearRect(0, 0, w, h);

  ctx.strokeStyle = "#cbd5e1";
  ctx.lineWidth = 1;
  for (let i = 1; i <= 5; i++) {
    const rr = (r * i) / 5;
    ctx.beginPath();
    for (let a = 0; a < 4; a++) {
      const angle = -Math.PI / 2 + (a * Math.PI * 2) / 4;
      const x = cx + rr * Math.cos(angle);
      const y = cy + rr * Math.sin(angle);
      if (a === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.closePath();
    ctx.stroke();
  }

  const labels = ["TJ", "Math", "Chem", "Phys"];
  ctx.fillStyle = "#64748b";
  ctx.font = "12px Inter, sans-serif";
  for (let a = 0; a < 4; a++) {
    const angle = -Math.PI / 2 + (a * Math.PI * 2) / 4;
    const x = cx + (r + 16) * Math.cos(angle);
    const y = cy + (r + 16) * Math.sin(angle);
    ctx.fillText(labels[a], x - 14, y + 4);
  }

  ctx.beginPath();
  values.forEach((v, a) => {
    const rr = r * (Math.max(0, Math.min(100, v)) / 100);
    const angle = -Math.PI / 2 + (a * Math.PI * 2) / 4;
    const x = cx + rr * Math.cos(angle);
    const y = cy + rr * Math.sin(angle);
    if (a === 0) ctx.moveTo(x, y);
    else ctx.lineTo(x, y);
  });
  ctx.closePath();
  ctx.fillStyle = "rgba(79, 70, 229, 0.25)";
  ctx.strokeStyle = "#4f46e5";
  ctx.lineWidth = 2;
  ctx.fill();
  ctx.stroke();
}

function topSubjects(out) {
  const arr = [
    { k: "Math", v: Number(out.math || 0) },
    { k: "Phys", v: Number(out.physics || 0) },
    { k: "Chem", v: Number(out.chemistry || 0) },
    { k: "TJ", v: Number(out.tajik || 0) },
  ];
  arr.sort((a, b) => b.v - a.v);
  return arr.slice(0, 2).map((x) => x.k);
}

function revealPhase(id) {
  const el = document.getElementById(id);
  if (!el) return;
  el.classList.add("show");
}

function startThinkingAnimation() {
  const textEl = document.getElementById("processingText");
  const dotsEl = document.getElementById("processingDots");
  const progressEl = document.getElementById("processingProgress");
  const percentEl = document.getElementById("processingPercent");

  const stages = [
    "Маълумоти тест ҷамъоварӣ мешавад",
    "Модели ИИ профилро таҳлил мекунад",
    "Холҳо бо маълумоти таърихӣ муқоиса мешаванд",
    "Рейтинги ихтисосҳо ҳисоб карда мешавад",
  ];

  let stage = 0;
  let dots = 0;
  let progress = 3;

  textEl.textContent = stages[stage];
  progressEl.style.width = `${progress}%`;
  percentEl.textContent = `${Math.round(progress)}%`;

  const stageTimer = setInterval(() => {
    stage = (stage + 1) % stages.length;
    textEl.textContent = stages[stage];
  }, 900);

  const dotsTimer = setInterval(() => {
    dots = (dots + 1) % 4;
    dotsEl.textContent = ".".repeat(dots || 1);
  }, 350);

  const progressTimer = setInterval(() => {
    if (progress < 92) {
      progress += Math.max(0.4, (100 - progress) * 0.03);
      progressEl.style.width = `${progress}%`;
      percentEl.textContent = `${Math.round(progress)}%`;
    }
  }, 120);

  return async () => {
    clearInterval(stageTimer);
    clearInterval(dotsTimer);
    clearInterval(progressTimer);

    const from = progress;
    const start = performance.now();
    const duration = 280;

    function finishStep(now) {
      const p = Math.min(1, (now - start) / duration);
      const cur = from + (100 - from) * p;
      progressEl.style.width = `${cur}%`;
      percentEl.textContent = `${Math.round(cur)}%`;
      if (p < 1) requestAnimationFrame(finishStep);
    }

    requestAnimationFrame(finishStep);
    await sleep(320);
  };
}

async function load() {
  const id = getId();
  const sessionId = getSessionId();
  const error = document.getElementById("error");

  if (!id) {
    error.textContent = "ID довталаб ёфт нашуд.";
    return;
  }

  try {
    const stopThinking = startThinkingAnimation();
    const startedAt = Date.now();

    const [recRes, ansResMaybe] = await Promise.all([
      fetch(`${api}/recommendations/${id}`),
      sessionId ? fetch(`${api}/tests/${sessionId}/answers`) : Promise.resolve(null),
    ]);

    const recData = await recRes.json();
    if (!recRes.ok) {
      error.textContent = recData.error || "Хато";
      return;
    }

    let ansData = { data: [] };
    if (ansResMaybe) {
      ansData = await ansResMaybe.json();
    }

    const minThinkingMs = 1800;
    const elapsed = Date.now() - startedAt;
    if (elapsed < minThinkingMs) {
      await sleep(minThinkingMs - elapsed);
    }

    await stopThinking();

    const out = recData.data;

    await sleep(150);
    document.getElementById("processingCard").style.display = "none";
    revealPhase("titlePhase");
    revealPhase("subtitlePhase");

    await sleep(250);
    revealPhase("kpiPhase");
    const overall = Math.round((Number(out.tajik || 0) + Number(out.math || 0) + Number(out.chemistry || 0) + Number(out.physics || 0)) / 4);
    animateNumber(document.getElementById("overall"), overall, 700, "%");
    document.getElementById("subgroup").textContent = out.subgroup || "Муайян нашуд";
    document.getElementById("modelSource").textContent = modelSourceLabel(out.model_source);

    await sleep(250);
    revealPhase("chartsPhase");
    animateBar("barTajik", "valTajik", out.tajik);
    animateBar("barMath", "valMath", out.math);
    animateBar("barChem", "valChem", out.chemistry);
    animateBar("barPhys", "valPhys", out.physics);
    drawRadar([out.tajik || 0, out.math || 0, out.chemistry || 0, out.physics || 0]);

    await sleep(300);
    revealPhase("recPhase");
    const rows = document.getElementById("rows");
    rows.innerHTML = "";
    const keySubs = topSubjects(out).join(", ");
    (out.recommendations || []).forEach((r, i) => {
      const p = Math.round((Number(r.final_score) || 0) * 100);
      const freeByYear = Array.isArray(r.free_by_year) ? r.free_by_year : [];
      const hasFreeByYear = freeByYear.length > 0;
      const freeRangeHtml = hasFreeByYear
        ? `
          <div class="muted" style="margin-top:6px;">Ройгон (сол ба сол):</div>
          ${freeByYear
            .map((yr) => {
              const y = Number(yr.year) || "-";
              const min = Math.round(Number(yr.min_score) || 0);
              const max = Math.round(Number(yr.max_score) || 0);
              return `<div class="muted" style="margin-top:4px;">${y}: min ${min} • max ${max}</div>`;
            })
            .join("")}
        `
        : Number(r.free_min_score) > 0 || Number(r.free_max_score) > 0
          ? `<div class="muted" style="margin-top:6px;">Ройгон: min ${Math.round(Number(r.free_min_score) || 0)} • max ${Math.round(Number(r.free_max_score) || 0)}</div>`
          : "";
      const card = document.createElement("div");
      card.className = "reco reco-enter";
      card.style.animationDelay = `${i * 130}ms`;
      card.innerHTML = `
        <div class="h">
          <div><strong>${i + 1}. ${r.major_title}</strong><div class="muted">${r.major_code}</div></div>
          <div class="badge ${levelClass(p)}">Мутобиқат: ${p}%</div>
        </div>
        <div class="muted" style="margin-top:8px;">Фанҳои калидӣ: ${keySubs}</div>
        <div class="muted" style="margin-top:6px;">Fit: ${Math.round((Number(r.fit_score) || 0) * 100)}% • Profile: ${Math.round((Number(r.profile_match) || 0) * 100)}%</div>
        ${freeRangeHtml}
        <div class="muted" style="margin-top:6px;">${r.reason || ""}</div>
      `;
      rows.appendChild(card);
    });

    await sleep(350);
    revealPhase("algoPhase");

    await sleep(250);
    revealPhase("answersPhase");
    const wrap = document.getElementById("answersList");
    wrap.innerHTML = "";
    const subMap = { 1: "TJ", 2: "Math", 3: "Chem", 4: "Phys" };

    (ansData.data || []).forEach((a, idx) => {
      const card = document.createElement("div");
      card.className = "answer";
      card.style.opacity = "0";
      card.style.transform = "translateY(8px)";
      const imageHtml = a.image_path ? `<img class="question-image" src="${a.image_path}" alt="img" />` : "";
      card.innerHTML = `
        <div class="muted">Савол ${idx + 1} • ${subMap[a.subject_id] || "Фан"}</div>
        <div style="margin-top:6px;"><strong>${a.text}</strong></div>
        ${imageHtml}
        <div class="opts">
          <div class="opt ${a.chosen_option === "A" ? "selected" : ""} ${a.chosen_option === "A" && a.is_correct ? "correct" : ""}">A. ${a.option_a}</div>
          <div class="opt ${a.chosen_option === "B" ? "selected" : ""} ${a.chosen_option === "B" && a.is_correct ? "correct" : ""}">B. ${a.option_b}</div>
          <div class="opt ${a.chosen_option === "C" ? "selected" : ""} ${a.chosen_option === "C" && a.is_correct ? "correct" : ""}">C. ${a.option_c}</div>
          <div class="opt ${a.chosen_option === "D" ? "selected" : ""} ${a.chosen_option === "D" && a.is_correct ? "correct" : ""}">D. ${a.option_d}</div>
        </div>
      `;
      wrap.appendChild(card);
      setTimeout(() => {
        card.style.transition = "all 0.3s ease";
        card.style.opacity = "1";
        card.style.transform = "translateY(0)";
      }, idx * 70);
    });
  } catch (e) {
    error.textContent = e.message || "Хато";
  }
}

load();
