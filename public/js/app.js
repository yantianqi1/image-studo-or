import { createTask, fetchModels, getTask } from "./api.js";
import { byId, collectPayload, defaultTaskBase, setMode, values } from "./form.js";
import { readImages, renderThumbs } from "./files.js";
import { clearTask, renderModels, renderTask, setRunState } from "./render.js";

let images = [];
let activeTaskId = "";
let pollTimer = 0;
let taskStartedAt = 0;

init();

function init() {
  bindTabs();
  bindModelSelect();
  bindImageInput();
  bindModelLoader();
  bindSubmit();
  setMode("txt2img");
}

function bindTabs() {
  document.querySelectorAll(".tab").forEach((tab) => {
    tab.addEventListener("click", () => setMode(tab.dataset.mode));
  });
}

function bindModelSelect() {
  byId("modelSelect").addEventListener("change", (event) => {
    byId("model").value = event.target.value;
  });
}

function bindImageInput() {
  byId("imageInput").addEventListener("change", async (event) => {
    try {
      images = await readImages(event.target);
      renderThumbs(byId("thumbStrip"), images);
    } catch (error) {
      setRunState(error.message, "error");
    }
  });
}

function bindModelLoader() {
  byId("loadModels").addEventListener("click", async () => {
    const button = byId("loadModels");
    button.disabled = true;
    setRunState("拉取中", "active");
    try {
      const taskApiBase = defaultTaskBase();
      const v = values();
      const models = await fetchModels(taskApiBase, v.apiBase, v.apiKey);
      renderModels(models);
      setRunState("已更新", "success");
    } catch (error) {
      setRunState(error.message, "error");
    } finally {
      button.disabled = false;
    }
  });
}

function bindSubmit() {
  byId("studioForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    byId("submitTask").disabled = true;
    clearTask();
    setRunState("提交中", "active");
    try {
      const taskApiBase = defaultTaskBase();
      const v = values();
      const payload = collectPayload(images);
      const task = await createTask(taskApiBase, payload);
      activeTaskId = task.task_id;
      taskStartedAt = Date.now();
      byId("taskId").textContent = task.task_id;
      byId("taskStatus").textContent = task.status;
      setRunState("运行中", "active");
      pollTask(taskApiBase);
    } catch (error) {
      setRunState(error.message, "error");
      byId("submitTask").disabled = false;
    }
  });
}

async function pollTask(taskApiBase) {
  window.clearTimeout(pollTimer);
  if (!activeTaskId) return;
  try {
    const task = await getTask(taskApiBase, activeTaskId);
    renderTask(task, taskApiBase);
    if (task.status === "success" || task.status === "failed" || task.status === "expired") {
      byId("submitTask").disabled = false;
      return;
    }
    pollTimer = window.setTimeout(() => pollTask(taskApiBase), nextDelay());
  } catch (error) {
    setRunState(error.message, "error");
    byId("submitTask").disabled = false;
  }
}

function nextDelay() {
  const seconds = (Date.now() - taskStartedAt) / 1000;
  if (seconds <= 60) return 2000;
  if (seconds <= 180) return 3000;
  return 5000;
}
