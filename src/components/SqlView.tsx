import { useMemo, useState } from 'react';
import type { Schema } from '../types';
import { buildMld } from '../model/mld';
import { DIALECTS, generateSql, type SqlDialect } from '../model/sql';
import { cleanIdentifier, downloadFile } from '../lib/utils';

export function SqlView({ schema }: { schema: Schema }) {
  const [dialect, setDialect] = useState<SqlDialect>('postgres');
  const [copied, setCopied] = useState(false);
  const mld = useMemo(() => buildMld(schema), [schema]);
  const sql = useMemo(() => generateSql(mld, dialect), [mld, dialect]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(sql);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    } catch {
      const area = document.createElement('textarea');
      area.value = sql;
      document.body.appendChild(area);
      area.select();
      document.execCommand('copy');
      area.remove();
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    }
  };

  const download = () => {
    const base = cleanIdentifier(schema.name || 'schema', 'schema').toLowerCase();
    downloadFile(`${base}.sql`, sql, 'text/plain');
  };

  return (
    <div className="panel-view">
      <div className="view-head">
        <div>
          <h2>Script SQL</h2>
          <p className="hint">Le script est créé à partir du MLD. Choisissez votre moteur, puis copiez ou téléchargez le fichier.</p>
        </div>
        <div className="sql-actions">
          <select className="select" value={dialect} aria-label="Moteur SQL" onChange={(event) => setDialect(event.target.value as SqlDialect)}>
            {DIALECTS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
          <button type="button" className="btn" onClick={copy}>
            {copied ? 'Copié !' : 'Copier'}
          </button>
          <button type="button" className="btn primary" onClick={download}>
            Télécharger .sql
          </button>
        </div>
      </div>

      <pre className="code-block">
        <code>{sql}</code>
      </pre>
    </div>
  );
}
