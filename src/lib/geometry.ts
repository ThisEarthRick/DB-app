import type { Association, DiagramNode, Entity, Inheritance } from '../types';

export const ENTITY_WIDTH = 264;
export const ENTITY_HEADER = 46;
export const ENTITY_ROW = 26;
export const ENTITY_FOOTER = 10;

export const ASSOC_WIDTH = 232;
export const ASSOC_HEADER = 44;
export const ASSOC_ROW = 24;
export const ASSOC_FOOTER = 10;

export const INHERIT_WIDTH = 136;
export const INHERIT_HEIGHT = 78;

export const NOTE_WIDTH = 248;
export const NOTE_HEADER = 30;
export const NOTE_LINE = 18;
export const NOTE_PAD = 12;
const NOTE_CHARS_PER_LINE = 33;

export interface Size {
  width: number;
  height: number;
}

export interface Rect {
  x: number;
  y: number;
  width: number;
  height: number;
}

export function nodeSize(node: DiagramNode): Size {
  if (node.kind === 'entity') {
    return {
      width: ENTITY_WIDTH,
      height: ENTITY_HEADER + Math.max(1, node.attributes.length) * ENTITY_ROW + ENTITY_FOOTER,
    };
  }
  if (node.kind === 'association') {
    return {
      width: ASSOC_WIDTH,
      height: ASSOC_HEADER + Math.max(1, node.attributes.length) * ASSOC_ROW + ASSOC_FOOTER,
    };
  }
  if (node.kind === 'note') {
    return { width: NOTE_WIDTH, height: noteHeight(node.text) };
  }
  return { width: INHERIT_WIDTH, height: INHERIT_HEIGHT };
}

/** Estimated height of a note, from the number of wrapped lines. */
export function noteHeight(text: string): number {
  const value = text.trim().length > 0 ? text : 'Commentaire';
  const lines = value
    .split('\n')
    .reduce((total, line) => total + Math.max(1, Math.ceil(line.length / NOTE_CHARS_PER_LINE)), 0);
  return NOTE_HEADER + Math.min(40, Math.max(1, lines)) * NOTE_LINE + NOTE_PAD * 2;
}

export function rectOf(node: DiagramNode): Rect {
  const { width, height } = nodeSize(node);
  return { x: node.x, y: node.y, width, height };
}

export function centerOf(rect: Rect): { x: number; y: number } {
  return { x: rect.x + rect.width / 2, y: rect.y + rect.height / 2 };
}

/** Point of the rectangle border on the line that goes from its center to `target`. */
export function edgePoint(rect: Rect, target: { x: number; y: number }): { x: number; y: number } {
  const c = centerOf(rect);
  const dx = target.x - c.x;
  const dy = target.y - c.y;
  if (dx === 0 && dy === 0) return c;
  const tx = dx !== 0 ? rect.width / 2 / Math.abs(dx) : Number.POSITIVE_INFINITY;
  const ty = dy !== 0 ? rect.height / 2 / Math.abs(dy) : Number.POSITIVE_INFINITY;
  const t = Math.min(tx, ty);
  return { x: c.x + dx * t, y: c.y + dy * t };
}

export function rectsOverlap(a: Rect, b: Rect, gap = 0): boolean {
  return (
    a.x < b.x + b.width + gap &&
    a.x + a.width + gap > b.x &&
    a.y < b.y + b.height + gap &&
    a.y + a.height + gap > b.y
  );
}

export function boundingRect(nodes: DiagramNode[]): Rect | null {
  if (nodes.length === 0) return null;
  let minX = Number.POSITIVE_INFINITY;
  let minY = Number.POSITIVE_INFINITY;
  let maxX = Number.NEGATIVE_INFINITY;
  let maxY = Number.NEGATIVE_INFINITY;
  for (const node of nodes) {
    const r = rectOf(node);
    minX = Math.min(minX, r.x);
    minY = Math.min(minY, r.y);
    maxX = Math.max(maxX, r.x + r.width);
    maxY = Math.max(maxY, r.y + r.height);
  }
  return { x: minX, y: minY, width: maxX - minX, height: maxY - minY };
}

export type DiagramNodeKinds = Entity | Association | Inheritance;
