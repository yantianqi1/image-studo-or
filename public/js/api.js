export async function fetchModels(taskApiBase, apiBase, apiKey) {
  return postJSON(taskApiBase, "/api/models", { apiBase, apiKey });
}

export async function createTask(taskApiBase, payload) {
  return postJSON(taskApiBase, "/api/tasks", payload);
}

export async function getTask(taskApiBase, taskId) {
  const response = await fetch(joinURL(taskApiBase, `/api/tasks/${taskId}`));
  return parseResponse(response);
}

export function joinURL(base, path) {
  return `${base.replace(/\/+$/, "")}${path}`;
}

async function postJSON(taskApiBase, path, payload) {
  const response = await fetch(joinURL(taskApiBase, path), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  return parseResponse(response);
}

async function parseResponse(response) {
  const text = await response.text();
  const data = text ? JSON.parse(text) : {};
  if (!response.ok) {
    const message = data.error?.detail || data.error?.message || response.statusText;
    throw new Error(message);
  }
  return data;
}

