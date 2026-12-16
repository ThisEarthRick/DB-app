import { useCallback, useEffect, useMemo, useReducer, useRef, useState } from 'react';
import type { Association, Entity, Inheritance, Note, Schema } from './types';
import { createInitialState, reducer, saveSchemaToStorage } from './state/store';
import { withAutoLayout } from './layout/layout';
import { createSampleSchema } from './model/sample';
import { downloadFile } from './lib/utils';
import { Toolbar, type Tab } from './components/Toolbar';
import { DiagramCanvas } from './components/DiagramCanvas';
import { Inspector } from './components/Inspector';
import { MldView } from './components/MldView';
import { SqlView } from './components/SqlView';

const THEME_KEY = 'mcd-mld-theme';

function readTheme(): 'light' | 'dark' {
  try {
    const stored = localStorage.getItem(THEME_KEY);
    if (stored === 'light' || stored === 'dark') return stored;
  } catch {
    // Ignore storage errors.
  }
  return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function normalizeSchema(value: unknown): Schema | null {
  if (!value || typeof value !== 'object') return null;
  const raw = value as Partial<Schema>;
  if (!Array.isArray(raw.entities) || !Array.isArray(raw.associations) || !Array.isArray(raw.inheritances)) return null;

  const entities: Entity[] = raw.entities
    .filter((item): item is Entity => Boolean(item) && typeof item === 'object' && typeof (item as Entity).id === 'string')
    .map((item) => ({
      ...item,
      kind: 'entity' as const,
      name: typeof item.name === 'string' ? item.name : 'Entité',
      attributes: Array.isArray(item.attributes) ? item.attributes : [],
    }));

  const entityIds = new Set(entities.map((entity) => entity.id));

  const associations: Association[] = raw.associations
    .filter((item): item is Association => Boolean(item) && typeof item === 'object' && typeof (item as Association).id === 'string')
    .map((item) => ({
      ...item,
      kind: 'association' as const,
      name: typeof item.name === 'string' ? item.name : 'Association',
      links: Array.isArray(item.links) ? item.links.filter((link) => entityIds.has(link.entityId)) : [],
      attributes: Array.isArray(item.attributes) ? item.attributes : [],
    }));

  const inheritances: Inheritance[] = raw.inheritances
    .filter((item): item is Inheritance => Boolean(item) && typeof item === 'object' && typeof (item as Inheritance).id === 'string')
    .map((item) => ({
      ...item,
      kind: 'inheritance' as const,
      name: typeof item.name === 'string' ? item.name : 'Héritage',
      parentId: entityIds.has(item.parentId) ? item.parentId : entities[0]?.id ?? '',
      childIds: Array.isArray(item.childIds) ? item.childIds.filter((id) => entityIds.has(id)) : [],
      total: Boolean(item.total),
      exclusive: Boolean(item.exclusive),
    }));

  const notes: Note[] = Array.isArray(raw.notes)
    ? raw.notes
        .filter((item): item is Note => Boolean(item) && typeof item === 'object' && typeof (item as Note).id === 'string')
        .map((item) => ({
          ...item,
          kind: 'note' as const,
          text: typeof item.text === 'string' ? item.text : '',
        }))
    : [];

  const schema: Schema = {
    version: 1,
    name: typeof raw.name === 'string' ? raw.name : 'Schéma importé',
    entities,
    associations,
    inheritances,
    notes,
  };

  const nodes = [...entities, ...associations, ...inheritances, ...notes];
  const needsLayout = nodes.some((node) => !Number.isFinite(node.x) || !Number.isFinite(node.y));
  return needsLayout ? withAutoLayout(schema) : schema;
}

export default function App() {
  const [state, dispatch] = useReducer(reducer, undefined, createInitialState);
  const [tab, setTab] = useState<Tab>('mcd');
  const [theme, setTheme] = useState<'light' | 'dark'>(readTheme);
  const [notice, setNotice] = useState<string | null>(null);
  const [fitKey, setFitKey] = useState(0);
  const [linkMode, setLinkMode] = useState<{ firstId: string | null } | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const showNotice = useCallback((message: string) => {
    setNotice(message);
    window.setTimeout(() => setNotice(null), 3200);
  }, []);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem(THEME_KEY, theme);
    } catch {
      // Ignore storage errors.
    }
  }, [theme]);

  useEffect(() => {
    saveSchemaToStorage(state.schema);
  }, [state.schema]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)) {
        return;
      }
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
        setLinkMode(null);
        return;
      }
      if ((event.key === 'Delete' || event.key === 'Backspace') && state.selectedId) {
        event.preventDefault();
        dispatch({ type: 'delete_node', id: state.selectedId });
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [state.selectedId]);

  const exportsName = useMemo(() => {
    const base = (state.schema.name || 'schema').trim().replace(/\s+/g, '-').toLowerCase();
    return `${base || 'schema'}.mcd.json`;
  }, [state.schema.name]);

  const handleExport = () => {
    downloadFile(exportsName, JSON.stringify(state.schema, null, 2));
    showNotice('Schéma exporté en JSON.');
  };

  const handleImportClick = () => fileInputRef.current?.click();

  const handleFile = async (file: File) => {
    try {
      const text = await file.text();
      const schema = normalizeSchema(JSON.parse(text) as unknown);
      if (!schema) {
        showNotice("Fichier non reconnu : il doit contenir des entités, des associations et des héritages.");
        return;
      }
      dispatch({ type: 'load', schema });
      setFitKey((key) => key + 1);
      setTab('mcd');
      showNotice(`Schéma « ${schema.name} » importé.`);
    } catch {
      showNotice("Impossible de lire ce fichier JSON.");
    }
  };

  const confirmReplace = (message: string): boolean => {
    if (state.schema.entities.length === 0) return true;
    return window.confirm(message);
  };

  const handleNew = () => {
    if (!confirmReplace('Créer un nouveau schéma ? Le schéma actuel sera remplacé.')) return;
    dispatch({ type: 'new_schema' });
    setFitKey((key) => key + 1);
    setTab('mcd');
  };

  const handleSample = () => {
    if (!confirmReplace("Charger le modèle d'exemple ? Le schéma actuel sera remplacé.")) return;
    dispatch({ type: 'load', schema: withAutoLayout(createSampleSchema()) });
    setFitKey((key) => key + 1);
    setTab('mcd');
  };

  const handleAutoLayout = () => {
    dispatch({ type: 'auto_layout' });
    setFitKey((key) => key + 1);
  };

  const handleStartAssociation = () => {
    setTab('mcd');
    setLinkMode((current) => (current ? null : { firstId: null }));
  };

  const handlePickEntity = (entityId: string) => {
    if (!linkMode) return;
    if (!linkMode.firstId) {
      setLinkMode({ firstId: entityId });
      return;
    }
    if (linkMode.firstId === entityId) return;
    dispatch({ type: 'create_association', entityIds: [linkMode.firstId, entityId] });
    setLinkMode(null);
  };

  useEffect(() => {
    if (tab !== 'mcd') setLinkMode(null);
  }, [tab]);

  return (
    <div className="app">
      <Toolbar
        schema={state.schema}
        dispatch={dispatch}
        tab={tab}
        onTab={setTab}
        theme={theme}
        onToggleTheme={() => setTheme((current) => (current === 'dark' ? 'light' : 'dark'))}
        onImport={handleImportClick}
        onExport={handleExport}
        onSample={handleSample}
        onNew={handleNew}
        onAutoLayout={handleAutoLayout}
        onStartAssociation={handleStartAssociation}
        associationMode={linkMode !== null}
        canUndo={state.past.length > 0}
        canRedo={state.future.length > 0}
      />

      <main className="workspace">
        {tab === 'mcd' && (
          <>
            <DiagramCanvas
              schema={state.schema}
              selectedId={state.selectedId}
              dispatch={dispatch}
              fitKey={fitKey}
              linkMode={linkMode !== null}
              linkFirstId={linkMode?.firstId ?? null}
              onPickEntity={handlePickEntity}
              onCancelLink={() => setLinkMode(null)}
            />
            <Inspector schema={state.schema} selectedId={state.selectedId} dispatch={dispatch} />
          </>
        )}
        {tab === 'mld' && <MldView schema={state.schema} />}
        {tab === 'sql' && <SqlView schema={state.schema} />}
      </main>

      <input
        ref={fileInputRef}
        type="file"
        accept="application/json,.json"
        className="hidden-input"
        onChange={(event) => {
          const file = event.target.files?.[0];
          if (file) void handleFile(file);
          event.target.value = '';
        }}
      />

      {notice && <div className="toast">{notice}</div>}
    </div>
  );
}
