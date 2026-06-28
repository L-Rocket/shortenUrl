const API_BASE_KEY = "shortenurl.api.base";

const elements = {
  apiBase: document.getElementById("apiBase"),
  saveApiBase: document.getElementById("saveApiBase"),
  form: document.getElementById("shortenForm"),
  longUrl: document.getElementById("longUrl"),
  submitBtn: document.getElementById("submitBtn"),
  formMessage: document.getElementById("formMessage"),
  resultCard: document.getElementById("resultCard"),
  resultLongUrl: document.getElementById("resultLongUrl"),
  resultShortUrl: document.getElementById("resultShortUrl"),
  copyShortUrl: document.getElementById("copyShortUrl"),
  refreshBtn: document.getElementById("refreshBtn"),
  urlsTableBody: document.getElementById("urlsTableBody")
};

let latestShortUrl = "";

function getApiBase() {
  const saved = localStorage.getItem(API_BASE_KEY);
  return saved ? saved : "http://localhost:8080";
}

function setApiBase(value) {
  localStorage.setItem(API_BASE_KEY, normalizeBase(value));
}

function normalizeBase(value) {
  return value.trim().replace(/\/+$/, "");
}

function setMessage(text, isError = false) {
  elements.formMessage.textContent = text;
  elements.formMessage.classList.toggle("error", isError);
}

function renderRows(items) {
  elements.urlsTableBody.innerHTML = "";

  if (!items.length) {
    const tr = document.createElement("tr");
    const td = document.createElement("td");
    td.colSpan = 5;
    td.className = "empty";
    td.textContent = "No URL records yet.";
    tr.appendChild(td);
    elements.urlsTableBody.appendChild(tr);
    return;
  }

  for (const item of items) {
    const tr = document.createElement("tr");

    const codeTd = document.createElement("td");
    codeTd.textContent = item.shortCode || "-";

    const shortTd = document.createElement("td");
    const shortLink = document.createElement("a");
    shortLink.href = item.shortUrl;
    shortLink.target = "_blank";
    shortLink.rel = "noopener noreferrer";
    shortLink.textContent = item.shortUrl;
    shortTd.appendChild(shortLink);

    const longTd = document.createElement("td");
    const longLink = document.createElement("a");
    longLink.href = item.longUrl;
    longLink.target = "_blank";
    longLink.rel = "noopener noreferrer";
    longLink.textContent = item.longUrl;
    longTd.appendChild(longLink);

    const clicksTd = document.createElement("td");
    clicksTd.textContent = String(item.clickCount ?? 0);

    const createdTd = document.createElement("td");
    createdTd.textContent = item.createdAt ? new Date(item.createdAt).toLocaleString() : "-";

    tr.append(codeTd, shortTd, longTd, clicksTd, createdTd);
    elements.urlsTableBody.appendChild(tr);
  }
}

async function fetchUrls() {
  const base = normalizeBase(elements.apiBase.value);
  const response = await fetch(`${base}/api/v1/urls`);

  if (!response.ok) {
    throw new Error(`Failed to load URLs: ${response.status}`);
  }

  const payload = await response.json();
  return Array.isArray(payload.data) ? payload.data : [];
}

async function createUrl(longUrl) {
  const base = normalizeBase(elements.apiBase.value);
  const response = await fetch(`${base}/api/v1/urls`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ longUrl })
  });

  if (!response.ok) {
    const text = await response.text();
    throw new Error(`Create failed (${response.status}): ${text}`);
  }

  const payload = await response.json();
  return payload.data;
}

function updateResultCard(item) {
  latestShortUrl = item.shortUrl || "";
  elements.resultLongUrl.textContent = item.longUrl || "-";
  elements.resultShortUrl.textContent = item.shortUrl || "-";
  elements.resultShortUrl.href = item.shortUrl || "#";
  elements.resultCard.classList.remove("hidden");
}

async function refreshTable() {
  elements.refreshBtn.disabled = true;
  try {
    const items = await fetchUrls();
    renderRows(items);
  } catch (error) {
    renderRows([]);
    setMessage(error.message || "Failed to refresh.", true);
  } finally {
    elements.refreshBtn.disabled = false;
  }
}

function wireEvents() {
  elements.saveApiBase.addEventListener("click", async () => {
    const value = normalizeBase(elements.apiBase.value);
    if (!value) {
      setMessage("API Base URL is required.", true);
      return;
    }

    setApiBase(value);
    setMessage("API base URL saved.");
    await refreshTable();
  });

  elements.form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const longUrl = elements.longUrl.value.trim();
    if (!longUrl) {
      setMessage("Long URL is required.", true);
      return;
    }

    elements.submitBtn.disabled = true;
    setMessage("Creating short URL...");

    try {
      const item = await createUrl(longUrl);
      updateResultCard(item);
      elements.form.reset();
      setMessage("Short URL created.");
      await refreshTable();
    } catch (error) {
      setMessage(error.message || "Failed to create short URL.", true);
    } finally {
      elements.submitBtn.disabled = false;
    }
  });

  elements.refreshBtn.addEventListener("click", refreshTable);

  elements.copyShortUrl.addEventListener("click", async () => {
    if (!latestShortUrl) {
      setMessage("No short URL to copy yet.", true);
      return;
    }

    try {
      await navigator.clipboard.writeText(latestShortUrl);
      setMessage("Short URL copied to clipboard.");
    } catch {
      setMessage("Clipboard access blocked. Copy manually.", true);
    }
  });
}

function init() {
  elements.apiBase.value = getApiBase();
  wireEvents();
  refreshTable();
}

init();
