import type { Association, Attribute, Cardinality, Entity, Id, Inheritance, Note, Schema } from '../types';
import { emptySchema } from '../types';
import { uid } from '../lib/utils';
import { ASSOC_HEADER, ASSOC_ROW, ASSOC_FOOTER, ASSOC_WIDTH, ENTITY_FOOTER, ENTITY_HEADER, ENTITY_ROW, ENTITY_WIDTH, nodeSize, rectOf } from '../lib/geometry';
import { findFreePosition, freeSpotNearNode, withAutoLayout } from '../layout/layout';
import { createSampleSchema } from '../model/sample';

const STORAGE_KEY = 'mcd-mld-studio-schema-v1';
const HISTORY_LIMIT = 80;

export type OwnerKind = 'entity' | 'association';

export type Action =
  | { type: 'select'; id: Id | null }
  | { type: 'add_entity' }
  | { type: 'create_association'; entityIds: [Id, Id] }
  | { type: 'add_inheritance' }
  | { type: 'add_note' }
  | { type: 'update_note'; id: Id; patch: Partial<Note>; history?: boolean }
  | { type: 'update_entity'; id: Id; patch: Partial<Entity> }
  | { type: 'update_association'; id: Id; patch: Partial<Association> }
  | { type: 'update_inheritance'; id: Id; patch: Partial<Inheritance> }
  | { type: 'add_attribute'; ownerKind: OwnerKind; ownerId: Id }
  | { type: 'update_attribute'; ownerId: Id; attrId: Id; patch: Partial<Attribute> }
  | { type: 'remove_attribute'; ownerId: Id; attrId: Id }
  | { type: 'add_link'; assocId: Id; entityId: Id }
  | { type: 'set_cardinality'; assocId: Id; entityId: Id; cardinality: Cardinality }
  | { type: 'remove_link'; assocId: Id; entityId: Id }
  | { type: 'delete_node'; id: Id }
  | { type: 'move_node'; id: Id; x: number; y: number }
  | { type: 'auto_layout' }
  | { type: 'set_schema_name'; name: string }
  | { type: 'load'; schema: Schema }
  | { type: 'new_schema' }
  | { type: 'undo' }
  | { type: 'redo' };

export interface State {
  schema: Schema;
  past: Schema[];
  future: Schema[];
  selectedId: Id | null;
}

function isValidSchema(value: unknown): value is Schema {
  if (!value || typeof value !== 'object') return false;
  const candidate = value as Partial<Schema>;
  return Array.isArray(candidate.entities) && Array.isArray(candidate.associations) && Array.isArray(candidate.inheritances);
}

export function loadSchemaFromStorage(): Schema {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed: unknown = JSON.parse(raw);
      if (isValidSchema(parsed)) return { ...parsed, notes: Array.isArray(parsed.notes) ? parsed.notes : [] };
    }
  } catch {
    // Ignore broken storage and fall back to the demo schema.
  }
  return createSampleSchema();
}

export function saveSchemaToStorage(schema: Schema): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(schema));
  } catch {
    // Storage full or disabled: the app keeps working in memory.
  }
}

export function createInitialState(): State {
  return { schema: loadSchemaFromStorage(), past: [], future: [], selectedId: null };
}

function commit(state: State, schema: Schema, selectedId: Id | null = state.selectedId): State {
  return {
    schema,
    selectedId,
    past: [...state.past, state.schema].slice(-HISTORY_LIMIT),
    future: [],
  };
}

function newAttribute(index: number, primary = false): Attribute {
  return {
    id: uid(),
    name: primary ? 'id' : `attribut_${index}`,
    type: primary ? 'integer' : 'varchar',
    size: primary ? undefined : '255',
    primary,
    nullable: false,
    unique: false,
    autoIncrement: primary,
  };
}

const ASSOC_EMPTY_SIZE = {
  width: ASSOC_WIDTH,
  height: ASSOC_HEADER + ASSOC_ROW + ASSOC_FOOTER,
};

function updateAttributes(schema: Schema, ownerId: Id, update: (attributes: Attribute[]) => Attribute[]): Schema {
  const isEntity = schema.entities.some((e) => e.id === ownerId);
  if (isEntity) {
    return { ...schema, entities: schema.entities.map((e) => (e.id === ownerId ? { ...e, attributes: update(e.attributes) } : e)) };
  }
  return {
    ...schema,
    associations: schema.associations.map((a) => (a.id === ownerId ? { ...a, attributes: update(a.attributes) } : a)),
  };
}

export function reducer(state: State, action: Action): State {
  switch (action.type) {
    case 'select':
      return { ...state, selectedId: action.id };

    case 'add_entity': {
      const position = findFreePosition(state.schema, ENTITY_WIDTH, ENTITY_HEADER + ENTITY_ROW + ENTITY_FOOTER);
      const entity: Entity = {
        id: uid(),
        kind: 'entity',
        name: `Entité ${state.schema.entities.length + 1}`,
        x: position.x,
        y: position.y,
        attributes: [newAttribute(1, true)],
      };
      return commit(state, { ...state.schema, entities: [...state.schema.entities, entity] }, entity.id);
    }

    case 'create_association': {
      const [firstId, secondId] = action.entityIds;
      const first = state.schema.entities.find((e) => e.id === firstId);
      const second = state.schema.entities.find((e) => e.id === secondId);
      if (!first || !second || first.id === second.id) return state;
      const center = { x: (first.x + second.x) / 2, y: (first.y + second.y) / 2 };
      const position = freeSpotNearNode(state.schema, center, ASSOC_EMPTY_SIZE.width, ASSOC_EMPTY_SIZE.height);
      const association: Association = {
        id: uid(),
        kind: 'association',
        name: `Association ${state.schema.associations.length + 1}`,
        x: position.x,
        y: position.y,
        links: [
          { entityId: first.id, cardinality: '0,1' },
          { entityId: second.id, cardinality: '0,n' },
        ],
        attributes: [],
      };
      return commit(state, { ...state.schema, associations: [...state.schema.associations, association] }, association.id);
    }

    case 'add_inheritance': {
      const entities = state.schema.entities;
      if (entities.length < 2) return state;
      const parent = entities.find((e) => e.id === state.selectedId) ?? entities[0];
      const child = entities.find((e) => e.id !== parent.id) ?? entities[1];
      const center = { x: (parent.x + child.x) / 2, y: (parent.y + child.y) / 2 };
      const size = nodeSize({ id: '', kind: 'inheritance', name: '', x: 0, y: 0, parentId: parent.id, childIds: [child.id], total: true, exclusive: true } as Inheritance);
      const position = freeSpotNearNode(state.schema, center, size.width, size.height);
      const inheritance: Inheritance = {
        id: uid(),
        kind: 'inheritance',
        name: `Héritage ${state.schema.inheritances.length + 1}`,
        x: position.x,
        y: position.y,
        parentId: parent.id,
        childIds: [child.id],
        total: true,
        exclusive: true,
      };
      return commit(state, { ...state.schema, inheritances: [...state.schema.inheritances, inheritance] }, inheritance.id);
    }

    case 'add_note': {
      const noteSize = nodeSize({ id: '', kind: 'note', x: 0, y: 0, text: '' } as Note);
      const position = findFreePosition(state.schema, noteSize.width, noteSize.height);
      const note: Note = { id: uid(), kind: 'note', x: position.x, y: position.y, text: '' };
      return commit(state, { ...state.schema, notes: [...state.schema.notes, note] }, note.id);
    }

    case 'update_note': {
      const schema: Schema = {
        ...state.schema,
        notes: state.schema.notes.map((note) => (note.id === action.id ? { ...note, ...action.patch } : note)),
      };
      return action.history === false ? { ...state, schema } : commit(state, schema);
    }

    case 'update_entity':
      return commit(state, {
        ...state.schema,
        entities: state.schema.entities.map((e) => (e.id === action.id ? { ...e, ...action.patch } : e)),
      });

    case 'update_association':
      return commit(state, {
        ...state.schema,
        associations: state.schema.associations.map((a) => (a.id === action.id ? { ...a, ...action.patch } : a)),
      });

    case 'update_inheritance':
      return commit(state, {
        ...state.schema,
        inheritances: state.schema.inheritances.map((i) => (i.id === action.id ? { ...i, ...action.patch } : i)),
      });

    case 'add_attribute': {
      const schema = updateAttributes(state.schema, action.ownerId, (attributes) => [
        ...attributes,
        newAttribute(attributes.length + 1, false),
      ]);
      return commit(state, schema);
    }

    case 'update_attribute': {
      const schema = updateAttributes(state.schema, action.ownerId, (attributes) =>
        attributes.map((a) => (a.id === action.attrId ? { ...a, ...action.patch } : a)),
      );
      return commit(state, schema);
    }

    case 'remove_attribute': {
      const schema = updateAttributes(state.schema, action.ownerId, (attributes) => attributes.filter((a) => a.id !== action.attrId));
      return commit(state, schema);
    }

    case 'add_link': {
      if (state.schema.associations.some((a) => a.id === action.assocId && a.links.some((l) => l.entityId === action.entityId))) return state;
      return commit(state, {
        ...state.schema,
        associations: state.schema.associations.map((a) =>
          a.id === action.assocId ? { ...a, links: [...a.links, { entityId: action.entityId, cardinality: '0,1' }] } : a,
        ),
      });
    }

    case 'set_cardinality':
      return commit(state, {
        ...state.schema,
        associations: state.schema.associations.map((a) =>
          a.id === action.assocId
            ? { ...a, links: a.links.map((l) => (l.entityId === action.entityId ? { ...l, cardinality: action.cardinality } : l)) }
            : a,
        ),
      });

    case 'remove_link':
      return commit(state, {
        ...state.schema,
        associations: state.schema.associations.map((a) =>
          a.id === action.assocId ? { ...a, links: a.links.filter((l) => l.entityId !== action.entityId) } : a,
        ),
      });

    case 'delete_node': {
      const schema: Schema = {
        ...state.schema,
        entities: state.schema.entities.filter((e) => e.id !== action.id),
        associations: state.schema.associations
          .filter((a) => a.id !== action.id)
          .map((a) => ({ ...a, links: a.links.filter((l) => l.entityId !== action.id) }))
          .filter((a) => a.links.length >= 2),
        inheritances: state.schema.inheritances
          .filter((i) => i.id !== action.id && i.parentId !== action.id)
          .map((i) => ({ ...i, childIds: i.childIds.filter((c) => c !== action.id) }))
          .filter((i) => i.childIds.length > 0),
        notes: state.schema.notes.filter((note) => note.id !== action.id),
      };
      return commit(state, schema, null);
    }

    case 'move_node': {
      const move = <T extends { id: Id; x: number; y: number }>(node: T): T =>
        node.id === action.id ? { ...node, x: action.x, y: action.y } : node;
      return {
        ...state,
        schema: {
          ...state.schema,
          entities: state.schema.entities.map(move),
          associations: state.schema.associations.map(move),
          inheritances: state.schema.inheritances.map(move),
          notes: state.schema.notes.map(move),
        },
      };
    }

    case 'auto_layout':
      return commit(state, withAutoLayout(state.schema));

    case 'set_schema_name':
      return commit(state, { ...state.schema, name: action.name });

    case 'load':
      return commit(state, action.schema, null);

    case 'new_schema':
      return commit(state, emptySchema(), null);

    case 'undo': {
      if (state.past.length === 0) return state;
      const previous = state.past[state.past.length - 1];
      return {
        schema: previous,
        selectedId: null,
        past: state.past.slice(0, -1),
        future: [state.schema, ...state.future].slice(0, HISTORY_LIMIT),
      };
    }

    case 'redo': {
      if (state.future.length === 0) return state;
      const next = state.future[0];
      return {
        schema: next,
        selectedId: null,
        past: [...state.past, state.schema].slice(-HISTORY_LIMIT),
        future: state.future.slice(1),
      };
    }

    default:
      return state;
  }
}

export function allNodes(schema: Schema) {
  return [...schema.entities, ...schema.associations, ...schema.inheritances, ...schema.notes];
}

export { rectOf };
