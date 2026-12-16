export type Id = string;

export type AttributeType =
  | 'integer'
  | 'bigint'
  | 'decimal'
  | 'boolean'
  | 'date'
  | 'datetime'
  | 'text'
  | 'varchar'
  | 'uuid'
  | 'json';

export interface TypeOption {
  value: AttributeType;
  label: string;
  size?: string;
}

export const ATTRIBUTE_TYPES: TypeOption[] = [
  { value: 'integer', label: 'Entier' },
  { value: 'bigint', label: 'Grand entier' },
  { value: 'decimal', label: 'Décimal', size: '10,2' },
  { value: 'boolean', label: 'Booléen' },
  { value: 'date', label: 'Date' },
  { value: 'datetime', label: 'Date et heure' },
  { value: 'text', label: 'Texte long' },
  { value: 'varchar', label: 'Texte', size: '255' },
  { value: 'uuid', label: 'UUID' },
  { value: 'json', label: 'JSON' },
];

export interface Attribute {
  id: Id;
  name: string;
  type: AttributeType;
  size?: string;
  primary?: boolean;
  nullable?: boolean;
  unique?: boolean;
  autoIncrement?: boolean;
}

export type Cardinality = '0,1' | '1,1' | '0,n' | '1,n';

export const CARDINALITIES: Cardinality[] = ['0,1', '1,1', '0,n', '1,n'];

export interface Entity {
  id: Id;
  kind: 'entity';
  name: string;
  x: number;
  y: number;
  attributes: Attribute[];
  comment?: string;
}

export interface AssociationLink {
  entityId: Id;
  cardinality: Cardinality;
}

export interface Association {
  id: Id;
  kind: 'association';
  name: string;
  x: number;
  y: number;
  links: AssociationLink[];
  attributes: Attribute[];
  comment?: string;
}

export interface Inheritance {
  id: Id;
  kind: 'inheritance';
  name: string;
  x: number;
  y: number;
  parentId: Id;
  childIds: Id[];
  total: boolean;
  exclusive: boolean;
}

export interface Note {
  id: Id;
  kind: 'note';
  x: number;
  y: number;
  text: string;
}

export type DiagramNode = Entity | Association | Inheritance | Note;

export interface Schema {
  version: 1;
  name: string;
  entities: Entity[];
  associations: Association[];
  inheritances: Inheritance[];
  notes: Note[];
}

export function emptySchema(name = 'Nouveau schéma'): Schema {
  return { version: 1, name, entities: [], associations: [], inheritances: [], notes: [] };
}

export function isEntity(node: DiagramNode): node is Entity {
  return node.kind === 'entity';
}

export function isAssociation(node: DiagramNode): node is Association {
  return node.kind === 'association';
}

export function isInheritance(node: DiagramNode): node is Inheritance {
  return node.kind === 'inheritance';
}

export function isNote(node: DiagramNode): node is Note {
  return node.kind === 'note';
}
