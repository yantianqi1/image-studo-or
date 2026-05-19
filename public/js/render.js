import { joinURL } from "./api.js";
import { byId } from "./form.js";

export function setRunState(text, state = "idle") {
  const node = byId("runState");
  node.textContent = text;
  node.dataset.state = state;
}

export function renderModels(models) {
  const select = byId("modelSelect");
  select.innerHTML = "";
  for (const item of models.data || []) {
    const option = document.createElement("option");
    option.value = item.id;
    option.textContent = item.id;
    select.appendChild(option);
  }
  if (select.options.length > 0) {
    byId("model").value = select.value;
  }
}

export function renderTask(task, taskApiBase) {
  byId("taskId").textContent = task.task_id || "-";
  byId("taskStatus").textContent = statusText(task.status);
  byId("elapsed").textContent = `${Math.round((task.elapsed_ms || 0) / 1000)} 秒`;
  byId("inputTokens").textContent = task.usage?.input_tokens ?? 0;
  byId("outputTokens").textContent = task.usage?.output_tokens ?? 0;
  byId("totalTokens").textContent = task.usage?.total_tokens ?? 0;
  renderError(task.error);
  renderGallery(task.data || [], taskApiBase);
  if (task.status === "success") setRunState("完成", "success");
  if (task.status === "failed" || task.status === "expired") setRunState("失败", "error");
  if (task.status === "queued" || task.status === "processing") setRunState("运行中", "active");
}

export function clearTask() {
  byId("taskId").textContent = "-";
  byId("taskStatus").textContent = "-";
  byId("elapsed").textContent = "0 秒";
  byId("inputTokens").textContent = "0";
  byId("outputTokens").textContent = "0";
  byId("totalTokens").textContent = "0";
  renderError(null);
  renderGallery([], "");
}

function renderError(error) {
  const node = byId("errorBox");
  node.classList.toggle("visible", Boolean(error));
  node.textContent = error ? `${error.code}: ${error.detail || error.message}` : "";
}

function renderGallery(items, taskApiBase) {
  const gallery = byId("gallery");
  gallery.innerHTML = "";
  for (const item of items) {
    const image = document.createElement("img");
    image.src = joinURL(taskApiBase, item.url);
    image.alt = "";
    gallery.appendChild(image);
  }
}

function statusText(status) {
  const map = {
    queued: "排队中",
    processing: "生成中",
    success: "已完成",
    failed: "失败",
    expired: "已过期",
  };
  return map[status] || status || "-";
}
