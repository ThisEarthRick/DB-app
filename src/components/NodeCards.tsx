import type { PointerEvent as ReactPointerEvent } from 'react';
import type { Association, Attribute, Entity, Inheritance, Note } from '../types';
import { ATTRIBUTE_TYPES } from '../types';
import { nodeSize } from '../lib/geometry';

function typeLabel(attribute: Attribute): string {
  const option = ATTRIBUTE_TYPES.find((t) => t.value === attribute.type);
  const base = option ? option.label : attribute.type;
  return attribute.size ? `${base} ${attribute.size}` : base;
}

interface CardProps {
  selected: boolean;
  onPointerDown: (event: ReactPointerEvent<HTMLDivElement>) => void;
}

export function EntityCard({ node, selected, onPointerDown, linkFirst }: CardProps & { node: Entity; linkFirst?: boolean }) {
  const size = nodeSize(node);
  return (
    <div
      className={`card entity ${selected ? 'selected' : ''} ${linkFirst ? 'link-first' : ''}`}
      style={{ left: node.x, top: node.y, width: size.width, height: size.height }}
      onPointerDown={onPointerDown}
    >
      <div className="card-head entity-head">
        <span className="card-glyph" aria-hidden="true">▭</span>
        <span className="card-name" title={node.name}>{node.name || 'Sans nom'}</span>
        {linkFirst && <span className="link-badge">1</span>}
      </div>
      <div className="card-body">
        {node.attributes.length === 0 ? (
          <div className="attr-row muted">Aucun attribut</div>
        ) : (
          node.attributes.map((attribute) => (
            <div className="attr-row" key={attribute.id}>
              <span className={`attr-name ${attribute.primary ? 'pk' : ''}`} title={typeLabel(attribute)}>
                {attribute.primary && <span className="key-dot" aria-hidden="true" />}
                {attribute.name || '—'}
              </span>
              <span className="attr-meta">
                {attribute.nullable && <span className="tag nullable">NULL</span>}
                {attribute.unique && <span className="tag unique">U</span>}
                <span className="attr-type">{typeLabel(attribute)}</span>
              </span>
            </div>
          ))
        )}
      </div>
    </div>
  );
}

export function AssociationCard({ node, selected, onPointerDown }: CardProps & { node: Association }) {
  const size = nodeSize(node);
  return (
    <div
      className={`card association ${selected ? 'selected' : ''}`}
      style={{ left: node.x, top: node.y, width: size.width, height: size.height }}
      onPointerDown={onPointerDown}
    >
      <div className="card-head assoc-head">
        <span className="card-glyph" aria-hidden="true">◇</span>
        <span className="card-name" title={node.name}>{node.name || 'Sans nom'}</span>
      </div>
      <div className="card-body">
        {node.attributes.length === 0 ? (
          <div className="attr-row muted">Association</div>
        ) : (
          node.attributes.map((attribute) => (
            <div className="attr-row" key={attribute.id}>
              <span className="attr-name" title={typeLabel(attribute)}>{attribute.name || '—'}</span>
              <span className="attr-meta">
                <span className="attr-type">{typeLabel(attribute)}</span>
              </span>
            </div>
          ))
        )}
      </div>
    </div>
  );
}

export function NoteCard({ node, selected, onPointerDown }: CardProps & { node: Note }) {
  const size = nodeSize(node);
  return (
    <div
      className={`card note ${selected ? 'selected' : ''}`}
      style={{ left: node.x, top: node.y, width: size.width, height: size.height }}
      onPointerDown={onPointerDown}
    >
      <div className="card-head note-head">
        <span className="card-glyph" aria-hidden="true">✎</span>
        <span className="card-name">Commentaire</span>
      </div>
      <div className="note-body">
        {node.text.trim().length > 0 ? (
          node.text
        ) : (
          <span className="note-placeholder">Écrivez votre commentaire dans le panneau Propriétés.</span>
        )}
      </div>
    </div>
  );
}

export function InheritanceCard({ node, selected, onPointerDown }: CardProps & { node: Inheritance }) {
  const size = nodeSize(node);
  return (
    <div
      className={`card inheritance ${selected ? 'selected' : ''}`}
      style={{ left: node.x, top: node.y, width: size.width, height: size.height }}
      onPointerDown={onPointerDown}
    >
      <div className="card-head inherit-head">
        <span className="card-glyph" aria-hidden="true">△</span>
        <span className="card-name">Héritage</span>
      </div>
      <div className="inherit-badges">
        <span className={`tag ${node.total ? 'total' : ''}`}>{node.total ? 'Total' : 'Partiel'}</span>
        <span className={`tag ${node.exclusive ? 'total' : ''}`}>{node.exclusive ? 'Exclusif' : 'Non exclusif'}</span>
      </div>
    </div>
  );
}
