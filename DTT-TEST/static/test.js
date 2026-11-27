const api = "/api/v1";

const qs = new URLSearchParams(window.location.search);
const sessionId = qs.get("session_id");
const applicantId = qs.get("applicant_id");

const state = {
  questions: [],
  index: 0,
  selected: {},
  saved: {},
};

const el = (id) => document.getElementById(id);

function subjectTitle(id) {
  const map = {
    1: "Забони тоҷикӣ",
    2: "Математика",
    3: "Химия",
    4: "Физика",
  };
  return map[id] || "Фан";
}

function render() {
  const q = state.questions[state.index];
  if (!q) return;

  el("progressLabel").textContent = `Савол ${state.index + 1} аз ${state.questions.length}`;
  el("subjectLabel").textContent = subjectTitle(q.subject_id);
  el("progressFill").style.width = `${Math.round(((state.index + 1) / state.questions.length) * 100)}%`;
  el("qText").textContent = q.text;

  const img = el("qImage");
  if (q.image_path) {
    img.src = q.image_path;
    img.hidden = false;
  } else {
    img.hidden = true;
    img.removeAttribute("src");
  }

  const optionsWrap = el("options");
  optionsWrap.innerHTML = "";
  ["A", "B", "C", "D"].forEach((k) => {
    const text = q[`option_${k.toLowerCase()}`] || "";
    const row = document.createElement("div");
    row.className = `option ${state.selected[q.id] === k ? "selected" : ""}`;
    row.textContent = `${k}. ${text}`;
    row.addEventListener("click", async () => {
      el("error").textContent = "";
      state.selected[q.id] = k;
      render();
      try {
        await saveCurrentAnswer();
      } catch (e) {
        el("error").textContent = e.message;
      }
    });
    optionsWrap.appendChild(row);
  });

  el("prevBtn").disabled = state.index === 0;
  el("nextBtn").hidden = state.index === state.questions.length - 1;
  el("finishBtn").hidden = state.index !== state.questions.length - 1;
}

async function fetchQuestions() {
  const res = await fetch(`${api}/tests/${sessionId}/questions`);
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Хатои боркунии саволҳо");
  state.questions = data.data || [];
}

async function submitAnswer(questionId, option) {
  const res = await fetch(`${api}/tests/${sessionId}/answer`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ question_id: questionId, chosen_option: option }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Хатои сабти ҷавоб");
  return data.data;
}

async function saveCurrentAnswer() {
  const q = state.questions[state.index];
  if (!q) return;
  const option = state.selected[q.id];
  if (!option) throw new Error("Варианти ҷавобро интихоб кунед.");
  if (state.saved[q.id] === option) return;
  await submitAnswer(q.id, option);
  state.saved[q.id] = option;
}

async function finishTest() {
  const res = await fetch(`${api}/tests/${sessionId}/finish`, { method: "POST" });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Хатои анҷоми тест");
  return data.data;
}

function initTimer() {
  const raw = localStorage.getItem("dtt_session_expires");
  if (!raw) return;
  const target = new Date(raw).getTime();
  const tick = () => {
    const diff = Math.max(0, target - Date.now());
    const m = Math.floor(diff / 60000);
    const s = Math.floor((diff % 60000) / 1000);
    el("timer").textContent = `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
    if (diff === 0) {
      finishTest()
        .then(() => {
          window.location.href = `/result.html?applicant_id=${applicantId}&session_id=${sessionId}`;
        })
        .catch(() => {});
    }
  };
  tick();
  setInterval(tick, 1000);
}

el("prevBtn").addEventListener("click", () => {
  el("error").textContent = "";
  state.index = Math.max(0, state.index - 1);
  render();
});

el("nextBtn").addEventListener("click", async () => {
  el("error").textContent = "";
  try {
    await saveCurrentAnswer();
    state.index = Math.min(state.questions.length - 1, state.index + 1);
    render();
  } catch (e) {
    el("error").textContent = e.message;
  }
});

el("finishBtn").addEventListener("click", async () => {
  el("error").textContent = "";
  try {
    await saveCurrentAnswer();
    await finishTest();
    window.location.href = `/result.html?applicant_id=${applicantId}&session_id=${sessionId}`;
  } catch (e) {
    el("error").textContent = e.message;
  }
});

async function boot() {
  if (!sessionId) {
    el("error").textContent = "Сессия ёфт нашуд.";
    return;
  }
  try {
    await fetchQuestions();
    if (!state.questions.length) {
      el("error").textContent = "Саволҳо ёфт нашуданд.";
      return;
    }
    render();
    initTimer();
  } catch (e) {
    el("error").textContent = e.message;
  }
}

boot();
