const api = "/api/v1";

const el = (id) => document.getElementById(id);
let allMajors = [];

async function createApplicant(fullName, phoneOrEmail) {
  const res = await fetch(`${api}/applicants`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ full_name: fullName, phone: phoneOrEmail }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Хато");
  return data.data;
}

async function startTest(applicantId) {
  const res = await fetch(`${api}/tests/start`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ applicant_id: applicantId }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Хато");
  return data.data;
}

function majorMatchesFilter(major, q) {
  if (!q) return true;
  const text = `${major.code || ""} ${major.title || ""} ${major.subgroup || ""}`.toLowerCase();
  return text.includes(q.toLowerCase());
}

function renderMajors(list) {
  const container = el("majorsList");
  const count = el("majorsCount");
  if (!container || !count) return;

  if (!list.length) {
    container.innerHTML = `<div class="muted">Ягон чиз ёфт нашуд.</div>`;
    count.textContent = "Ёфт шуд: 0";
    return;
  }

  count.textContent = `Ёфт шуд: ${list.length}`;
  container.innerHTML = list
    .map(
      (m) => `
        <article class="major-card">
          <div class="code">${m.code || "-"}</div>
          <div class="title">${m.title || "Бе ном"}</div>
          <div class="muted">${m.subgroup || "Бе зергурӯҳ"}</div>
        </article>
      `
    )
    .join("");
}

async function loadMajors() {
  const err = el("majorsError");
  const count = el("majorsCount");
  if (!err || !count) return;

  err.textContent = "";
  count.textContent = "Боргирӣ...";

  try {
    const res = await fetch(`${api}/majors`);
    const payload = await res.json();
    if (!res.ok) throw new Error(payload.error || "Боргирии ихтисосҳо муваффақ нашуд.");

    allMajors = Array.isArray(payload.data) ? payload.data.filter((m) => m && m.is_active !== false) : [];
    renderMajors(allMajors);
  } catch (e) {
    count.textContent = "Рӯйхат дастнорас аст";
    err.textContent = e.message;
  }
}

function setupMajorSearch() {
  const input = el("majorSearch");
  if (!input) return;

  input.addEventListener("input", () => {
    const q = input.value.trim();
    const filtered = allMajors.filter((m) => majorMatchesFilter(m, q));
    renderMajors(filtered);
  });
}

function setupStartButton() {
  const startBtn = el("startBtn");
  if (!startBtn) return;

  startBtn.addEventListener("click", async () => {
    const error = el("error");
    error.textContent = "";

    const first = el("firstName").value.trim();
    const last = el("lastName").value.trim();
    const contact = el("contact").value.trim();

    if (!first || !last || !contact) {
      error.textContent = "Ном, насаб ва тамосро пур кунед.";
      return;
    }

    const fullName = `${first} ${last}`.trim();
    startBtn.disabled = true;
    try {
      const applicant = await createApplicant(fullName, contact);
      const session = await startTest(applicant.id);
      localStorage.setItem("dtt_session_expires", session.expires_at);
      localStorage.setItem("dtt_applicant_id", String(applicant.id));
      window.location.href = `/test.html?session_id=${session.id}&applicant_id=${applicant.id}`;
    } catch (e) {
      error.textContent = e.message;
    } finally {
      startBtn.disabled = false;
    }
  });
}

function setupTimelineDetails() {
  const details = [
    "Пас аз бақайдгирӣ система профили инфиродӣ месозад ва маълумоти тамосро сабт мекунад. Ин маълумот барои пайгирии натиҷаҳо ва тавсияҳои минбаъда истифода мешавад.",
    "Тест аз 4 фан иборат аст: забони тоҷикӣ, математика, химия ва физика. Барои ҳар савол як ҷавоб интихоб мешавад ва вақт ба таври худкор ҳисоб мегардад.",
    "Баъди анҷом, система фоизи ҷавобҳои дурустро аз рӯи ҳар фан ҳисоб мекунад, профили дониш месозад ва нишондиҳандаҳоро нормализатсия мекунад.",
    "Натиҷаҳо бо маълумоти таърихии қабули солҳои гузашта муқоиса мешаванд. Баъдан Top 5 ихтисоси мувофиқ бо эҳтимоли дохилшавӣ пешниҳод мегардад.",
  ];

  const items = document.querySelectorAll(".timeline-item");
  if (!items.length) return;

  items.forEach((item, index) => {
    item.classList.add("timeline-clickable");
    item.setAttribute("tabindex", "0");
    item.setAttribute("role", "button");
    item.setAttribute("aria-expanded", "false");

    let detail = item.querySelector(".timeline-detail");
    if (!detail) {
      detail = document.createElement("div");
      detail.className = "timeline-detail";
      detail.textContent = details[index] || "Маълумоти иловагӣ дастрас нест.";
      item.appendChild(detail);
    }

    const toggle = () => {
      const isOpen = item.classList.toggle("open");
      item.setAttribute("aria-expanded", isOpen ? "true" : "false");
    };

    item.addEventListener("click", toggle);
    item.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        toggle();
      }
    });
  });
}

setupStartButton();
setupMajorSearch();
loadMajors();
setupTimelineDetails();
