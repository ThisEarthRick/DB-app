import { useMemo } from 'react';
import type { Schema } from '../types';
import { ATTRIBUTE_TYPES } from '../types';
import { buildMld, type MldColumn, type MldTable } from '../model/mld';

function typeLabel(column: MldColumn): string {
  const option = ATTRIBUTE_TYPES.find((type) => type.value === column.type);
  const base = option ? option.label : column.type;
  return column.size ? `${base} ${column.size}` : base;
}

function TableCard({ table }: { table: MldTable }) {
  return (
    <article className="table-card">
      <header className="table-card-head">
        <div>
          <h3>{table.name}</h3>
          <p className="hint">{table.source}</p>
        </div>
        <span className="count">{table.columns.length} colonnes</span>
      </header>
      <div className="table-card-body">
        {table.columns.map((column) => (
          <div className="column-row" key={column.id}>
            <span className="column-name">
              {column.primary && <span className="tag pk">PK</span>}
              {column.references && <span className="tag fk">FK</span>}
              <span className={column.primary ? 'name strong' : 'name'}>{column.name}</span>
            </span>
            <span className="column-meta">
              {column.nullable && <span className="tag nullable">NULL</span>}
              {column.unique && !column.primary && <span className="tag unique">U</span>}
              {column.inherited && <span className="tag inherited">Hérité</span>}
              <span className="column-type">{typeLabel(column)}</span>
            </span>
            {column.references && (
              <span className="column-ref">
                → {column.references.tableName}.{column.references.columnName}
              </span>
            )}
          </div>
        ))}
      </div>
    </article>
  );
}

export function MldView({ schema }: { schema: Schema }) {
  const mld = useMemo(() => buildMld(schema), [schema]);
  const errorCount = mld.issues.filter((issue) => issue.level === 'error').length;

  return (
    <div className="panel-view">
      <div className="view-head">
        <div>
          <h2>Modèle logique de données</h2>
          <p className="hint">
            Généré automatiquement depuis le MCD : associations « n,n » deviennent des tables, associations fonctionnelles deviennent des clés étrangères.
          </p>
        </div>
        <div className="view-stats">
          <span className="stat">{mld.tables.length} table{mld.tables.length > 1 ? 's' : ''}</span>
          <span className={errorCount > 0 ? 'stat warn' : 'stat ok'}>
            {mld.issues.length} remarque{mld.issues.length > 1 ? 's' : ''}
          </span>
        </div>
      </div>

      {mld.issues.length > 0 && (
        <ul className="issues">
          {mld.issues.map((issue, index) => (
            <li key={`${issue.message}-${index}`} className={issue.level}>
              <span className="issue-level">{issue.level === 'error' ? 'Erreur' : 'Conseil'}</span>
              {issue.message}
            </li>
          ))}
        </ul>
      )}

      {mld.tables.length === 0 ? (
        <div className="panel-empty">
          <h3>Aucune table</h3>
          <p>Ajoutez des entités dans le MCD : le MLD se construit automatiquement.</p>
        </div>
      ) : (
        <div className="table-grid">
          {mld.tables.map((table) => (
            <TableCard key={table.id} table={table} />
          ))}
        </div>
      )}
    </div>
  );
}
