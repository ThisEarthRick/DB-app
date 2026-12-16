import { useCallback, useEffect, useRef, useState } from 'react';
import type { Dispatch, PointerEvent as ReactPointerEvent, ReactNode } from 'react';
import type { Association, DiagramNode, Entity, Inheritance, Note, Schema } from '../types';
import type { Action } from '../state/store';
import { boundingRect, centerOf, edgePoint, nodeSize, rectOf } from '../lib/geometry';
import { AssociationCard, EntityCard, InheritanceCard, NoteCard } from './NodeCards';

interface Props {
  schema: Schema;
  selectedId: string | null;
  dispatch: Dispatch<Action>;
  fitKey?: number;
  linkMode?: boolean;
  linkFirstId?: string | null;
  onPickEntity?: (entityId: string) => void;
  onCancelLink?: () => void;
}

interface ViewState {
  x: number;
  y: number;
  zoom: number;
}

const MIN_ZOOM = 0.25;
const MAX_ZOOM = 2.2;

function clampZoom(value: number): number {
  return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, value));
}

export function DiagramCanvas({
  schema,
  selectedId,
  dispatch,
  fitKey = 0,
  linkMode = false,
  linkFirstId = null,
  onPickEntity,
  onCancelLink,
}: Props) {
  const viewportRef = useRef<HTMLDivElement>(null);
  const [view, setView] = useState<ViewState>({ x: 48, y: 48, zoom: 1 });

  const fit = useCallback(() => {
    const element = viewportRef.current;
    const nodes: DiagramNode[] = [...schema.entities, ...schema.associations, ...schema.inheritances, ...schema.notes];
    if (!element || nodes.length === 0) {
      setView({ x: 48, y: 48, zoom: 1 });
      return;
    }
    const box = boundingRect(nodes);
    if (!box) return;
    const padding = 56;
    const width = element.clientWidth;
    const height = element.clientHeight;
    const zoom = clampZoom(Math.min(1.1, (width - padding * 2) / Math.max(box.width, 1), (height - padding * 2) / Math.max(box.height, 1)));
    setView({
      zoom,
      x: (width - box.width * zoom) / 2 - box.x * zoom,
      y: (height - box.height * zoom) / 2 - box.y * zoom,
    });
  }, [schema.entities, schema.associations, schema.inheritances, schema.notes]);

  const fitRef = useRef(fit);
  fitRef.current = fit;

  useEffect(() => {
    fitRef.current();
  }, [fitKey]);

  const schemaRef = useRef(schema);
  schemaRef.current = schema;

  // When a new card is selected (for example after adding it), bring it into view.
  useEffect(() => {
    const element = viewportRef.current;
    if (!selectedId || !element) return;
    const current = schemaRef.current;
    const node = [...current.entities, ...current.associations, ...current.inheritances, ...current.notes].find((item) => item.id === selectedId);
    if (!node) return;
    const size = nodeSize(node);
    const margin = 48;
    setView((view) => {
      const left = node.x * view.zoom + view.x;
      const top = node.y * view.zoom + view.y;
      const right = left + size.width * view.zoom;
      const bottom = top + size.height * view.zoom;
      let dx = 0;
      let dy = 0;
      if (left < margin) dx = margin - left;
      else if (right > element.clientWidth - margin) dx = element.clientWidth - margin - right;
      if (top < margin) dy = margin - top;
      else if (bottom > element.clientHeight - margin) dy = element.clientHeight - margin - bottom;
      if (dx === 0 && dy === 0) return view;
      return { ...view, x: view.x + dx, y: view.y + dy };
    });
  }, [selectedId]);

  useEffect(() => {
    const element = viewportRef.current;
    if (!element) return;
    const onWheel = (event: WheelEvent) => {
      event.preventDefault();
      if (event.ctrlKey || event.metaKey) {
        const rect = element.getBoundingClientRect();
        const px = event.clientX - rect.left;
        const py = event.clientY - rect.top;
        setView((current) => {
          const zoom = clampZoom(current.zoom * (event.deltaY < 0 ? 1.1 : 1 / 1.1));
          const ratio = zoom / current.zoom;
          return { zoom, x: px - (px - current.x) * ratio, y: py - (py - current.y) * ratio };
        });
      } else {
        setView((current) => ({ ...current, x: current.x - event.deltaX, y: current.y - event.deltaY }));
      }
    };
    element.addEventListener('wheel', onWheel, { passive: false });
    return () => element.removeEventListener('wheel', onWheel);
  }, []);

  const zoomAtCenter = (factor: number) => {
    const element = viewportRef.current;
    if (!element) return;
    const px = element.clientWidth / 2;
    const py = element.clientHeight / 2;
    setView((current) => {
      const zoom = clampZoom(current.zoom * factor);
      const ratio = zoom / current.zoom;
      return { zoom, x: px - (px - current.x) * ratio, y: py - (py - current.y) * ratio };
    });
  };

  const startNodeDrag = (event: ReactPointerEvent<HTMLDivElement>, node: DiagramNode) => {
    if (event.button !== 0) return;
    event.stopPropagation();
    if (linkMode) {
      // Linking mode: a click picks the entity instead of selecting or dragging it.
      if (node.kind === 'entity') onPickEntity?.(node.id);
      return;
    }
    dispatch({ type: 'select', id: node.id });
    const startX = event.clientX;
    const startY = event.clientY;
    const originX = node.x;
    const originY = node.y;
    const zoom = view.zoom;
    let moved = false;

    const onMove = (moveEvent: PointerEvent) => {
      const dx = (moveEvent.clientX - startX) / zoom;
      const dy = (moveEvent.clientY - startY) / zoom;
      if (!moved && Math.abs(dx) + Math.abs(dy) < 3) return;
      moved = true;
      dispatch({ type: 'move_node', id: node.id, x: Math.round(originX + dx), y: Math.round(originY + dy) });
    };
    const onUp = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
      window.removeEventListener('pointercancel', onUp);
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
    window.addEventListener('pointercancel', onUp);
  };

  const startPan = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (event.button !== 0 && event.button !== 1) return;
    if (event.target !== event.currentTarget) return;
    dispatch({ type: 'select', id: null });
    const startX = event.clientX;
    const startY = event.clientY;
    const originX = view.x;
    const originY = view.y;
    const onMove = (moveEvent: PointerEvent) => {
      setView((current) => ({ ...current, x: originX + moveEvent.clientX - startX, y: originY + moveEvent.clientY - startY }));
    };
    const onUp = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
  };

  const entityById = new Map<string, Entity>(schema.entities.map((entity) => [entity.id, entity]));
  const linkElements: ReactNode[] = [];

  schema.associations.forEach((association) => {
    const associationRect = rectOf(association);
    const associationCenter = centerOf(associationRect);
    const isSelected = selectedId === association.id;
    association.links.forEach((link) => {
      const entity = entityById.get(link.entityId);
      if (!entity) return;
      const entityRect = rectOf(entity);
      const entityCenter = centerOf(entityRect);
      const from = edgePoint(entityRect, associationCenter);
      const to = edgePoint(associationRect, entityCenter);
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const length = Math.hypot(dx, dy) || 1;
      const labelX = from.x + (dx / length) * 34;
      const labelY = from.y + (dy / length) * 34;
      linkElements.push(
        <line
          key={`${association.id}-${link.entityId}-line`}
          x1={from.x}
          y1={from.y}
          x2={to.x}
          y2={to.y}
          className={isSelected ? 'link selected' : 'link'}
        />,
      );
      linkElements.push(
        <text
          key={`${association.id}-${link.entityId}-card`}
          x={labelX}
          y={labelY}
          textAnchor="middle"
          dominantBaseline="middle"
          className={isSelected ? 'link-cardinality selected' : 'link-cardinality'}
        >
          {link.cardinality}
        </text>,
      );
    });
  });

  schema.inheritances.forEach((inheritance) => {
    const inheritanceRect = rectOf(inheritance);
    const center = centerOf(inheritanceRect);
    const isSelected = selectedId === inheritance.id;
    const parent = entityById.get(inheritance.parentId);
    if (parent) {
      const parentRect = rectOf(parent);
      const from = edgePoint(parentRect, center);
      const to = edgePoint(inheritanceRect, centerOf(parentRect));
      linkElements.push(
        <line key={`${inheritance.id}-parent`} x1={from.x} y1={from.y} x2={to.x} y2={to.y} className={isSelected ? 'link selected' : 'link'} />,
      );
    }
    inheritance.childIds.forEach((childId) => {
      const child = entityById.get(childId);
      if (!child) return;
      const childRect = rectOf(child);
      const from = edgePoint(inheritanceRect, centerOf(childRect));
      const to = edgePoint(childRect, center);
      linkElements.push(
        <line key={`${inheritance.id}-${childId}`} x1={from.x} y1={from.y} x2={to.x} y2={to.y} className={isSelected ? 'link selected' : 'link'} />,
      );
    });
  });

  return (
    <div className={`viewport ${linkMode ? 'linking' : ''}`} ref={viewportRef} onPointerDown={startPan}>
      {linkMode && (
        <div className="link-banner" role="status">
          <span className="link-banner-dot" aria-hidden="true" />
          <span>{linkFirstId ? 'Cliquez sur la deuxième entité.' : 'Cliquez sur la première entité à relier.'}</span>
          <button type="button" className="link-banner-cancel" onClick={onCancelLink}>
            Annuler
          </button>
        </div>
      )}
      <div
        className="world"
        style={{ transform: `translate(${view.x}px, ${view.y}px) scale(${view.zoom})` }}
        onPointerDown={(event) => {
          if (event.target === event.currentTarget) dispatch({ type: 'select', id: null });
        }}
      >
        <svg className="links" width={1} height={1} aria-hidden="true">
          {linkElements}
        </svg>

        {schema.associations.map((association: Association) => (
          <AssociationCard
            key={association.id}
            node={association}
            selected={selectedId === association.id}
            onPointerDown={(event) => startNodeDrag(event, association)}
          />
        ))}

        {schema.inheritances.map((inheritance: Inheritance) => (
          <InheritanceCard
            key={inheritance.id}
            node={inheritance}
            selected={selectedId === inheritance.id}
            onPointerDown={(event) => startNodeDrag(event, inheritance)}
          />
        ))}

        {schema.notes.map((note: Note) => (
          <NoteCard
            key={note.id}
            node={note}
            selected={selectedId === note.id}
            onPointerDown={(event) => startNodeDrag(event, note)}
          />
        ))}

        {schema.entities.map((entity: Entity) => (
          <EntityCard
            key={entity.id}
            node={entity}
            selected={selectedId === entity.id}
            linkFirst={linkFirstId === entity.id}
            onPointerDown={(event) => startNodeDrag(event, entity)}
          />
        ))}
      </div>

      {schema.entities.length === 0 && schema.associations.length === 0 && schema.notes.length === 0 && (
        <div className="canvas-empty">
          <h2>Commencez votre modèle</h2>
          <p>Ajoutez une entité avec le bouton « Entité », puis reliez vos entités avec une association.</p>
        </div>
      )}

      <div className="canvas-tools">
        <button type="button" className="tool" title="Zoom arrière" onClick={() => zoomAtCenter(1 / 1.15)}>−</button>
        <span className="zoom-label">{Math.round(view.zoom * 100)}%</span>
        <button type="button" className="tool" title="Zoom avant" onClick={() => zoomAtCenter(1.15)}>+</button>
        <button type="button" className="tool wide" title="Recadrer le diagramme" onClick={fit}>Recadrer</button>
      </div>
    </div>
  );
}
