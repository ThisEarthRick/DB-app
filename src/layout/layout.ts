import type { Id, Schema } from '../types';
import { nodeSize, type Rect, rectOf } from '../lib/geometry';

export const MARGIN = 60;
const COL_GAP = 84;
const ROW_GAP = 190;
const COMPONENT_GAP = 130;
const CLEARANCE = 24;

interface Node {
  id: Id;
  x: number;
  y: number;
}

/**
 * Find the free position nearest to a start point. Walks rings around the start point
 * and returns the first spot where the box does not touch an existing box.
 */
export function nearestFreeSpot(
  placed: Rect[],
  startX: number,
  startY: number,
  width: number,
  height: number,
): { x: number; y: number } {
  const collides = (x: number, y: number): boolean =>
    placed.some((b) => x < b.x + b.width + CLEARANCE && x + width + CLEARANCE > b.x && y < b.y + b.height + CLEARANCE && y + height + CLEARANCE > b.y);

  if (!collides(startX, startY)) return { x: Math.round(startX), y: Math.round(startY) };

  for (let radius = 50; radius <= 6000; radius += 50) {
    const steps = 24;
    for (let i = 0; i < steps; i++) {
      const angle = (Math.PI * 2 * i) / steps;
      const x = startX + Math.cos(angle) * radius;
      const y = startY + Math.sin(angle) * radius;
      if (!collides(x, y)) return { x: Math.round(x), y: Math.round(y) };
    }
  }
  return { x: startX, y: startY + 80 };
}

/**
 * Layered layout: entities are grouped in rows by their distance in the relation graph.
 * Associations and inheritances are then placed in the nearest free gap, so nothing
 * stacks on top of another card.
 */
export function autoLayout(schema: Schema): Record<Id, { x: number; y: number }> {
  const positions: Record<Id, { x: number; y: number }> = {};
  const entityById = new Map(schema.entities.map((e) => [e.id, e]));

  const adjacency = new Map<Id, Set<Id>>();
  schema.entities.forEach((e) => adjacency.set(e.id, new Set()));
  const link = (a: Id, b: Id) => {
    if (a === b) return;
    const A = adjacency.get(a);
    const B = adjacency.get(b);
    if (A && B) {
      A.add(b);
      B.add(a);
    }
  };
  schema.associations.forEach((assoc) => {
    const ids = assoc.links.map((l) => l.entityId).filter((id) => entityById.has(id));
    ids.forEach((id, i) => ids.slice(i + 1).forEach((other) => link(id, other)));
  });
  schema.inheritances.forEach((inh) => inh.childIds.forEach((child) => link(inh.parentId, child)));

  const visited = new Set<Id>();
  const components: Id[][] = [];
  for (const entity of schema.entities) {
    if (visited.has(entity.id)) continue;
    const component: Id[] = [];
    const queue: Id[] = [entity.id];
    visited.add(entity.id);
    while (queue.length > 0) {
      const id = queue.shift() as Id;
      component.push(id);
      for (const neighbour of adjacency.get(id) ?? []) {
        if (!visited.has(neighbour)) {
          visited.add(neighbour);
          queue.push(neighbour);
        }
      }
    }
    components.push(component);
  }

  const blocks: Array<{ nodes: Array<{ id: Id; x: number; y: number }>; width: number; height: number }> = [];
  for (const component of components) {
    const degree = (id: Id) => adjacency.get(id)?.size ?? 0;
    const root = [...component].sort((a, b) => degree(b) - degree(a))[0];

    const layerOf = new Map<Id, number>([[root, 0]]);
    const queue: Id[] = [root];
    while (queue.length > 0) {
      const id = queue.shift() as Id;
      const depth = layerOf.get(id) ?? 0;
      for (const neighbour of adjacency.get(id) ?? []) {
        if (!layerOf.has(neighbour)) {
          layerOf.set(neighbour, depth + 1);
          queue.push(neighbour);
        }
      }
    }

    const layers: Id[][] = [];
    for (const id of component) {
      const depth = layerOf.get(id) ?? 0;
      if (!layers[depth]) layers[depth] = [];
      layers[depth].push(id);
    }

    const rows = layers.filter((row): row is Id[] => Array.isArray(row));
    const rowIndex = new Map<Id, number>();
    rows.forEach((row, index) => {
      if (index > 0) {
        const barycenter = (id: Id): number => {
          const neighbours = [...(adjacency.get(id) ?? [])]
            .map((n) => rowIndex.get(n))
            .filter((v): v is number => typeof v === 'number');
          if (neighbours.length === 0) return Number.MAX_SAFE_INTEGER;
          return neighbours.reduce((sum, v) => sum + v, 0) / neighbours.length;
        };
        row.sort((a, b) => barycenter(a) - barycenter(b));
      }
      row.forEach((id, i) => rowIndex.set(id, i));
    });

    // Pack the ordered entities into a compact grid: related entities stay close,
    // and the diagram does not become a very long single column.
    const sequence = rows.flat();
    const columns = Math.min(6, Math.max(2, Math.ceil(Math.sqrt(sequence.length))));
    const gridRows: Id[][] = [];
    for (let i = 0; i < sequence.length; i += columns) gridRows.push(sequence.slice(i, i + columns));

    const widths = gridRows.map((row) => {
      const total = row.reduce((sum, id) => sum + nodeSize(entityById.get(id)!).width, 0);
      return total + COL_GAP * Math.max(0, row.length - 1);
    });
    const maxWidth = widths.length > 0 ? Math.max(...widths) : 0;

    const blockNodes: Array<{ id: Id; x: number; y: number }> = [];
    let rowTop = 0;
    gridRows.forEach((row, index) => {
      const sizes = row.map((id) => nodeSize(entityById.get(id)!));
      const rowHeight = Math.max(...sizes.map((s) => s.height));
      let x = (maxWidth - widths[index]) / 2;
      row.forEach((id, i) => {
        blockNodes.push({ id, x: Math.round(x), y: Math.round(rowTop + (rowHeight - sizes[i].height) / 2) });
        x += sizes[i].width + COL_GAP;
      });
      rowTop += rowHeight;
      if (index < gridRows.length - 1) rowTop += ROW_GAP;
    });
    blocks.push({ nodes: blockNodes, width: maxWidth, height: rowTop });
  }

  // Independent groups are packed in rows: the diagram stays wide instead of
  // becoming one very tall strip.
  const TARGET_WIDTH = 2400;
  let cursorX = MARGIN;
  let cursorY = MARGIN;
  let rowsHeight = 0;
  for (const block of blocks) {
    if (cursorX > MARGIN && cursorX + block.width > TARGET_WIDTH) {
      cursorX = MARGIN;
      cursorY += rowsHeight + COMPONENT_GAP;
      rowsHeight = 0;
    }
    block.nodes.forEach((node) => {
      positions[node.id] = { x: cursorX + node.x, y: cursorY + node.y };
    });
    cursorX += block.width + COMPONENT_GAP;
    rowsHeight = Math.max(rowsHeight, block.height);
  }

  const placed: Rect[] = schema.entities
    .filter((entity) => positions[entity.id])
    .map((entity) => {
      const size = nodeSize(entity);
      return { x: positions[entity.id].x, y: positions[entity.id].y, width: size.width, height: size.height };
    });

  const centerOfEntity = (id: Id): { x: number; y: number } | null => {
    const entity = entityById.get(id);
    const pos = positions[id];
    if (!entity || !pos) return null;
    return { x: pos.x + nodeSize(entity).width / 2, y: pos.y + nodeSize(entity).height / 2 };
  };

  schema.inheritances.forEach((inh) => {
    const centers = [inh.parentId, ...inh.childIds]
      .map(centerOfEntity)
      .filter((c): c is { x: number; y: number } => c !== null);
    const center = centers.reduce((acc, c) => ({ x: acc.x + c.x, y: acc.y + c.y }), { x: 0, y: 0 });
    const cx = centers.length > 0 ? center.x / centers.length : MARGIN;
    const cy = centers.length > 0 ? center.y / centers.length : MARGIN;
    const size = nodeSize(inh);
    const spot = nearestFreeSpot(placed, cx - size.width / 2, cy - size.height / 2, size.width, size.height);
    positions[inh.id] = spot;
    placed.push({ x: spot.x, y: spot.y, width: size.width, height: size.height });
  });

  schema.associations.forEach((assoc) => {
    const centers = assoc.links
      .map((l) => centerOfEntity(l.entityId))
      .filter((c): c is { x: number; y: number } => c !== null);
    const cx = centers.length > 0 ? centers.reduce((s, c) => s + c.x, 0) / centers.length : MARGIN;
    const cy = centers.length > 0 ? centers.reduce((s, c) => s + c.y, 0) / centers.length : cursorY;
    const size = nodeSize(assoc);
    const spot = nearestFreeSpot(placed, cx - size.width / 2, cy - size.height / 2, size.width, size.height);
    positions[assoc.id] = spot;
    placed.push({ x: spot.x, y: spot.y, width: size.width, height: size.height });
  });

  // Notes stay close to where the user put them, but never under another card.
  schema.notes.forEach((note) => {
    const size = nodeSize(note);
    const startX = Number.isFinite(note.x) ? note.x : MARGIN;
    const startY = Number.isFinite(note.y) ? note.y : MARGIN;
    const spot = nearestFreeSpot(placed, startX, startY, size.width, size.height);
    positions[note.id] = spot;
    placed.push({ x: spot.x, y: spot.y, width: size.width, height: size.height });
  });

  // Bring the whole diagram back to the top-left margin.
  const all = Object.values(positions);
  if (all.length > 0) {
    const minX = Math.min(...all.map((p) => p.x));
    const minY = Math.min(...all.map((p) => p.y));
    const shiftX = MARGIN - minX;
    const shiftY = MARGIN - minY;
    if (shiftX !== 0 || shiftY !== 0) {
      for (const key of Object.keys(positions)) {
        positions[key] = { x: positions[key].x + shiftX, y: positions[key].y + shiftY };
      }
    }
  }

  return positions;
}

export function withAutoLayout(schema: Schema): Schema {
  const positions = autoLayout(schema);
  const apply = <T extends { id: Id; x: number; y: number }>(node: T): T => {
    const pos = positions[node.id];
    return pos ? { ...node, x: pos.x, y: pos.y } : node;
  };
  return {
    ...schema,
    entities: schema.entities.map(apply),
    associations: schema.associations.map(apply),
    inheritances: schema.inheritances.map(apply),
    notes: schema.notes.map(apply),
  };
}

/** Free position for a brand new card, below the current diagram. */
export function findFreePosition(schema: Schema, width: number, height: number): { x: number; y: number } {
  const nodes = [...schema.entities, ...schema.associations, ...schema.inheritances, ...schema.notes];
  if (nodes.length === 0) return { x: MARGIN, y: MARGIN };
  const boxes = nodes.map(rectOf);
  const minX = Math.min(...boxes.map((b) => b.x));
  const maxX = Math.max(...boxes.map((b) => b.x + b.width));
  const maxY = Math.max(...boxes.map((b) => b.y + b.height));
  return nearestFreeSpot(boxes, (minX + maxX) / 2 - width / 2, maxY + 90, width, height);
}

export function freeSpotNearNode(schema: Schema, center: { x: number; y: number }, width: number, height: number): { x: number; y: number } {
  const nodes = [...schema.entities, ...schema.associations, ...schema.inheritances, ...schema.notes];
  const boxes = nodes.map(rectOf);
  return nearestFreeSpot(boxes, center.x - width / 2, center.y - height / 2, width, height);
}
