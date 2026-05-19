const fieldIds = {
  apiBase: "apiBase",
  apiKey: "apiKey",
  model: "model",
  mode: "mode",
  prompt: "prompt",
  aspectRatio: "aspectRatio",
  imageSize: "imageSize",
  size: "size",
  quality: "quality",
  background: "background",
  outputFormat: "outputFormat",
  outputCompression: "outputCompression",
  moderation: "moderation",
  maxTokens: "maxTokens",
  n: "n",
  user: "user",
  customConfig: "customConfig",
};

export function byId(id) {
  return document.getElementById(id);
}

export function values() {
  const result = {};
  for (const [key, id] of Object.entries(fieldIds)) {
    result[key] = byId(id).value.trim();
  }
  return result;
}

export function collectPayload(images) {
  const v = values();
  const imageConfig = {
    aspect_ratio: v.aspectRatio,
    image_size: v.imageSize,
    size: v.size,
    quality: v.quality,
    background: v.background,
    output_format: v.outputFormat,
    output_compression: Number(v.outputCompression),
    moderation: v.moderation,
    ...parseCustomConfig(v.customConfig),
  };
  return {
    apiBase: v.apiBase,
    apiKey: v.apiKey,
    model: v.model,
    mode: v.mode,
    prompt: v.prompt,
    n: Number(v.n || 1),
    max_tokens: Number(v.maxTokens || 12000),
    response_format: "url",
    image_config: imageConfig,
    images,
    user: v.user,
  };
}

export function setMode(mode) {
  byId("mode").value = mode;
  document.querySelectorAll(".tab").forEach((tab) => {
    tab.classList.toggle("active", tab.dataset.mode === mode);
  });
  byId("imageBand").classList.toggle("visible", mode !== "txt2img");
}

export function defaultTaskBase() {
  if (window.location.origin && window.location.origin.startsWith("http")) {
    return window.location.origin;
  }
  return "http://localhost:18080";
}

function parseCustomConfig(raw) {
  if (!raw) return {};
  const parsed = JSON.parse(raw);
  if (!parsed || Array.isArray(parsed) || typeof parsed !== "object") {
    throw new Error("自定义图片参数必须是 JSON 对象");
  }
  return parsed;
}
