# Official Image Parameter Controls Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Make the frontend image parameters selectable using official OpenRouter/OpenAI-supported values where fields have finite options.

**Architecture:** Keep the existing static HTML form and payload collection unchanged. Replace free text controls with `select` for official enum-like image parameters, and add numeric selection hints for range/free integer fields without inventing unsupported limits.

**Tech Stack:** Static HTML/CSS/ES modules, Go static file server, agent-browser verification.

---

### Task 1: Convert Official Enum Fields

**Files:**
- Modify: `public/index.html`

**Steps:**
1. Replace `aspectRatio`, `imageSize`, `size`, `quality`, `background`, `outputFormat`, and `moderation` text inputs with `select`.
2. Keep current defaults selected.
3. Use OpenRouter/OpenAI documented values only for the current GPT Image 2 path.

### Task 2: Add Selectable Numeric Hints

**Files:**
- Modify: `public/index.html`

**Steps:**
1. Add `datalist` presets for `outputCompression`, `maxTokens`, and `n`.
2. Preserve numeric inputs so unsupported artificial caps are not introduced.
3. Keep `user` and `customConfig` freeform because official docs do not define enum values.

### Task 3: Verify Payload Compatibility

**Files:**
- Verify: `public/js/form.js`

**Steps:**
1. Confirm `values()` still reads `.value` from all controls.
2. Confirm `collectPayload()` still sends the same field names and numeric conversions.

### Task 4: Run Verification

**Commands:**
- `node --check public/js/app.js`
- `node --check public/js/form.js`
- `node --check public/js/render.js`
- `go test ./... -timeout=60s`
- `docker compose up -d --build`
- Browser-check the parameter controls and generated payload values.
