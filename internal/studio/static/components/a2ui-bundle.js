// Bundle offline do protocolo A2UI v0.9 para o LegoLoop Studio.
// Zero dependencias externas, zero HTML bruto e zero estilos inline.

const SURFACE_ID_RE = /^[a-zA-Z0-9._:/-]{1,128}$/;
const HOSTILE_RE = /<\s*script\b|javascript:|\bon[a-z]+\s*=|<\s*iframe\b/i;

export const DEFAULT_CATALOG = Object.freeze([
  "Text",
  "Heading",
  "Button",
  "Panel",
  "Column",
  "Row",
  "List",
  "Tabs",
  "Modal",
  "Input",
  "TextField",
  "Textarea",
  "Select",
  "CheckBox",
  "MultipleChoice",
  "Badge",
  "Divider",
  "Form",
  "LegoDagGraph",
  "LegoProgressMeter",
  "LegoStopGatePanel",
  "LegoArtifactViewer",
  "LegoLogStream",
  "LegoSwarmBoard"
]);

const customRenderers = new Map();

export function registerComponent(kind, renderer) {
  if (typeof kind !== "string" || !kind.trim() || typeof renderer !== "function") {
    throw new Error("a2ui: registro de item invalido");
  }
  customRenderers.set(kind, renderer);
}

export function isSafeValue(value) {
  if (typeof value === "string") {
    return !HOSTILE_RE.test(value);
  }
  if (Array.isArray(value)) {
    return value.every(isSafeValue);
  }
  if (value && typeof value === "object") {
    return Object.entries(value).every(([k, v]) => isSafeValue(k) && isSafeValue(v));
  }
  return true;
}

export class MessageProcessor {
  constructor(allowedCatalog = DEFAULT_CATALOG) {
    this.allowed = new Set(allowedCatalog);
    this.surfaces = new Map();
    this.listeners = new Set();
  }

  allowComponent(kind) {
    if (typeof kind === "string" && kind.trim()) {
      this.allowed.add(kind);
    }
  }

  subscribe(listener) {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  _notify(eventType, surfaceId) {
    for (const fn of this.listeners) {
      fn({ eventType, surfaceId, surfaces: this.listSurfaces() });
    }
  }

  _validateEnvelope(env) {
    if (!env || typeof env !== "object") {
      throw new Error("a2ui: envelope invalido");
    }
    const sid = env.surface_id || env.surfaceId || "";
    if (!SURFACE_ID_RE.test(sid)) {
      throw new Error("a2ui: surface_id invalido");
    }
    const components = Array.isArray(env.components) ? env.components : [];
    for (const comp of components) {
      const kind = comp && comp.kind ? comp.kind : "";
      if (!this.allowed.has(kind) && !customRenderers.has(kind)) {
        throw new Error("a2ui: item fora do catalogo: " + kind);
      }
      if (!isSafeValue(comp.props || {})) {
        throw new Error("a2ui: payload hostil detectado");
      }
    }
    if (env.data_model && !isSafeValue(env.data_model)) {
      throw new Error("a2ui: data_model hostil detectado");
    }
    return sid;
  }

  process(envelope) {
    const surfaceId = this._validateEnvelope(envelope);
    const msgType = envelope.message_type || envelope.messageType || "";
    const parentId = envelope.parent_surface_id || envelope.parentSurfaceId || "";

    if (msgType === "deleteSurface") {
      this.surfaces.delete(surfaceId);
      this._notify(msgType, surfaceId);
      return null;
    }

    const existing = this.surfaces.get(surfaceId) || {
      surfaceId,
      parentId,
      sessionId: envelope.session_id || envelope.sessionId || "",
      protocolVersion: envelope.protocol_version || envelope.protocolVersion || "v0.9",
      components: [],
      dataModel: {},
      fallbackText: "",
      requiresAttention: false,
      updatedAt: Date.now()
    };

    if (parentId) {
      existing.parentId = parentId;
    }
    if (typeof envelope.fallback_text === "string" && envelope.fallback_text) {
      existing.fallbackText = envelope.fallback_text;
    }

    if (msgType === "createSurface") {
      existing.components = Array.isArray(envelope.components) ? envelope.components.slice() : [];
      existing.dataModel = Object.assign({}, envelope.data_model || {});
    } else if (msgType === "updateComponents") {
      existing.components = Array.isArray(envelope.components) ? envelope.components.slice() : existing.components;
    } else if (msgType === "updateDataModel") {
      existing.dataModel = Object.assign({}, existing.dataModel, envelope.data_model || {});
      if (Array.isArray(envelope.components) && envelope.components.length > 0) {
        existing.components = envelope.components.slice();
      }
    } else {
      throw new Error("a2ui: tipo de mensagem nao suportado: " + msgType);
    }

    existing.requiresAttention = Boolean(
      envelope.requires_attention ||
      existing.components.some((c) => c && c.kind === "LegoStopGatePanel")
    );
    existing.updatedAt = Date.now();
    this.surfaces.set(surfaceId, existing);
    this._notify(msgType, surfaceId);
    return existing;
  }

  getSurface(surfaceId) {
    return this.surfaces.get(surfaceId) || null;
  }

  listSurfaces() {
    return Array.from(this.surfaces.values());
  }

  getBreadcrumb(surfaceId) {
    const trail = [];
    const seen = new Set();
    let curr = this.surfaces.get(surfaceId);
    while (curr && !seen.has(curr.surfaceId)) {
      seen.add(curr.surfaceId);
      trail.unshift(curr.surfaceId);
      curr = curr.parentId ? this.surfaces.get(curr.parentId) : null;
    }
    return trail;
  }
}

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) {
    node.className = className;
  }
  if (text !== undefined && text !== null) {
    node.textContent = String(text);
  }
  return node;
}

export class A2UISurfaceRenderer {
  constructor(container, onAction) {
    this.container = container;
    this.onAction = typeof onAction === "function" ? onAction : () => {};
  }

  render(surface) {
    this.container.replaceChildren();
    if (!surface) {
      this.container.appendChild(el("p", "a2ui-empty", "Aguardando superficie A2UI da sessao."));
      return;
    }
    const section = el("section", "a2ui-surface");
    section.setAttribute("data-surface-id", surface.surfaceId);
    const header = el("header", "a2ui-surface__header");
    header.appendChild(el("h2", "a2ui-surface__title", surface.surfaceId));
    if (surface.requiresAttention) {
      header.appendChild(el("span", "pill a2ui-badge--attention", "Acao pendente"));
    }
    section.appendChild(header);

    const body = el("div", "a2ui-surface__body");
    const comps = Array.isArray(surface.components) ? surface.components : [];
    if (comps.length === 0 && surface.fallbackText) {
      body.appendChild(el("pre", "a2ui-fallback", surface.fallbackText));
    } else {
      for (const comp of comps) {
        body.appendChild(this._renderComponent(surface, comp));
      }
    }
    section.appendChild(body);
    this.container.appendChild(section);
  }

  _emit(surface, name, payload) {
    this.onAction({
      session_id: surface.sessionId,
      surface_id: surface.surfaceId,
      origin: "ui",
      name,
      payload: payload || {}
    });
  }

  _renderComponent(surface, comp) {
    const props = comp.props || {};
    if (customRenderers.has(comp.kind)) {
      return customRenderers.get(comp.kind)({
        surface,
        component: comp,
        props,
        dataModel: surface.dataModel,
        emitAction: (name, payload) => this._emit(surface, name, payload)
      });
    }
    switch (comp.kind) {
      case "Heading":
        return el("h3", "a2ui-heading", props.text || props.title || comp.id);
      case "Text":
        return renderFormattedText(props.text || props.value || "");
      case "Badge":
        return el("span", "pill a2ui-badge", props.label || props.text || "");
      case "Divider":
        return el("hr", "a2ui-divider");
      case "Button":
        return this._renderButton(surface, comp, props);
      case "Input":
      case "TextField":
      case "Textarea":
      case "Form":
        return this._renderFormControl(surface, comp, props);
      case "Select":
      case "MultipleChoice":
        return this._renderSelectControl(surface, comp, props);
      case "List":
        return this._renderList(props);
      case "LegoStopGatePanel":
        return this._renderStopGate(surface, comp, props);
      case "LegoProgressMeter":
        return this._renderProgress(props);
      case "LegoArtifactViewer":
        return this._renderArtifact(props);
      case "LegoLogStream":
        return this._renderLogStream(props);
      case "LegoDagGraph":
      case "LegoSwarmBoard":
      case "Panel":
      case "Column":
      case "Row":
      default:
        return this._renderpainel(comp, props);
    }
  }

  _lockActionButtons(clickedBtn) {
    if (!this.container) return;
    this.container.querySelectorAll(".a2ui-btn, .a2ui-submit, .lego-btn--approve, .lego-btn--customize, .lego-btn--cancel").forEach((b) => {
      b.disabled = true;
      b.setAttribute("aria-busy", "true");
    });
    if (clickedBtn) {
      clickedBtn.disabled = true;
      clickedBtn.setAttribute("aria-busy", "true");
      clickedBtn.classList.add("a2ui-btn--pending");
    }
  }

  _renderButton(surface, comp, props) {
    const btn = el("button", "btn btn--primary a2ui-btn", props.label || props.text || comp.id);
    btn.type = "button";
    btn.addEventListener("click", () => {
      if (btn.disabled) {
        return;
      }
      this._lockActionButtons(btn);
      const actionName = props.action || comp.id || "click";
      const payload = Object.assign({}, props.payload || { id: comp.id });
      const fields = this.container.querySelectorAll(".a2ui-textarea, .a2ui-input, .a2ui-select");
      fields.forEach((field, idx) => {
        if (field.name) {
          payload[field.name] = field.value;
        }
        if (idx === 0) {
          payload.answer = field.value;
          payload.text = field.value;
        }
      });
      this._emit(surface, actionName, payload);
    });
    return btn;
  }

  _renderFormControl(surface, comp, props) {
    const hasSubmitBtn = Array.isArray(surface.components) &&
      surface.components.some((c) => c && c.kind === "Button");
    const form = el("form", "a2ui-painel a2ui-form");
    const label = el("label", "a2ui-label", props.label || props.question || comp.id);
    const fieldName = props.name || comp.id || "answer";
    const field = comp.kind === "Input" ? el("input", "a2ui-input") : el("textarea", "a2ui-textarea");
    field.name = fieldName;
    if (props.placeholder) {
      field.setAttribute("placeholder", String(props.placeholder));
    }
    if (props.value !== undefined) {
      field.value = String(props.value);
    }
    form.append(label, field);
    if (!hasSubmitBtn) {
      const submit = el("button", "btn btn--primary a2ui-submit", props.submitLabel || "Enviar");
      submit.type = "submit";
      form.append(submit);
    }
    form.addEventListener("submit", (ev) => {
      ev.preventDefault();
      const submitBtn = form.querySelector(".a2ui-submit");
      if (submitBtn && submitBtn.disabled) {
        return;
      }
      this._lockActionButtons(submitBtn);
      this._emit(surface, props.action || "submit_answer", { [fieldName]: field.value, answer: field.value });
    });
    return form;
  }

  _renderSelectControl(surface, comp, props) {
    const form = el("form", "a2ui-painel a2ui-form");
    const label = el("label", "a2ui-label", props.label || props.question || comp.id);
    const fieldName = props.name || comp.id || "choice";
    const select = el("select", "a2ui-select");
    select.name = fieldName;
    const options = Array.isArray(props.options) ? props.options : [];
    for (const opt of options) {
      const val = typeof opt === "string" ? opt : String(opt.value ?? opt.label ?? "");
      const txt = typeof opt === "string" ? opt : String(opt.label ?? opt.value ?? "");
      const optionEl = el("option", "", txt);
      optionEl.value = val;
      if (props.value !== undefined && String(props.value) === val) {
        optionEl.selected = true;
      }
      select.appendChild(optionEl);
    }
    form.append(label, select);
    return form;
  }

  _renderList(props) {
    const ul = el("ul", "a2ui-list a2ui-rich-list");
    const items = Array.isArray(props.items) ? props.items : [];
    for (const item of items) {
      const li = el("li", "a2ui-list__item");
      appendInlineFormatted(li, typeof item === "string" ? item : JSON.stringify(item));
      ul.appendChild(li);
    }
    return ul;
  }

  _renderStopGate(surface, comp, props) {
    const painel = el("div", "a2ui-painel a2ui-stop-gate");
    painel.appendChild(el("h3", "a2ui-painel__title", props.title || "Stop-Gate"));
    if (props.summary) {
      painel.appendChild(renderFormattedText(props.summary));
    }
    const actions = el("div", "a2ui-actions");
    const choices = [
      { id: "1", label: "[1] Seguir", decision: "aprovar" },
      { id: "2", label: "[2] Personalizar", decision: "personalizar" },
      { id: "0", label: "[0] Cancelar", decision: "cancelar" }
    ];
    for (const ch of choices) {
      const btn = el("button", "btn a2ui-btn", ch.label);
      btn.type = "button";
      btn.addEventListener("click", () => {
        if (btn.disabled) {
          return;
        }
        this._lockActionButtons(btn);
        this._emit(surface, props.action || "stop_gate_decision", {
          gate_id: comp.id,
          choice: ch.id,
          decision: ch.decision
        });
      });
      actions.appendChild(btn);
    }
    painel.appendChild(actions);
    return painel;
  }

  _renderProgress(props) {
    const box = el("div", "a2ui-painel a2ui-progress");
    const raw = Number(props.percent ?? props.confidence ?? props.confianca ?? 0);
    const pct = Number.isFinite(raw) ? Math.max(0, Math.min(100, Math.round(raw))) : 0;
    const meta = Number(props.target ?? props.meta ?? 95);
    box.appendChild(el("div", "a2ui-progress__label", (props.label || ("Confianca (" + pct + "% de " + meta + "%)"))));
    const bar = el("progress", "a2ui-progress__bar");
    bar.max = 100;
    bar.value = pct;
    box.appendChild(bar);
    return box;
  }

  _renderArtifact(props) {
    const box = el("div", "a2ui-painel a2ui-artifact");
    box.appendChild(el("h4", "a2ui-painel__title", props.path || props.title || "Artefato"));
    box.appendChild(el("pre", "a2ui-code", props.content || ""));
    return box;
  }

  _renderLogStream(props) {
    const isExpanded = Boolean(props.expanded || props.variant === "waiting");
    const box = el("div", "a2ui-painel a2ui-logs lego-logs" + (isExpanded ? " lego-logs--expanded lego-logs--waiting" : ""));
    const lines = Array.isArray(props.lines) ? props.lines : [];
    const pre = el("pre", "a2ui-code lego-logs__output" + (isExpanded ? " lego-logs__output--expanded" : ""), lines.join("\n"));
    box.appendChild(pre);
    return box;
  }

  _renderpainel(comp, props) {
    const painel = el("div", "a2ui-painel");
    painel.setAttribute("data-kind", comp.kind);
    painel.appendChild(el("h4", "a2ui-painel__title", props.title || comp.kind));
    const bodyText = props.body || props.description || props.text;
    if (bodyText) {
      painel.appendChild(renderFormattedText(bodyText));
    }
    return painel;
  }
}

function appendInlineFormatted(parent, line) {
  const str = String(line || "");
  const tokenRe = /(\*\*[^*]+\*\*|`[^`]+`)/g;
  let last = 0;
  let m;
  while ((m = tokenRe.exec(str)) !== null) {
    if (m.index > last) {
      parent.appendChild(document.createTextNode(str.slice(last, m.index)));
    }
    const tok = m[0];
    if (tok.startsWith("**") && tok.endsWith("**")) {
      parent.appendChild(el("strong", "a2ui-rich-strong", tok.slice(2, -2)));
    } else if (tok.startsWith("`") && tok.endsWith("`")) {
      parent.appendChild(el("code", "a2ui-rich-code", tok.slice(1, -1)));
    }
    last = m.index + tok.length;
  }
  if (last < str.length) {
    parent.appendChild(document.createTextNode(str.slice(last)));
  }
}

export function renderFormattedText(rawText) {
  const wrap = el("div", "a2ui-rich");
  const lines = String(rawText || "").replace(/\r\n/g, "\n").split("\n");
  let listEl = null;
  let listKind = "";

  const flushList = () => {
    if (listEl) {
      wrap.appendChild(listEl);
      listEl = null;
      listKind = "";
    }
  };

  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line) {
      flushList();
      continue;
    }
    const bulletMatch = line.match(/^[-*•]\s+(.*)$/);
    const numMatch = line.match(/^\d+[.)]\s+(.*)$/);
    const headMatch = line.match(/^#{1,4}\s+(.*)$/);

    if (bulletMatch) {
      if (listKind !== "ul") {
        flushList();
        listEl = el("ul", "a2ui-rich-list");
        listKind = "ul";
      }
      const li = el("li", "a2ui-rich-list__item");
      appendInlineFormatted(li, bulletMatch[1]);
      listEl.appendChild(li);
    } else if (numMatch) {
      if (listKind !== "ol") {
        flushList();
        listEl = el("ol", "a2ui-rich-list a2ui-rich-list--ordered");
        listKind = "ol";
      }
      const li = el("li", "a2ui-rich-list__item");
      appendInlineFormatted(li, numMatch[1]);
      listEl.appendChild(li);
    } else if (headMatch) {
      flushList();
      const h = el("h5", "a2ui-rich-heading");
      appendInlineFormatted(h, headMatch[1]);
      wrap.appendChild(h);
    } else {
      flushList();
      const p = el("p", "a2ui-text a2ui-rich-p");
      appendInlineFormatted(p, line);
      wrap.appendChild(p);
    }
  }
  flushList();
  return wrap;
}
