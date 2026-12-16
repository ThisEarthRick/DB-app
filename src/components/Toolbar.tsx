import type { Dispatch } from 'react';
import type { Schema } from '../types';
import type { Action } from '../state/store';
import { TextField } from './fields';

export type Tab = 'mcd' | 'mld' | 'sql';

interface Props {
  schema: Schema;
  dispatch: Dispatch<Action>;
  tab: Tab;
  onTab: (tab: Tab) => void;
  theme: 'light' | 'dark';
  onToggleTheme: () => void;
  onImport: () => void;
  onExport: () => void;
  onSample: () => void;
  onNew: () => void;
  onAutoLayout: () => void;
  onStartAssociation: () => void;
  associationMode: boolean;
  canUndo: boolean;
  canRedo: boolean;
}

export function Toolbar({
  schema,
  dispatch,
  tab,
  onTab,
  theme,
  onToggleTheme,
  onImport,
  onExport,
  onSample,
  onNew,
  onAutoLayout,
  onStartAssociation,
  associationMode,
  canUndo,
  canRedo,
}: Props) {
  const entityCount = schema.entities.length;
  const associationCount = schema.associations.length;

  return (
    <>
      <header className="topbar">
        <div className="brand">
          <div className="logo" aria-hidden="true">M</div>
          <div className="brand-text">
            <span className="brand-title">MCD/MLD Studio</span>
            <TextField
              ariaLabel="Nom du schéma"
              className="schema-name"
              value={schema.name}
              placeholder="Nom du schéma"
              onChange={(name) => dispatch({ type: 'set_schema_name', name })}
            />
          </div>
        </div>

        <nav className="tabs" aria-label="Vues">
          <button type="button" className={tab === 'mcd' ? 'tab active' : 'tab'} onClick={() => onTab('mcd')}>
            MCD
          </button>
          <button type="button" className={tab === 'mld' ? 'tab active' : 'tab'} onClick={() => onTab('mld')}>
            MLD
          </button>
          <button type="button" className={tab === 'sql' ? 'tab active' : 'tab'} onClick={() => onTab('sql')}>
            Script SQL
          </button>
        </nav>

        <div className="topbar-actions">
          <button type="button" className="btn ghost" onClick={onSample} title="Charger un modèle d'exemple">
            Exemple
          </button>
          <button type="button" className="btn ghost" onClick={onNew} title="Nouveau schéma vide">
            Nouveau
          </button>
          <button type="button" className="btn ghost" onClick={onImport} title="Importer un schéma JSON">
            Importer
          </button>
          <button type="button" className="btn ghost" onClick={onExport} title="Exporter le schéma en JSON">
            Exporter
          </button>
          <button
            type="button"
            className="btn icon theme-toggle"
            onClick={onToggleTheme}
            title={theme === 'dark' ? 'Passer en mode clair' : 'Passer en mode sombre'}
            aria-label={theme === 'dark' ? 'Mode clair' : 'Mode sombre'}
          >
            {theme === 'dark' ? '☀' : '☾'}
          </button>
        </div>
      </header>

      {tab === 'mcd' && (
        <div className="toolstrip">
          <div className="toolstrip-group">
            <button type="button" className="btn primary" onClick={() => dispatch({ type: 'add_entity' })}>
              <span className="btn-plus">+</span> Entité
            </button>
            <button
              type="button"
              className={`btn ${associationMode ? 'accent' : ''}`}
              disabled={entityCount < 2}
              aria-pressed={associationMode}
              title={
                entityCount < 2
                  ? 'Ajoutez au moins deux entités'
                  : associationMode
                    ? 'Choisissez deux entités sur le plan, ou annulez'
                    : 'Cliquez sur deux entités pour les relier'
              }
              onClick={onStartAssociation}
            >
              <span className="btn-plus">+</span> Association
            </button>
            <button
              type="button"
              className="btn"
              disabled={entityCount < 2}
              title={entityCount < 2 ? 'Ajoutez au moins deux entités' : 'Spécialiser une entité'}
              onClick={() => dispatch({ type: 'add_inheritance' })}
            >
              <span className="btn-plus">+</span> Héritage
            </button>
            <button
              type="button"
              className="btn"
              title="Ajouter un commentaire sur le plan"
              onClick={() => dispatch({ type: 'add_note' })}
            >
              <span className="btn-plus">+</span> Commentaire
            </button>
          </div>

          <div className="toolstrip-group">
            <button type="button" className="btn accent" onClick={onAutoLayout} title="Ranger automatiquement le diagramme">
              Disposition auto
            </button>
            <button
              type="button"
              className="btn ghost"
              disabled={!canUndo}
              onClick={() => dispatch({ type: 'undo' })}
              title="Annuler (Ctrl+Z)"
            >
              ↶
            </button>
            <button
              type="button"
              className="btn ghost"
              disabled={!canRedo}
              onClick={() => dispatch({ type: 'redo' })}
              title="Rétablir (Ctrl+Y)"
            >
              ↷
            </button>
          </div>

          <div className="toolstrip-info">
            {entityCount} entité{entityCount > 1 ? 's' : ''} · {associationCount} association{associationCount > 1 ? 's' : ''}
            {schema.inheritances.length > 0 ? ` · ${schema.inheritances.length} héritage${schema.inheritances.length > 1 ? 's' : ''}` : ''}
            {schema.notes.length > 0 ? ` · ${schema.notes.length} commentaire${schema.notes.length > 1 ? 's' : ''}` : ''}
          </div>
        </div>
      )}
    </>
  );
}
