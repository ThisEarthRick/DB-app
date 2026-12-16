'use strict';

const THEME_KEY = 'mcd-mld-theme';

// ---------- Geometry (mirrors internal/studio/geometry.go) ----------

const ENTITY_WIDTH = 264, ENTITY_HEADER = 46, ENTITY_ROW = 26, ENTITY_FOOTER = 10;
const ASSOC_WIDTH = 232, ASSOC_HEADER = 44, ASSOC_ROW = 24, ASSOC_FOOTER = 10;
const INHERIT_WIDTH = 136, INHERIT_HEIGHT = 78;
const NOTE_WIDTH = 248, NOTE_HEADER = 30, NOTE_LINE = 18, NOTE_PAD = 12, NOTE_CHARS_PER_LINE = 33;
const MIN_ZOOM = 0.25, MAX_ZOOM = 2.2;

function noteHeight(text) {
  const value = text.trim().length > 0 ? text : 'Commentaire';
  let lines = 0;
  for (const line of value.split('\n')) lines += Math.max(1, Math.ceil(line.length / NOTE_CHARS_PER_LINE));
  return NOTE_HEADER + Math.min(40, Math.max(1, lines)) * NOTE_LINE + NOTE_PAD * 2;
}

function nodeSize(node) {
  if (node.kind === 'entity') {
    return { width: ENTITY_WIDTH, height: ENTITY_HEADER + Math.max(1, node.attributes.length) * ENTITY_ROW + ENTITY_FOOTER };
  }
  if (node.kind === 'association') {
    return { width: ASSOC_WIDTH, height: ASSOC_HEADER + Math.max(1, node.attributes.length) * ASSOC_ROW + ASSOC_FOOTER };
  }
  if (node.kind === 'note') return { width: NOTE_WIDTH, height: noteHeight(node.text) };
  return { width: INHERIT_WIDTH, height: INHERIT_HEIGHT };
}

function rectOf(node) {
  const s = nodeSize(node);
  return { x: node.x, y: node.y, width: s.width, height: s.height };
}

function centerOf(r) {
  return { x: r.x + r.width / 2, y: r.y + r.height / 2 };
}

function edgePoint(rect, target) {
  const c = centerOf(rect);
  const dx = target.x - c.x, dy = target.y - c.y;
  if (dx === 0 && dy === 0) return c;
  const tx = dx !== 0 ? rect.width / 2 / Math.abs(dx) : Number.POSITIVE_INFINITY;
  const ty = dy !== 0 ? rect.height / 2 / Math.abs(dy) : Number.POSITIVE_INFINITY;
  const t = Math.min(tx, ty);
  return { x: c.x + dx * t, y: c.y + dy * t };
}

function boundingRect(nodes) {
  if (nodes.length === 0) return null;
  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
  for (const node of nodes) {
    const r = rectOf(node);
    minX = Math.min(minX, r.x);
    minY = Math.min(minY, r.y);
    maxX = Math.max(maxX, r.x + r.width);
    maxY = Math.max(maxY, r.y + r.height);
  }
  return { x: minX, y: minY, width: maxX - minX, height: maxY - minY };
}

function allNodes(schema) {
  return [...schema.entities, ...schema.associations, ...schema.inheritances, ...schema.notes];
}

function findNode(id) {
  return allNodes(state.schema).find((node) => node.id === id) || null;
}

function clampZoom(value) {
  return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, value));
}

function cleanIdentifier(raw, fallback = 'element') {
  const s = String(raw ?? '')
    .trim()
    .replace(/\s+/g, '_')
    .replace(/[^\p{L}\p{N}_]/gu, '_')
    .replace(/_+/g, '_')
    .replace(/^_+|_+$/g, '');
  return s.length > 0 ? s : fallback;
}

// ---------- App state ----------

let state = { schema: null, selectedId: '', canUndo: false, canRedo: false };
let meta = { attributeTypes: [], cardinalities: [], dialects: [] };
let tab = 'mcd';
let theme = readTheme();
let linkMode = null;
let view = { x: 48, y: 48, zoom: 1 };
let fitKey = 0;
let visitedFitKey = -1;
let lastSelection = null;
let noteHistory = true;
let sqlDialect = 'postgres';
let lastSql = '';
let workspaceToken = 0;
let noticeTimer = null;

function readTheme() {
  try {
    const stored = localStorage.getItem(THEME_KEY);
    if (stored === 'light' || stored === 'dark') return stored;
  } catch (e) {}
  return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function applyTheme() {
  document.documentElement.dataset.theme = theme;
  try {
    localStorage.setItem(THEME_KEY, theme);
  } catch (e) {}
}

function esc(value) {
  return String(value ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

function typeLabelFor(type, size) {
  const option = meta.attributeTypes.find((t) => t.value === type);
  const base = option ? option.label : type;
  return size ? `${base} ${size}` : base;
}

function showNotice(message, duration = 2800) {
  const toast = document.getElementById('toast');
  if (!toast) return;
  toast.textContent = message;
  toast.className = 'toast';
  if (noticeTimer) clearTimeout(noticeTimer);
  noticeTimer = setTimeout(() => {
    toast.textContent = '';
    toast.className = '';
  }, duration);
}

// ---------- API ----------

let actionQueue = Promise.resolve();

async function postAction(action, options = {}) {
  const run = async () => {
    const payload = { ...action };
    if (payload.selectedId === undefined) payload.selectedId = state.selectedId;
    const response = await fetch('/api/action', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!response.ok) throw new Error('action failed');
    return response.json();
  };
  const task = actionQueue.then(run, run);
  actionQueue = task.catch(() => {});
  const result = await task;
  if (!options.silent) {
    const previousSelected = state.selectedId;
    state = result;
    if (state.selectedId !== previousSelected) noteHistory = true;
    render();
  }
  return result;
}

function dispatch(action) {
  return postAction(action).catch(() => showNotice('Action impossible : le serveur ne répond pas.'));
}

function selectNode(id) {
  if (state.selectedId === id) return;
  state.selectedId = id;
  noteHistory = true;
  lastSelection = null;
  renderCanvas();
  renderInspector();
}

// ---------- Top bar ----------

function renderTopbar() {
  const container = document.getElementById('topbar');
  if (!container) return;
  const schema = state.schema;
  const entityCount = schema.entities.length;
  const associationCount = schema.associations.length;
  const canLink = entityCount >= 2;

  let html = `
    <header class="topbar">
      <div class="brand">
        <div class="logo" aria-hidden="true">M</div>
        <div class="brand-text">
          <span class="brand-title">MCD/MLD Studio</span>
          <input class="input schema-name" data-fk="schema-name" data-orig="${esc(schema.name)}" aria-label="Nom du schéma"
            value="${esc(schema.name)}" placeholder="Nom du schéma" />
        </div>
      </div>
      <nav class="tabs" aria-label="Vues">
        <button type="button" class="tab ${tab === 'mcd' ? 'active' : ''}" data-tab="mcd">MCD</button>
        <button type="button" class="tab ${tab === 'mld' ? 'active' : ''}" data-tab="mld">MLD</button>
        <button type="button" class="tab ${tab === 'sql' ? 'active' : ''}" data-tab="sql">Script SQL</button>
      </nav>
      <div class="topbar-actions">
        <button type="button" class="btn ghost" data-act="sample" title="Charger un modèle d'exemple">Exemple</button>
        <button type="button" class="btn ghost" data-act="new" title="Nouveau schéma vide">Nouveau</button>
        <button type="button" class="btn ghost" data-act="import" title="Importer un schéma (.loo, .json) ou un script SQL (.sql)">Importer</button>
        <button type="button" class="btn ghost" data-act="export" title="Exporter le schéma (.loo)">Exporter</button>
        <button type="button" class="btn ghost" data-act="quit" title="Arrêter le serveur local">Quitter</button>
        <button type="button" class="btn icon theme-toggle" data-act="theme"
          title="${theme === 'dark' ? 'Passer en mode clair' : 'Passer en mode sombre'}"
          aria-label="${theme === 'dark' ? 'Mode clair' : 'Mode sombre'}">${theme === 'dark' ? '☀' : '☾'}</button>
      </div>
    </header>`;

  if (tab === 'mcd') {
    const assocActive = linkMode !== null;
    const assocTitle = !canLink
      ? 'Ajoutez au moins deux entités'
      : assocActive
        ? 'Choisissez deux entités sur le plan, ou annulez'
        : 'Cliquez sur deux entités pour les relier';
    html += `
      <div class="toolstrip">
        <div class="toolstrip-group">
          <button type="button" class="btn primary" data-act="add_entity"><span class="btn-plus">+</span> Entité</button>
          <button type="button" class="btn ${assocActive ? 'accent' : ''}" data-act="association" ${canLink ? '' : 'disabled'}
            aria-pressed="${assocActive}" title="${esc(assocTitle)}"><span class="btn-plus">+</span> Association</button>
          <button type="button" class="btn" data-act="add_inheritance" ${canLink ? '' : 'disabled'}
            title="${canLink ? 'Spécialiser une entité' : 'Ajoutez au moins deux entités'}"><span class="btn-plus">+</span> Héritage</button>
          <button type="button" class="btn" data-act="add_note" title="Ajouter un commentaire sur le plan"><span class="btn-plus">+</span> Commentaire</button>
        </div>
        <div class="toolstrip-group">
          <button type="button" class="btn accent" data-act="auto_layout" title="Ranger automatiquement le diagramme">Disposition auto</button>
          <button type="button" class="btn ghost" data-act="undo" ${state.canUndo ? '' : 'disabled'} title="Annuler (Ctrl+Z)">↶</button>
          <button type="button" class="btn ghost" data-act="redo" ${state.canRedo ? '' : 'disabled'} title="Rétablir (Ctrl+Y)">↷</button>
        </div>
        <div class="toolstrip-info">
          ${entityCount} entité${entityCount > 1 ? 's' : ''} · ${associationCount} association${associationCount > 1 ? 's' : ''}${schema.inheritances.length > 0 ? ` · ${schema.inheritances.length} héritage${schema.inheritances.length > 1 ? 's' : ''}` : ''}${schema.notes.length > 0 ? ` · ${schema.notes.length} commentaire${schema.notes.length > 1 ? 's' : ''}` : ''}
        </div>
      </div>`;
  }

  container.innerHTML = html;

  const nameInput = container.querySelector('[data-fk="schema-name"]');
  if (nameInput) bindTextCommit(nameInput, (name) => dispatch({ type: 'set_schema_name', name }));

  container.querySelectorAll('[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      tab = btn.dataset.tab;
      if (tab !== 'mcd') linkMode = null;
      render();
    });
  });

  container.querySelectorAll('[data-act]').forEach((btn) => {
    btn.addEventListener('click', () => handleTopbarAction(btn.dataset.act));
  });
}

function handleTopbarAction(act) {
  switch (act) {
    case 'sample':
      if (!confirmReplace("Charger le modèle d'exemple ? Le schéma actuel sera remplacé.")) return;
      fetch('/api/sample', { method: 'POST' })
        .then((r) => r.json())
        .then((next) => {
          const previousSelected = state.selectedId;
          state = next;
          if (state.selectedId !== previousSelected) noteHistory = true;
          tab = 'mcd';
          fitKey++;
          render();
        })
        .catch(() => showNotice("Impossible de charger l'exemple."));
      break;
    case 'new':
      if (!confirmReplace('Créer un nouveau schéma ? Le schéma actuel sera remplacé.')) return;
      tab = 'mcd';
      fitKey++;
      dispatch({ type: 'new_schema' });
      break;
    case 'import': {
      const input = document.getElementById('fileInput');
      if (input) {
        input.value = '';
        input.click();
      }
      break;
    }
    case 'export': {
      const base = (state.schema.name || 'schema').trim().replace(/\s+/g, '-').toLowerCase() || 'schema';
      downloadBlob(`${base}.loo`, JSON.stringify(state.schema, null, 2), 'application/json');
      showNotice('Schéma exporté (.loo).');
      break;
    }
    case 'quit': {
      const stop = async () => {
        try {
          await actionQueue.catch(() => {});
          const response = await fetch('/api/shutdown', { method: 'POST' });
          if (!response.ok) throw new Error('shutdown failed');
          showNotice('Serveur local arrêté. Vous pouvez fermer cet onglet.', 8000);
          document.querySelectorAll('[data-act="quit"]').forEach((btn) => {
            btn.textContent = 'Arrêté';
            btn.disabled = true;
          });
        } catch (e) {
          showNotice("Impossible d'arrêter le serveur local.");
        }
      };
      stop();
      break;
    }
    case 'theme':
      theme = theme === 'dark' ? 'light' : 'dark';
      applyTheme();
      renderTopbar();
      break;
    case 'add_entity':
      dispatch({ type: 'add_entity' });
      break;
    case 'association':
      linkMode = linkMode ? null : { firstId: null };
      renderCanvas();
      renderTopbar();
      break;
    case 'add_inheritance':
      dispatch({ type: 'add_inheritance' });
      break;
    case 'add_note':
      dispatch({ type: 'add_note' });
      break;
    case 'auto_layout':
      fitKey++;
      dispatch({ type: 'auto_layout' });
      break;
    case 'undo':
      dispatch({ type: 'undo' });
      break;
    case 'redo':
      dispatch({ type: 'redo' });
      break;
  }
}

function confirmReplace(message) {
  if (state.schema.entities.length === 0) return true;
  return window.confirm(message);
}

function downloadBlob(filename, content, mime) {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1500);
}

// ---------- Workspace ----------

function render() {
  const active = document.activeElement;
  const focusKey = active && active.dataset ? active.dataset.fk : null;
  const selStart = active && 'selectionStart' in active ? active.selectionStart : null;
  const selEnd = active && 'selectionEnd' in active ? active.selectionEnd : null;

  applyTheme();
  renderTopbar();
  renderWorkspace();

  if (focusKey) {
    const el = Array.from(document.querySelectorAll('[data-fk]')).find((item) => item.dataset.fk === focusKey);
    if (el) {
      el.focus();
      if (selStart !== null && typeof el.setSelectionRange === 'function') {
        try {
          el.setSelectionRange(selStart, selEnd);
        } catch (e) {}
      }
    }
  }
}

function renderWorkspace() {
  const ws = document.getElementById('workspace');
  if (!ws) return;
  const token = ++workspaceToken;

  if (tab === 'mcd') {
    ws.innerHTML = `<div class="viewport" id="viewport"></div><aside class="inspector" id="inspector"></aside>`;
    renderCanvas();
    renderInspector();
    return;
  }

  if (tab === 'mld') {
    ws.innerHTML = `<div class="panel-view" id="panel"></div>`;
    fetch('/api/mld')
      .then((r) => r.json())
      .then((mld) => {
        if (token !== workspaceToken || tab !== 'mld') return;
        renderMldPanel(mld);
      })
      .catch(() => {
        if (token === workspaceToken) showNotice('Impossible de charger le MLD.');
      });
    return;
  }

  ws.innerHTML = `<div class="panel-view" id="panel"></div>`;
  fetch(`/api/sql?dialect=${encodeURIComponent(sqlDialect)}`)
    .then((r) => r.json())
    .then((data) => {
      if (token !== workspaceToken || tab !== 'sql') return;
      lastSql = data.sql || '';
      renderSqlPanel();
    })
    .catch(() => {
      if (token === workspaceToken) showNotice('Impossible de générer le script SQL.');
    });
}

// ---------- Diagram canvas ----------

function applyViewTransform() {
  const viewport = document.getElementById('viewport');
  if (!viewport) return;
  const world = viewport.querySelector('.world');
  if (world) world.style.transform = `translate(${view.x}px, ${view.y}px) scale(${view.zoom})`;
  const label = viewport.querySelector('.zoom-label');
  if (label) label.textContent = `${Math.round(view.zoom * 100)}%`;
}

function zoomAtCenter(factor) {
  const viewport = document.getElementById('viewport');
  if (!viewport) return;
  const px = viewport.clientWidth / 2;
  const py = viewport.clientHeight / 2;
  const zoom = clampZoom(view.zoom * factor);
  const ratio = zoom / view.zoom;
  view = { zoom, x: px - (px - view.x) * ratio, y: py - (py - view.y) * ratio };
  applyViewTransform();
}

function fitCanvas() {
  const viewport = document.getElementById('viewport');
  if (!viewport) return;
  const nodes = allNodes(state.schema);
  if (nodes.length === 0) {
    view = { x: 48, y: 48, zoom: 1 };
    renderCanvas();
    return;
  }
  const box = boundingRect(nodes);
  const padding = 56;
  const width = viewport.clientWidth;
  const height = viewport.clientHeight;
  const zoom = clampZoom(Math.min(1.1, (width - padding * 2) / Math.max(box.width, 1), (height - padding * 2) / Math.max(box.height, 1)));
  view = {
    zoom,
    x: (width - box.width * zoom) / 2 - box.x * zoom,
    y: (height - box.height * zoom) / 2 - box.y * zoom,
  };
  applyViewTransform();
}

function ensureVisible(viewport, node) {
  if (!node) return;
  const size = nodeSize(node);
  const margin = 48;
  const left = node.x * view.zoom + view.x;
  const top = node.y * view.zoom + view.y;
  const right = left + size.width * view.zoom;
  const bottom = top + size.height * view.zoom;
  let dx = 0, dy = 0;
  if (left < margin) dx = margin - left;
  else if (right > viewport.clientWidth - margin) dx = viewport.clientWidth - margin - right;
  if (top < margin) dy = margin - top;
  else if (bottom > viewport.clientHeight - margin) dy = viewport.clientHeight - margin - bottom;
  if (dx !== 0 || dy !== 0) {
    view = { ...view, x: view.x + dx, y: view.y + dy };
    applyViewTransform();
  }
}

function buildLinksSvg() {
  const schema = state.schema;
  const entityById = new Map(schema.entities.map((e) => [e.id, e]));
  let svg = '';
  for (const association of schema.associations) {
    const associationRect = rectOf(association);
    const associationCenter = centerOf(associationRect);
    const isSelected = state.selectedId === association.id;
    for (let index = 0; index < association.links.length; index++) {
      const link = association.links[index];
      const entity = entityById.get(link.entityId);
      if (!entity) continue;
      const entityRect = rectOf(entity);
      const entityCenter = centerOf(entityRect);
      let from = edgePoint(entityRect, associationCenter);
      let to = edgePoint(associationRect, entityCenter);
      const sameEntity = association.links
        .map((item, i) => (item.entityId === link.entityId ? i : -1))
        .filter((i) => i >= 0);
      if (sameEntity.length > 1) {
        const rank = sameEntity.indexOf(index);
        const offset = (rank - (sameEntity.length - 1) / 2) * 18;
        const ox = to.x - from.x, oy = to.y - from.y;
        const baseLength = Math.hypot(ox, oy) || 1;
        const shiftX = (-oy / baseLength) * offset;
        const shiftY = (ox / baseLength) * offset;
        from = { x: from.x + shiftX, y: from.y + shiftY };
        to = { x: to.x + shiftX, y: to.y + shiftY };
      }
      const dx = to.x - from.x, dy = to.y - from.y;
      const length = Math.hypot(dx, dy) || 1;
      const labelX = from.x + (dx / length) * 34;
      const labelY = from.y + (dy / length) * 34;
      svg += `<line x1="${from.x}" y1="${from.y}" x2="${to.x}" y2="${to.y}" class="${isSelected ? 'link selected' : 'link'}" />`;
      svg += `<text x="${labelX}" y="${labelY}" text-anchor="middle" dominant-baseline="middle" class="${isSelected ? 'link-cardinality selected' : 'link-cardinality'}">${esc(link.cardinality)}</text>`;
    }
  }
  for (const inheritance of schema.inheritances) {
    const inheritanceRect = rectOf(inheritance);
    const center = centerOf(inheritanceRect);
    const isSelected = state.selectedId === inheritance.id;
    const cls = isSelected ? 'link selected' : 'link';
    const parent = entityById.get(inheritance.parentId);
    if (parent) {
      const parentRect = rectOf(parent);
      const from = edgePoint(parentRect, center);
      const to = edgePoint(inheritanceRect, centerOf(parentRect));
      svg += `<line x1="${from.x}" y1="${from.y}" x2="${to.x}" y2="${to.y}" class="${cls}" />`;
    }
    for (const childId of inheritance.childIds) {
      const child = entityById.get(childId);
      if (!child) continue;
      const childRect = rectOf(child);
      const from = edgePoint(inheritanceRect, centerOf(childRect));
      const to = edgePoint(childRect, center);
      svg += `<line x1="${from.x}" y1="${from.y}" x2="${to.x}" y2="${to.y}" class="${cls}" />`;
    }
  }
  return svg;
}

function attrRowsHtml(attributes, emptyLabel, associationMode) {
  if (attributes.length === 0) return `<div class="attr-row muted">${esc(emptyLabel)}</div>`;
  return attributes
    .map((attribute) => {
      const label = typeLabelFor(attribute.type, attribute.size);
      if (associationMode) {
        return `<div class="attr-row"><span class="attr-name" title="${esc(label)}">${esc(attribute.name || '—')}</span><span class="attr-meta"><span class="attr-type">${esc(label)}</span></span></div>`;
      }
      return `<div class="attr-row"><span class="attr-name ${attribute.primary ? 'pk' : ''}" title="${esc(label)}">${attribute.primary ? '<span class="key-dot" aria-hidden="true"></span>' : ''}${esc(attribute.name || '—')}</span><span class="attr-meta">${attribute.nullable ? '<span class="tag nullable">NULL</span>' : ''}${attribute.unique ? '<span class="tag unique">U</span>' : ''}<span class="attr-type">${esc(label)}</span></span></div>`;
    })
    .join('');
}

function cardStyle(node) {
  const size = nodeSize(node);
  return `left:${node.x}px;top:${node.y}px;width:${size.width}px;height:${size.height}px`;
}

function renderCanvas() {
  const viewport = document.getElementById('viewport');
  if (!viewport) return;
  const schema = state.schema;

  let cards = '';
  for (const association of schema.associations) {
    cards += `<div class="card association ${state.selectedId === association.id ? 'selected' : ''}" data-node-id="${esc(association.id)}" data-node-kind="association" style="${cardStyle(association)}">
      <div class="card-head assoc-head"><span class="card-glyph" aria-hidden="true">◇</span><span class="card-name" title="${esc(association.name)}">${esc(association.name || 'Sans nom')}</span></div>
      <div class="card-body">${attrRowsHtml(association.attributes, 'Association', true)}</div>
    </div>`;
  }
  for (const inheritance of schema.inheritances) {
    cards += `<div class="card inheritance ${state.selectedId === inheritance.id ? 'selected' : ''}" data-node-id="${esc(inheritance.id)}" data-node-kind="inheritance" style="${cardStyle(inheritance)}">
      <div class="card-head inherit-head"><span class="card-glyph" aria-hidden="true">△</span><span class="card-name" title="${esc(inheritance.alias || 'Héritage')}">${esc(inheritance.alias || 'Héritage')}</span></div>
      <div class="inherit-badges"><span class="tag ${inheritance.total ? 'total' : ''}">${inheritance.total ? 'Total' : 'Partiel'}</span><span class="tag ${inheritance.exclusive ? 'total' : ''}">${inheritance.exclusive ? 'Exclusif' : 'Non exclusif'}</span></div>
    </div>`;
  }
  for (const note of schema.notes) {
    const hasText = note.text.trim().length > 0;
    cards += `<div class="card note ${state.selectedId === note.id ? 'selected' : ''}" data-node-id="${esc(note.id)}" data-node-kind="note" style="${cardStyle(note)}">
      <div class="card-head note-head"><span class="card-glyph" aria-hidden="true">✎</span><span class="card-name">Commentaire</span></div>
      <div class="note-body">${hasText ? esc(note.text) : '<span class="note-placeholder">Écrivez votre commentaire dans le panneau Propriétés.</span>'}</div>
    </div>`;
  }
  for (const entity of schema.entities) {
    const isFirst = linkMode && linkMode.firstId === entity.id;
    cards += `<div class="card entity ${state.selectedId === entity.id ? 'selected' : ''} ${isFirst ? 'link-first' : ''}" data-node-id="${esc(entity.id)}" data-node-kind="entity" style="${cardStyle(entity)}">
      <div class="card-head entity-head"><span class="card-glyph" aria-hidden="true">▭</span><span class="card-name" title="${esc(entity.name)}">${esc(entity.name || 'Sans nom')}</span>${isFirst ? '<span class="link-badge">1</span>' : ''}</div>
      <div class="card-body">${attrRowsHtml(entity.attributes, 'Aucun attribut', false)}</div>
    </div>`;
  }

  const banner = linkMode
    ? `<div class="link-banner" role="status"><span class="link-banner-dot" aria-hidden="true"></span>
        <span>${linkMode.firstId ? 'Cliquez sur la deuxième entité.' : 'Cliquez sur la première entité à relier.'}</span>
        <button type="button" class="link-banner-cancel" data-cancel-link>Annuler</button></div>`
    : '';

  const empty = schema.entities.length === 0 && schema.associations.length === 0 && schema.notes.length === 0
    ? `<div class="canvas-empty"><h2>Commencez votre modèle</h2><p>Ajoutez une entité avec le bouton « Entité », puis reliez vos entités avec une association.</p></div>`
    : '';

  viewport.className = `viewport ${linkMode ? 'linking' : ''}`;
  viewport.innerHTML = `
    ${banner}
    <div class="world" style="transform: translate(${view.x}px, ${view.y}px) scale(${view.zoom})">
      <svg class="links" width="1" height="1" aria-hidden="true">${buildLinksSvg()}</svg>
      ${cards}
    </div>
    ${empty}
    <div class="canvas-tools">
      <button type="button" class="tool" data-zoom-out title="Zoom arrière">−</button>
      <span class="zoom-label">${Math.round(view.zoom * 100)}%</span>
      <button type="button" class="tool" data-zoom-in title="Zoom avant">+</button>
      <button type="button" class="tool wide" data-fit title="Recadrer le diagramme">Recadrer</button>
    </div>`;

  // Events
  viewport.querySelectorAll('.card').forEach((card) => {
    card.addEventListener('pointerdown', (event) => startNodeDrag(event, card.dataset.nodeKind, card.dataset.nodeId));
  });
  viewport.onpointerdown = startPan;
  viewport.onwheel = (event) => {
    event.preventDefault();
    if (event.ctrlKey || event.metaKey) {
      const rect = viewport.getBoundingClientRect();
      const px = event.clientX - rect.left;
      const py = event.clientY - rect.top;
      const zoom = clampZoom(view.zoom * (event.deltaY < 0 ? 1.1 : 1 / 1.1));
      const ratio = zoom / view.zoom;
      view = { zoom, x: px - (px - view.x) * ratio, y: py - (py - view.y) * ratio };
    } else {
      view = { ...view, x: view.x - event.deltaX, y: view.y - event.deltaY };
    }
    applyViewTransform();
  };

  const cancel = viewport.querySelector('[data-cancel-link]');
  if (cancel) cancel.addEventListener('click', (event) => {
    event.stopPropagation();
    linkMode = null;
    renderCanvas();
    renderTopbar();
  });
  const zoomOut = viewport.querySelector('[data-zoom-out]');
  if (zoomOut) zoomOut.addEventListener('click', () => zoomAtCenter(1 / 1.15));
  const zoomIn = viewport.querySelector('[data-zoom-in]');
  if (zoomIn) zoomIn.addEventListener('click', () => zoomAtCenter(1.15));
  const fitBtn = viewport.querySelector('[data-fit]');
  if (fitBtn) fitBtn.addEventListener('click', fitCanvas);

  if (fitKey !== visitedFitKey) {
    visitedFitKey = fitKey;
    fitCanvas();
  }

  if (lastSelection !== state.selectedId) {
    lastSelection = state.selectedId;
    if (state.selectedId) ensureVisible(viewport, findNode(state.selectedId));
  }
}

function startNodeDrag(event, kind, id) {
  if (event.button !== 0) return;
  event.stopPropagation();
  if (linkMode) {
    if (kind === 'entity') pickEntity(id);
    return;
  }
  selectNode(id);
  const node = findNode(id);
  if (!node) return;
  const startX = event.clientX, startY = event.clientY;
  const originX = node.x, originY = node.y;
  const zoom = view.zoom;
  let moved = false;

  const onMove = (moveEvent) => {
    const dx = (moveEvent.clientX - startX) / zoom;
    const dy = (moveEvent.clientY - startY) / zoom;
    if (!moved && Math.abs(dx) + Math.abs(dy) < 3) return;
    moved = true;
    node.x = Math.round(originX + dx);
    node.y = Math.round(originY + dy);
    renderCanvas();
  };
  const onUp = () => {
    window.removeEventListener('pointermove', onMove);
    window.removeEventListener('pointerup', onUp);
    window.removeEventListener('pointercancel', onUp);
    if (moved) dispatch({ type: 'move_node', id, x: node.x, y: node.y });
  };
  window.addEventListener('pointermove', onMove);
  window.addEventListener('pointerup', onUp);
  window.addEventListener('pointercancel', onUp);
}

function startPan(event) {
  const viewport = document.getElementById('viewport');
  if (!viewport) return;
  if (event.button !== 0 && event.button !== 1) return;
  if (event.target !== viewport) return;
  if (state.selectedId) selectNode('');
  const startX = event.clientX, startY = event.clientY;
  const originX = view.x, originY = view.y;
  const onMove = (moveEvent) => {
    view = { ...view, x: originX + moveEvent.clientX - startX, y: originY + moveEvent.clientY - startY };
    applyViewTransform();
  };
  const onUp = () => {
    window.removeEventListener('pointermove', onMove);
    window.removeEventListener('pointerup', onUp);
  };
  window.addEventListener('pointermove', onMove);
  window.addEventListener('pointerup', onUp);
}

function pickEntity(entityId) {
  if (!linkMode) return;
  if (!linkMode.firstId) {
    linkMode = { firstId: entityId };
    renderCanvas();
    return;
  }
  if (linkMode.firstId === entityId) return;
  const firstId = linkMode.firstId;
  linkMode = null;
  dispatch({ type: 'create_association', entityIds: [firstId, entityId] });
}

// ---------- Inspector ----------

function attrsEditorHtml(owner, ownerKind) {
  const items = owner.attributes
    .map((attribute, index) => {
      const typeOptions = meta.attributeTypes
        .map((type) => `<option value="${esc(type.value)}" ${type.value === attribute.type ? 'selected' : ''}>${esc(type.label)}</option>`)
        .join('');
      const toggle = (checked, label, title, patchKey) =>
        `<label class="toggle ${checked ? 'on' : ''}" title="${esc(title)}"><input type="checkbox" data-attr-toggle="${patchKey}" data-attr-id="${esc(attribute.id)}" ${checked ? 'checked' : ''} /><span>${esc(label)}</span></label>`;
      return `<div class="attr-editor">
        <div class="attr-editor-top">
          <span class="attr-index">${index + 1}</span>
          <input class="input" data-fk="attr-name-${esc(attribute.id)}" data-attr-name="${esc(attribute.id)}" data-orig="${esc(attribute.name)}" aria-label="Nom de l'attribut" value="${esc(attribute.name)}" placeholder="nom" />
          <button type="button" class="icon-btn danger" data-remove-attr="${esc(attribute.id)}" title="Supprimer l'attribut">✕</button>
        </div>
        <div class="attr-editor-grid">
          <select class="select" data-attr-type="${esc(attribute.id)}" aria-label="Type">${typeOptions}</select>
          <input class="input" data-fk="attr-size-${esc(attribute.id)}" data-attr-size="${esc(attribute.id)}" data-orig="${esc(attribute.size ?? '')}" aria-label="Taille ou précision" value="${esc(attribute.size ?? '')}" placeholder="Taille" />
        </div>
        <div class="attr-editor-grid">
          <input class="input attr-alias-input" data-fk="attr-alias-${esc(attribute.id)}" data-attr-alias="${esc(attribute.id)}" data-orig="${esc(attribute.alias ?? '')}" aria-label="Alias SQL de l'attribut" value="${esc(attribute.alias ?? '')}" placeholder="Alias SQL / MLD (facultatif)" />
        </div>
        <div class="attr-editor-toggles">
          ${toggle(Boolean(attribute.primary), 'Clé', 'Identifiant (clé primaire)', 'primary')}
          ${toggle(Boolean(attribute.nullable), 'NULL', 'Valeur facultative', 'nullable')}
          ${toggle(Boolean(attribute.unique), 'Unique', 'Valeur unique', 'unique')}
          ${ownerKind === 'entity' ? toggle(Boolean(attribute.autoIncrement), 'Auto', 'Valeur auto-incrémentée', 'autoIncrement') : ''}
        </div>
      </div>`;
    })
    .join('');

  return `<section class="section">
    <div class="section-head"><h3>Attributs</h3><span class="count">${owner.attributes.length}</span></div>
    ${owner.attributes.length === 0 ? '<p class="hint">Aucun attribut pour le moment.</p>' : ''}
    ${items}
    <button type="button" class="btn ghost full" data-add-attr="${esc(owner.id)}">+ Ajouter un attribut</button>
  </section>`;
}

function bindAttrsEditor(container, owner) {
  container.querySelectorAll('[data-attr-name]').forEach((input) => {
    bindTextCommit(input, (name) =>
      dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: input.dataset.attrName, patch: { name } }),
    );
  });
  container.querySelectorAll('[data-attr-size]').forEach((input) => {
    bindTextCommit(input, (size) =>
      dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: input.dataset.attrSize, patch: { size } }),
    );
  });
  container.querySelectorAll('[data-attr-alias]').forEach((input) => {
    bindTextCommit(input, (alias) =>
      dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: input.dataset.attrAlias, patch: { alias } }),
    );
  });
  container.querySelectorAll('[data-remove-attr]').forEach((btn) => {
    btn.addEventListener('click', () =>
      dispatch({ type: 'remove_attribute', ownerId: owner.id, attrId: btn.dataset.removeAttr }),
    );
  });
  container.querySelectorAll('[data-attr-type]').forEach((select) => {
    select.addEventListener('change', () => {
      const value = select.value;
      const option = meta.attributeTypes.find((type) => type.value === value);
      const attrId = select.dataset.attrType;
      const attr = owner.attributes.find((item) => item.id === attrId);
      const size = option && option.size ? option.size : value === 'varchar' || value === 'decimal' ? attr?.size ?? '' : '';
      dispatch({ type: 'update_attribute', ownerId: owner.id, attrId, patch: { type: value, size } });
    });
  });
  container.querySelectorAll('[data-attr-toggle]').forEach((input) => {
    input.addEventListener('change', () => {
      const key = input.dataset.attrToggle;
      dispatch({
        type: 'update_attribute',
        ownerId: owner.id,
        attrId: input.dataset.attrId,
        patch: { [key]: input.checked },
      });
    });
  });
  container.querySelectorAll('[data-add-attr]').forEach((btn) => {
    btn.addEventListener('click', () =>
      dispatch({ type: 'add_attribute', ownerId: btn.dataset.addAttr }),
    );
  });
}

function fkEditableLinkIndexes(association) {
  const links = association.links || [];
  if (links.length < 2) return new Set();
  const maxOf = (link) => (String(link.cardinality || '').trim().endsWith('n') ? 'n' : '1');
  const minOf = (link) => (String(link.cardinality || '').trim().startsWith('1') ? '1' : '0');
  const allMany = links.every((link) => maxOf(link) === 'n');
  if (links.length !== 2 || allMany) return new Set(links.map((_, index) => index));
  const functional = [];
  links.forEach((link, index) => {
    if (maxOf(link) === '1') functional.push(index);
  });
  if (functional.length === 1) return new Set([1 - functional[0]]);
  if (functional.length === 2) {
    const mandatory = links.findIndex((link) => minOf(link) === '1');
    const holder = mandatory >= 0 ? mandatory : 1;
    return new Set([1 - holder]);
  }
  return new Set(links.map((_, index) => index));
}

function renderInspector() {
  const container = document.getElementById('inspector');
  if (!container) return;
  const schema = state.schema;
  const selectedId = state.selectedId;
  const entity = schema.entities.find((item) => item.id === selectedId);
  const association = schema.associations.find((item) => item.id === selectedId);
  const inheritance = schema.inheritances.find((item) => item.id === selectedId);
  const note = schema.notes.find((item) => item.id === selectedId);

  if (!entity && !association && !inheritance && !note) {
    container.innerHTML = `<div class="inspector-empty">
      <h3>Propriétés</h3>
      <p>Sélectionnez une entité, une association ou un héritage dans le diagramme.</p>
      <ul>
        <li><strong>Entité</strong> : un objet du domaine, avec ses attributs et sa clé.</li>
        <li><strong>Association</strong> : un lien entre entités, avec les cardinalités.</li>
        <li><strong>Héritage</strong> : une spécialisation entre une entité parente et ses filles.</li>
        <li><strong>Commentaire</strong> : une note libre, affichée sur le plan.</li>
      </ul>
    </div>`;
    return;
  }

  let html = '';
  if (entity) {
    html += `<header class="inspector-head"><span class="chip entity-chip">Entité</span>
      <button type="button" class="btn danger small" data-delete-node="${esc(entity.id)}">Supprimer</button></header>
      <section class="section">
        <label class="field"><span class="field-label">Nom</span>
          <input class="input" data-fk="entity-name" data-orig="${esc(entity.name)}" value="${esc(entity.name)}" placeholder="Nom de l'entité" /></label>
        <label class="field"><span class="field-label">Alias SQL / MLD</span>
          <input class="input" data-fk="entity-alias" data-orig="${esc(entity.alias ?? '')}" value="${esc(entity.alias ?? '')}" placeholder="Nom physique (facultatif)" /></label>
        <label class="field"><span class="field-label">Commentaire</span>
          <input class="input" data-fk="entity-comment" data-orig="${esc(entity.comment ?? '')}" value="${esc(entity.comment ?? '')}" placeholder="Facultatif" /></label>
      </section>
      ${attrsEditorHtml(entity, 'entity')}`;
  }

  if (association) {
    const fkEditable = fkEditableLinkIndexes(association);
    const linkedRows = association.links
      .map((link, index) => {
        const linked = schema.entities.find((item) => item.id === link.entityId);
        const cardOptions = meta.cardinalities
          .map((cardinality) => `<option value="${esc(cardinality)}" ${cardinality === link.cardinality ? 'selected' : ''}>${esc(cardinality)}</option>`)
          .join('');
        const fkValue = (link.foreignKeyColumns || []).join(', ');
        const fkInput = fkEditable.has(index)
          ? `<input class="input link-fk-input" data-fk="assoc-link-fk-${index}" data-link-fk="${index}" data-orig="${esc(fkValue)}" value="${esc(fkValue)}" aria-label="Nom de la clé étrangère" placeholder="Clé étrangère automatique" title="Nom de la colonne clé étrangère dans le MLD. Séparez plusieurs colonnes par des virgules." />`
          : '';
        return `<div class="link-block">
          <div class="link-row">
            <span class="link-entity" title="${esc(linked?.name ?? 'Entité supprimée')}">${esc(linked?.name ?? 'Entité supprimée')}</span>
            <select class="select" aria-label="Cardinalité" data-cardinality="${esc(link.entityId)}" data-link-index="${index}">${cardOptions}</select>
            <button type="button" class="icon-btn danger" title="Retirer ce lien" ${association.links.length <= 2 ? 'disabled' : ''} data-remove-link="${esc(link.entityId)}" data-link-index="${index}">✕</button>
          </div>
          ${fkInput}
        </div>`;
      })
      .join('');
    const addable = schema.entities.filter((item) => !association.links.some((link) => link.entityId === item.id));
    const addSelect = addable.length > 0
      ? `<select class="select" aria-label="Ajouter une entité liée" data-add-link>
          <option value="">+ Relier une entité…</option>
          ${addable.map((item) => `<option value="${esc(item.id)}">${esc(item.name || 'Sans nom')}</option>`).join('')}
        </select>`
      : '';

    html += `<header class="inspector-head"><span class="chip assoc-chip">Association</span>
      <button type="button" class="btn danger small" data-delete-node="${esc(association.id)}">Supprimer</button></header>
      <section class="section">
        <label class="field"><span class="field-label">Nom</span>
          <input class="input" data-fk="assoc-name" data-orig="${esc(association.name)}" value="${esc(association.name)}" placeholder="Nom de l'association" /></label>
        <label class="field"><span class="field-label">Alias SQL / MLD</span>
          <input class="input" data-fk="assoc-alias" data-orig="${esc(association.alias ?? '')}" value="${esc(association.alias ?? '')}" placeholder="Nom physique (facultatif)" /></label>
        <label class="field"><span class="field-label">Commentaire</span>
          <input class="input" data-fk="assoc-comment" data-orig="${esc(association.comment ?? '')}" value="${esc(association.comment ?? '')}" placeholder="Facultatif" /></label>
      </section>
      <section class="section">
        <div class="section-head"><h3>Entités liées</h3><span class="count">${association.links.length}</span></div>
        <p class="hint">La cardinalité se place côté entité : « 0,n » signifie 0 à plusieurs. Une clé étrangère vide suit le modèle global de l'onglet MLD ; saisissez un nom pour la forcer, par exemple « admin_fk ».</p>
        ${linkedRows}
        ${addSelect}
      </section>
      ${attrsEditorHtml(association, 'association')}`;
  }

  if (inheritance) {
    const parentOptions = schema.entities
      .map((item) => `<option value="${esc(item.id)}" ${item.id === inheritance.parentId ? 'selected' : ''}>${esc(item.name || 'Sans nom')}</option>`)
      .join('');
    const childToggles = schema.entities
      .filter((item) => item.id !== inheritance.parentId)
      .map((item) => `<label class="toggle ${inheritance.childIds.includes(item.id) ? 'on' : ''}">
        <input type="checkbox" data-child-toggle="${esc(item.id)}" ${inheritance.childIds.includes(item.id) ? 'checked' : ''} />
        <span>${esc(item.name || 'Sans nom')}</span></label>`)
      .join('');
    html += `<header class="inspector-head"><span class="chip inherit-chip">Héritage</span>
      <button type="button" class="btn danger small" data-delete-node="${esc(inheritance.id)}">Supprimer</button></header>
      <section class="section">
        <label class="field"><span class="field-label">Alias</span>
          <input class="input" data-fk="inherit-alias" data-orig="${esc(inheritance.alias ?? '')}" value="${esc(inheritance.alias ?? '')}" placeholder="Facultatif" /></label>
        <label class="field"><span class="field-label">Entité parente</span>
          <select class="select" aria-label="Entité parente" data-parent-select>${parentOptions}</select></label>
        <div class="field"><span class="field-label">Entités filles</span><div class="check-list">${childToggles}</div></div>
        <label class="toggle ${inheritance.total ? 'on' : ''}" title="Toutes les occurrences du parent sont dans une entité fille">
          <input type="checkbox" data-inherit-toggle="total" ${inheritance.total ? 'checked' : ''} /><span>Couverture totale</span></label>
        <label class="toggle ${inheritance.exclusive ? 'on' : ''}" title="Une occurrence du parent appartient à une seule entité fille">
          <input type="checkbox" data-inherit-toggle="exclusive" ${inheritance.exclusive ? 'checked' : ''} /><span>Exclusion mutuelle</span></label>
        <p class="hint">Un héritage total et exclusif rend l'entité parente abstraite : elle ne crée pas de table.</p>
      </section>`;
  }

  if (note) {
    html += `<header class="inspector-head"><span class="chip note-chip">Commentaire</span>
      <button type="button" class="btn danger small" data-delete-node="${esc(note.id)}">Supprimer</button></header>
      <section class="section">
        <label class="field"><span class="field-label">Texte</span>
          <textarea class="input textarea" data-fk="note-text" rows="8" placeholder="Écrivez votre commentaire…">${esc(note.text)}</textarea></label>
        <p class="hint">Le texte s'affiche sur le plan. Glissez la carte pour la placer où vous voulez.</p>
      </section>`;
  }

  container.innerHTML = html;
  bindInspector(container, { entity, association, inheritance, note });
}

function bindInspector(container, ctx) {
  const { entity, association, inheritance, note } = ctx;
  container.querySelectorAll('[data-delete-node]').forEach((btn) => {
    btn.addEventListener('click', () => dispatch({ type: 'delete_node', id: btn.dataset.deleteNode }));
  });

  if (entity) {
    const nameInput = container.querySelector('[data-fk="entity-name"]');
    if (nameInput) bindTextCommit(nameInput, (name) => dispatch({ type: 'update_entity', id: entity.id, patch: { name } }));
    const aliasInput = container.querySelector('[data-fk="entity-alias"]');
    if (aliasInput) bindTextCommit(aliasInput, (alias) => dispatch({ type: 'update_entity', id: entity.id, patch: { alias } }));
    const commentInput = container.querySelector('[data-fk="entity-comment"]');
    if (commentInput) bindTextCommit(commentInput, (comment) => dispatch({ type: 'update_entity', id: entity.id, patch: { comment } }));
    bindAttrsEditor(container, entity);
  }

  if (association) {
    const nameInput = container.querySelector('[data-fk="assoc-name"]');
    if (nameInput) bindTextCommit(nameInput, (name) => dispatch({ type: 'update_association', id: association.id, patch: { name } }));
    const aliasInput = container.querySelector('[data-fk="assoc-alias"]');
    if (aliasInput) bindTextCommit(aliasInput, (alias) => dispatch({ type: 'update_association', id: association.id, patch: { alias } }));
    const commentInput = container.querySelector('[data-fk="assoc-comment"]');
    if (commentInput) bindTextCommit(commentInput, (comment) => dispatch({ type: 'update_association', id: association.id, patch: { comment } }));
    container.querySelectorAll('[data-link-fk]').forEach((input) => {
      bindTextCommit(input, (value) => {
        const foreignKeyColumns = value
          .split(',')
          .map((item) => item.trim())
          .filter(Boolean);
        dispatch({
          type: 'set_fk_columns',
          assocId: association.id,
          linkIndex: Number(input.dataset.linkFk),
          foreignKeyColumns,
        });
      });
    });
    container.querySelectorAll('[data-cardinality]').forEach((select) => {
      select.addEventListener('change', () => {
        dispatch({
          type: 'set_cardinality',
          assocId: association.id,
          entityId: select.dataset.cardinality,
          linkIndex: Number(select.dataset.linkIndex),
          cardinality: select.value,
        });
      });
    });
    container.querySelectorAll('[data-remove-link]').forEach((btn) => {
      btn.addEventListener('click', () =>
        dispatch({
          type: 'remove_link',
          assocId: association.id,
          entityId: btn.dataset.removeLink,
          linkIndex: Number(btn.dataset.linkIndex),
        }),
      );
    });
    const addLink = container.querySelector('[data-add-link]');
    if (addLink) addLink.addEventListener('change', () => {
      if (addLink.value) dispatch({ type: 'add_link', assocId: association.id, entityId: addLink.value });
    });
    bindAttrsEditor(container, association);
  }

  if (inheritance) {
    const aliasInput = container.querySelector('[data-fk="inherit-alias"]');
    if (aliasInput) bindTextCommit(aliasInput, (alias) => dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { alias } }));
    const parentSelect = container.querySelector('[data-parent-select]');
    if (parentSelect) parentSelect.addEventListener('change', () => {
      const parentId = parentSelect.value;
      dispatch({
        type: 'update_inheritance',
        id: inheritance.id,
        patch: { parentId, childIds: inheritance.childIds.filter((id) => id !== parentId) },
      });
    });
    container.querySelectorAll('[data-child-toggle]').forEach((input) => {
      input.addEventListener('change', () => {
        const id = input.dataset.childToggle;
        const childIds = input.checked ? [...inheritance.childIds, id] : inheritance.childIds.filter((item) => item !== id);
        dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { childIds } });
      });
    });
    container.querySelectorAll('[data-inherit-toggle]').forEach((input) => {
      input.addEventListener('change', () => {
        dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { [input.dataset.inheritToggle]: input.checked } });
      });
    });
  }

  if (note) {
    const textarea = container.querySelector('[data-fk="note-text"]');
    if (textarea) {
      textarea.addEventListener('input', () => {
        const text = textarea.value;
        note.text = text;
        renderCanvas();
        postAction({ type: 'update_note', id: note.id, patch: { text }, history: noteHistory }, { silent: true })
          .then((result) => {
            state.canUndo = result.canUndo;
            state.canRedo = result.canRedo;
            updateHistoryButtons();
          })
          .catch(() => {});
        noteHistory = false;
      });
      textarea.addEventListener('blur', () => {
        noteHistory = true;
      });
    }
  }
}

function updateHistoryButtons() {
  const undo = document.querySelector('[data-act="undo"]');
  const redo = document.querySelector('[data-act="redo"]');
  if (undo) undo.disabled = !state.canUndo;
  if (redo) redo.disabled = !state.canRedo;
}

function bindTextCommit(input, onCommit) {
  input.addEventListener('blur', () => {
    if (input.value !== input.dataset.orig) onCommit(input.value);
  });
  input.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      input.blur();
    }
    if (event.key === 'Escape') {
      input.value = input.dataset.orig;
      input.blur();
    }
  });
}

// ---------- MLD panel ----------

function renderMldPanel(mld) {
  const panel = document.getElementById('panel');
  if (!panel) return;
  const errorCount = mld.issues.filter((issue) => issue.level === 'error').length;

  const issueItems = mld.issues
    .map((issue) => `<li class="${esc(issue.level)}"><span class="issue-level">${issue.level === 'error' ? 'Erreur' : 'Conseil'}</span>${esc(issue.message)}</li>`)
    .join('');

  const tables = mld.tables
    .map((table) => {
      const columns = table.columns
        .map((column) => {
          const pk = column.primary ? '<span class="tag pk">PK</span>' : '';
          const fk = column.references ? '<span class="tag fk">FK</span>' : '';
          const nullable = column.nullable ? '<span class="tag nullable">NULL</span>' : '';
          const unique = column.unique && !column.primary ? '<span class="tag unique">U</span>' : '';
          const inherited = column.inherited ? '<span class="tag inherited">Hérité</span>' : '';
          const label = typeLabelFor(column.type, column.size);
          const ref = column.references
            ? `<span class="column-ref">→ ${esc(column.references.tableName)}.${esc(column.references.columnName)}</span>`
            : '';
          return `<div class="column-row">
            <span class="column-name">${pk}${fk}<span class="${column.primary ? 'name strong' : 'name'}">${esc(column.name)}</span></span>
            <span class="column-meta">${nullable}${unique}${inherited}<span class="column-type">${esc(label)}</span></span>
            ${ref}
          </div>`;
        })
        .join('');
      return `<article class="table-card">
        <header class="table-card-head"><div><h3>${esc(table.name)}</h3><p class="hint">${esc(table.source)}</p></div>
        <span class="count">${table.columns.length} colonnes</span></header>
        <div class="table-card-body">${columns}</div>
      </article>`;
    })
    .join('');

  panel.innerHTML = `
    <div class="view-head">
      <div><h2>Modèle logique de données</h2>
      <p class="hint">Généré automatiquement depuis le MCD : associations « n,n » deviennent des tables, associations fonctionnelles deviennent des clés étrangères.</p></div>
      <div class="view-stats">
        <span class="stat">${mld.tables.length} table${mld.tables.length > 1 ? 's' : ''}</span>
        <span class="${errorCount > 0 ? 'stat warn' : 'stat ok'}">${mld.issues.length} remarque${mld.issues.length > 1 ? 's' : ''}</span>
      </div>
    </div>
    <section class="naming-card">
      <div class="section-head"><h3>Noms SQL des clés étrangères</h3></div>
      <label class="field"><span class="field-label">Modèle</span>
        <input class="input" data-fk="fk-pattern" data-orig="${esc(state.schema.foreignKeyPattern ?? '')}" value="${esc(state.schema.foreignKeyPattern ?? '')}" placeholder="{entity}_{column}" aria-label="Modèle des clés étrangères" /></label>
      <p class="hint">Tokens : {entity} (alias ou nom de l'entité cible) et {column} (alias ou nom de sa clé primaire). Exemple : {entity}_fk donne admin_fk. Vide = {entity}_{column}.</p>
    </section>
    ${mld.issues.length > 0 ? `<ul class="issues">${issueItems}</ul>` : ''}
    ${mld.tables.length === 0
      ? `<div class="panel-empty"><h3>Aucune table</h3><p>Ajoutez des entités dans le MCD : le MLD se construit automatiquement.</p></div>`
      : `<div class="table-grid">${tables}</div>`}`;

  const patternInput = panel.querySelector('[data-fk="fk-pattern"]');
  if (patternInput) {
    bindTextCommit(patternInput, (foreignKeyPattern) =>
      dispatch({ type: 'set_fk_pattern', foreignKeyPattern }),
    );
  }
}

// ---------- SQL panel ----------

function renderSqlPanel() {
  const panel = document.getElementById('panel');
  if (!panel) return;
  const dialectOptions = meta.dialects
    .map((option) => `<option value="${esc(option.value)}" ${option.value === sqlDialect ? 'selected' : ''}>${esc(option.label)}</option>`)
    .join('');
  panel.innerHTML = `
    <div class="view-head">
      <div><h2>Script SQL</h2>
      <p class="hint">Le script est créé à partir du MLD. Choisissez votre moteur, puis copiez ou téléchargez le fichier.</p></div>
      <div class="sql-actions">
        <select class="select" aria-label="Moteur SQL" data-dialect>${dialectOptions}</select>
        <button type="button" class="btn" data-copy-sql>Copier</button>
        <button type="button" class="btn primary" data-download-sql>Télécharger .sql</button>
      </div>
    </div>
    <pre class="code-block"><code>${esc(lastSql)}</code></pre>`;

  const select = panel.querySelector('[data-dialect]');
  if (select) select.addEventListener('change', () => {
    sqlDialect = select.value;
    renderWorkspace();
  });
  const copyBtn = panel.querySelector('[data-copy-sql]');
  if (copyBtn) copyBtn.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(lastSql);
    } catch (e) {
      const area = document.createElement('textarea');
      area.value = lastSql;
      document.body.appendChild(area);
      area.select();
      document.execCommand('copy');
      area.remove();
    }
    copyBtn.textContent = 'Copié !';
    setTimeout(() => {
      if (copyBtn.isConnected) copyBtn.textContent = 'Copier';
    }, 1600);
  });
  const downloadBtn = panel.querySelector('[data-download-sql]');
  if (downloadBtn) downloadBtn.addEventListener('click', () => {
    const base = cleanIdentifier(state.schema.name || 'schema', 'schema').toLowerCase();
    downloadBlob(`${base}.sql`, lastSql, 'text/plain');
  });
}

// ---------- Global events ----------

function bindGlobalEvents() {
  const fileInput = document.getElementById('fileInput');
  if (fileInput) {
    fileInput.addEventListener('change', async () => {
      const file = fileInput.files && fileInput.files[0];
      if (!file) return;
      try {
        const text = await file.text();
        const response = await fetch(`/api/import?name=${encodeURIComponent(file.name)}`, {
          method: 'POST',
          headers: { 'Content-Type': 'text/plain; charset=utf-8' },
          body: text,
        });
        if (!response.ok) {
          let code = '';
          try {
            code = (await response.json()).error || '';
          } catch (e) {}
          const lowerName = file.name.toLowerCase();
          const isSchemaFile = lowerName.endsWith('.json') || lowerName.endsWith('.loo');
          if (response.status === 413) {
            showNotice('Fichier trop volumineux : la limite est de 8 Mo.');
          } else if (code === 'invalid json' || (isSchemaFile && code === 'invalid sql')) {
            showNotice("Impossible de lire ce fichier JSON.");
          } else if (code === 'invalid sql') {
            showNotice("Impossible de lire ce fichier SQL : aucune table CREATE TABLE n'a été trouvée.");
          } else {
            showNotice("Fichier non reconnu : il doit contenir un schéma (.loo, .json) ou un script SQL (.sql).");
          }
          return;
        }
        const previousSelected = state.selectedId;
        state = await response.json();
        if (state.selectedId !== previousSelected) noteHistory = true;
        fitKey++;
        tab = 'mcd';
        render();
        showNotice(`Schéma « ${state.schema.name} » importé.`);
      } catch (e) {
        showNotice("Impossible de lire ce fichier.");
      } finally {
        fileInput.value = '';
      }
    });
  }

  window.addEventListener('keydown', (event) => {
    const target = event.target;
    if (target && target.tagName && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)) return;
    if (target && target.isContentEditable) return;
    const mod = event.ctrlKey || event.metaKey;
    if (mod && event.key.toLowerCase() === 'z') {
      event.preventDefault();
      dispatch({ type: event.shiftKey ? 'redo' : 'undo' });
      return;
    }
    if (mod && event.key.toLowerCase() === 'y') {
      event.preventDefault();
      dispatch({ type: 'redo' });
      return;
    }
    if (event.key === 'Escape') {
      if (linkMode) {
        linkMode = null;
        renderCanvas();
        renderTopbar();
      }
      return;
    }
    if ((event.key === 'Delete' || event.key === 'Backspace') && state.selectedId) {
      event.preventDefault();
      dispatch({ type: 'delete_node', id: state.selectedId });
    }
  });
}

// ---------- Startup ----------

async function start() {
  applyTheme();
  bindGlobalEvents();
  try {
    const [metaResponse, stateResponse] = await Promise.all([fetch('/api/meta'), fetch('/api/state')]);
    meta = await metaResponse.json();
    state = await stateResponse.json();
  } catch (e) {
    showNotice('Impossible de joindre le serveur Go.');
    return;
  }
  fitKey = 1;
  render();
}

start();
