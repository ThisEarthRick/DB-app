import type { Attribute, AttributeType, Entity, Id, Schema } from '../types';
import { cleanIdentifier, snakeName, uid, uniqueName } from '../lib/utils';

export interface MldColumn {
  id: string;
  name: string;
  type: AttributeType;
  size?: string;
  nullable: boolean;
  unique: boolean;
  primary: boolean;
  autoIncrement: boolean;
  inherited?: boolean;
  source: string;
  /** Foreign key, resolved to a real table after the whole model is built. */
  fk?: { entityId: Id; columnName: string };
  references?: { tableId: Id; tableName: string; columnName: string };
}

export interface MldTable {
  id: Id;
  name: string;
  label: string;
  source: string;
  comment?: string;
  columns: MldColumn[];
}

export interface MldIssue {
  level: 'error' | 'warning';
  message: string;
  nodeId?: Id;
}

export interface Mld {
  tables: MldTable[];
  issues: MldIssue[];
}

export interface GeneratedMld {
  mld: Mld;
  tableByEntity: Map<Id, MldTable>;
}

function columnFromAttribute(attr: Attribute, source: string): MldColumn {
  return {
    id: `col_${uid()}`,
    name: cleanIdentifier(attr.name, 'colonne'),
    type: attr.type,
    size: attr.size,
    nullable: Boolean(attr.nullable),
    unique: Boolean(attr.unique),
    primary: Boolean(attr.primary),
    autoIncrement: Boolean(attr.autoIncrement),
    source,
  };
}

function hasColumn(table: MldTable, name: string): boolean {
  return table.columns.some((c) => c.name.toLowerCase() === name.toLowerCase());
}

function uniqueColumnName(table: MldTable, base: string): string {
  let name = cleanIdentifier(base, 'colonne');
  let i = 2;
  while (hasColumn(table, name)) {
    name = `${cleanIdentifier(base, 'colonne')}_${i}`;
    i++;
  }
  return name;
}

export function buildMld(schema: Schema): Mld {
  const issues: MldIssue[] = [];
  const entityById = new Map(schema.entities.map((e) => [e.id, e]));
  const inheritancesOf = (entityId: Id) => schema.inheritances.filter((i) => i.childIds.includes(entityId));

  const inheritsByParent = new Map<Id, number>();
  schema.inheritances.forEach((i) => inheritsByParent.set(i.parentId, (inheritsByParent.get(i.parentId) ?? 0) + 1));

  // An entity is abstract when every inheritance where it is the parent is total and exclusive.
  const abstract = new Set<Id>();
  for (const [parentId, count] of inheritsByParent) {
    const list = schema.inheritances.filter((i) => i.parentId === parentId);
    if (count > 0 && list.every((i) => i.total && i.exclusive)) abstract.add(parentId);
  }

  const tables: MldTable[] = [];
  const tableByEntity = new Map<Id, MldTable>();
  const usedTableNames = new Set<string>();

  const makeTable = (baseName: string, source: string, comment?: string): MldTable => {
    const name = uniqueName(baseName, usedTableNames, 'table');
    const table: MldTable = {
      id: `tbl_${uid()}`,
      name,
      label: baseName.trim() || name,
      source,
      comment,
      columns: [],
    };
    tables.push(table);
    return table;
  };

  function columnsForEntity(entityId: Id): MldColumn[] {
    const ordered: MldColumn[] = [];
    const indexByName = new Map<string, number>();
    const seen = new Set<Id>();

    const addAttributes = (entity: { name: string; attributes: Attribute[] }, inherited: boolean, includeAll: boolean) => {
      for (const attr of entity.attributes) {
        // An ancestor that keeps its own table only shares its identifier: the
        // child reuses those columns as primary key and foreign key.
        if (!includeAll && !attr.primary) continue;
        const column = columnFromAttribute(attr, inherited ? `Hérité de ${entity.name}` : `Entité ${entity.name}`);
        if (inherited) column.inherited = true;
        const key = column.name.toLowerCase();
        const existing = indexByName.get(key);
        if (existing !== undefined) {
          if (!inherited) ordered[existing] = column;
          continue;
        }
        indexByName.set(key, ordered.length);
        ordered.push(column);
      }
    };

    const visit = (id: Id) => {
      if (seen.has(id)) return;
      seen.add(id);
      for (const inh of inheritancesOf(id)) {
        if (entityById.has(inh.parentId)) visit(inh.parentId);
      }
      const entity = entityById.get(id);
      if (!entity) return;
      const isTarget = id === entityId;
      addAttributes(entity, !isTarget, isTarget || abstract.has(id));
    };

    visit(entityId);
    return ordered;
  }

  for (const entity of schema.entities) {
    if (abstract.has(entity.id)) continue;
    const table = makeTable(entity.name, `Entité ${entity.name}`, entity.comment);
    tableByEntity.set(entity.id, table);
    table.columns = columnsForEntity(entity.id);
  }

  const addForeignKeyColumns = (
    target: Entity,
    table: MldTable,
    options: { nullable: boolean; primary: boolean; unique: boolean },
  ): number => {
    const targetTable = tableByEntity.get(target.id);
    if (!targetTable) {
      issues.push({
        level: 'error',
        message: `L'entité « ${target.name} » est abstraite : elle ne peut pas recevoir de clé étrangère.`,
        nodeId: target.id,
      });
      return 0;
    }

    // Use the real primary key of the table: it can include columns inherited
    // from a parent entity.
    const primaryKey = targetTable.columns.filter((column) => column.primary);
    if (primaryKey.length === 0) {
      issues.push({
        level: 'error',
        message: `L'entité « ${target.name} » n'a pas d'identifiant : sa clé étrangère ne peut pas être créée.`,
        nodeId: target.id,
      });
      return 0;
    }

    const prefix = snakeName(target.name);
    for (const keyColumn of primaryKey) {
      const pkName = snakeName(keyColumn.name);
      const base = pkName === 'id' ? `${prefix}_id` : `${prefix}_${pkName}`;
      const column: MldColumn = {
        id: `col_${uid()}`,
        name: uniqueColumnName(table, base),
        type: keyColumn.type,
        size: keyColumn.size,
        nullable: options.nullable,
        unique: options.unique && primaryKey.length === 1,
        primary: options.primary,
        autoIncrement: false,
        source: `Clé étrangère vers ${target.name}`,
        fk: { entityId: target.id, columnName: keyColumn.name },
      };
      table.columns.push(column);
    }
    return primaryKey.length;
  };

  for (const assoc of schema.associations) {
    const links = assoc.links.filter((l) => entityById.has(l.entityId));
    if (assoc.links.length < 2) {
      issues.push({
        level: 'error',
        message: `L'association « ${assoc.name} » relie moins de deux entités.`,
        nodeId: assoc.id,
      });
      continue;
    }
    if (links.length < 2) continue;

    const info = links.map((link) => {
      const entity = entityById.get(link.entityId)!;
      return {
        entity,
        cardinality: link.cardinality,
        max: link.cardinality.endsWith('n') ? 'n' : '1',
        min: link.cardinality.startsWith('1') ? '1' : '0',
      };
    });

    const allMany = info.every((i) => i.max === 'n');
    const functional = info.filter((i) => i.max === '1');

    let mode: 'join' | 'holder' = 'join';
    let holderIndex = -1;

    if (info.length === 2 && !allMany) {
      if (functional.length === 1) {
        mode = 'holder';
        holderIndex = info.indexOf(functional[0]);
      } else if (functional.length === 2) {
        mode = 'holder';
        const mandatory = info.findIndex((i) => i.min === '1');
        holderIndex = mandatory >= 0 ? mandatory : 1;
      }
    }

    if (mode === 'join') {
      const table = makeTable(assoc.name, `Association ${assoc.name}`, assoc.comment);
      // In a ternary (or bigger) association, one functional side means the other
      // sides identify the row. The functional key then only needs to be unique.
      const functionalInJoin = info.filter((item) => item.max === '1');
      const nonFunctionalCount = info.filter((item) => item.max === 'n').length;
      const functionalAsUnique = info.length > 2 && functionalInJoin.length === 1 && nonFunctionalCount >= 2;

      for (const item of info) {
        const isPrimary = functionalAsUnique ? item.max === 'n' : true;
        addForeignKeyColumns(item.entity, table, {
          nullable: false,
          primary: isPrimary,
          unique: functionalAsUnique && !isPrimary,
        });
      }
      for (const attr of assoc.attributes) {
        const column = columnFromAttribute(attr, `Association ${assoc.name}`);
        column.primary = false;
        column.autoIncrement = false;
        column.name = uniqueColumnName(table, column.name);
        table.columns.push(column);
      }
      if (table.columns.filter((c) => c.primary).length === 0) {
        issues.push({
          level: 'error',
          message: `La table de l'association « ${assoc.name} » n'a pas de clé primaire.`,
          nodeId: assoc.id,
        });
      }
      continue;
    }

    const holder = info[holderIndex];
    const target = info[1 - holderIndex];
    const table = tableByEntity.get(holder.entity.id);
    if (!table) {
      issues.push({
        level: 'error',
        message: `L'association « ${assoc.name} » ne peut pas être portée par l'entité abstraite « ${holder.entity.name} ».`,
        nodeId: assoc.id,
      });
      continue;
    }

    addForeignKeyColumns(target.entity, table, {
      nullable: holder.min === '0',
      primary: false,
      unique: functional.length === 2,
    });

    for (const attr of assoc.attributes) {
      const column = columnFromAttribute(attr, `Association ${assoc.name}`);
      column.primary = false;
      column.autoIncrement = false;
      column.name = uniqueColumnName(table, column.name);
      table.columns.push(column);
    }
  }

  // A child of a non-abstract parent keeps the parent's identifier as a foreign key.
  for (const inheritance of schema.inheritances) {
    const parentTable = tableByEntity.get(inheritance.parentId);
    if (!parentTable) continue;
    const parentKey = parentTable.columns.filter((column) => column.primary);
    for (const childId of inheritance.childIds) {
      const childTable = tableByEntity.get(childId);
      if (!childTable) continue;
      for (const parentColumn of parentKey) {
        const childColumn = childTable.columns.find(
          (column) => column.name.toLowerCase() === parentColumn.name.toLowerCase(),
        );
        if (!childColumn) {
          issues.push({
            level: 'error',
            message: `La table « ${childTable.name} » n'a pas la colonne « ${parentColumn.name} » de son parent « ${parentTable.name} ».`,
            nodeId: childId,
          });
          continue;
        }
        childColumn.primary = true;
        childColumn.nullable = false;
        childColumn.autoIncrement = false;
        childColumn.fk = { entityId: inheritance.parentId, columnName: parentColumn.name };
      }
    }
  }

  for (const table of tables) {
    for (const column of table.columns) {
      if (!column.fk) continue;
      const target = tableByEntity.get(column.fk.entityId);
      if (!target) {
        issues.push({
          level: 'warning',
          message: `La colonne « ${column.name} » de la table « ${table.name} » pointe vers une entité qui n'a pas de table.`,
        });
        delete column.fk;
        continue;
      }
      column.references = { tableId: target.id, tableName: target.name, columnName: column.fk.columnName };
    }
  }

  for (const entity of schema.entities) {
    const table = tableByEntity.get(entity.id);
    if (!table) continue;
    if (table.columns.length === 0) {
      issues.push({
        level: 'warning',
        message: `L'entité « ${entity.name} » n'a aucun attribut.`,
        nodeId: entity.id,
      });
    } else if (!table.columns.some((column) => column.primary)) {
      issues.push({
        level: 'warning',
        message: `L'entité « ${entity.name} » n'a pas d'identifiant (clé primaire).`,
        nodeId: entity.id,
      });
    }
  }

  for (const inh of schema.inheritances) {
    if (!entityById.has(inh.parentId)) {
      issues.push({ level: 'error', message: `L'héritage « ${inh.name} » n'a pas d'entité parente valide.`, nodeId: inh.id });
    }
    if (inh.childIds.filter((id) => entityById.has(id)).length === 0) {
      issues.push({ level: 'warning', message: `L'héritage « ${inh.name} » n'a aucune entité fille.`, nodeId: inh.id });
    }
  }

  const typedColumnCheck: Array<[MldColumn, string]> = [];
  tables.forEach((t) => t.columns.forEach((c) => typedColumnCheck.push([c, t.name])));
  for (const [column, tableName] of typedColumnCheck) {
    if (column.primary && column.nullable) {
      issues.push({
        level: 'warning',
        message: `La colonne « ${column.name} » de « ${tableName} » est clé primaire mais accepte NULL.`,
      });
    }
  }

  return { tables, issues };
}
