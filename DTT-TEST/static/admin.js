const api = "/api/v1";

async function loadMajors() {
  const res = await fetch(`${api}/majors`);
  const data = await res.json();
  const tbody = document.getElementById("majors");
  tbody.innerHTML = "";
  if (!res.ok) return;
  (data.data || []).forEach((m) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `<td>${m.code}</td><td>${m.title}</td><td>${m.subgroup || ""}</td>`;
    tbody.appendChild(tr);
  });
}

document.getElementById("importBtn").addEventListener("click", async () => {
  const file = document.getElementById("file").files[0];
  const msg = document.getElementById("importMsg");
  msg.textContent = "";
  if (!file) {
    msg.textContent = "Файл интихоб нашудааст.";
    return;
  }
  const form = new FormData();
  form.append("file", file);
  const res = await fetch(`${api}/history/import`, { method: "POST", body: form });
  const data = await res.json();
  if (!res.ok) {
    msg.textContent = data.error || "Хато";
    return;
  }
  msg.textContent = `Ворид шуд: ${data.data.imported}`;
  await loadMajors();
});

document.getElementById("importQuestionsBtn").addEventListener("click", async () => {
  const file = document.getElementById("questionsFile").files[0];
  const subjectCode = document.getElementById("subjectCode").value;
  const msg = document.getElementById("questionsImportMsg");
  msg.textContent = "";

  if (!file) {
    msg.textContent = "Файли тест интихоб нашудааст.";
    return;
  }
  const form = new FormData();
  form.append("file", file);
  form.append("subject_code", subjectCode);

  const res = await fetch(`${api}/questions/import`, { method: "POST", body: form });
  const data = await res.json();
  if (!res.ok) {
    msg.textContent = data.error || "Хато";
    return;
  }
  msg.textContent = `Фан: ${data.data.subject_code}, саволҳои воридшуда: ${data.data.imported}`;
});

loadMajors();
