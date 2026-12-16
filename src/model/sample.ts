import type { Association, Attribute, Entity, Inheritance, Note, Schema } from '../types';
import { uid } from '../lib/utils';
import { withAutoLayout } from '../layout/layout';

function attr(
  name: string,
  type: Attribute['type'],
  options: Partial<Omit<Attribute, 'id' | 'name' | 'type'>> = {},
): Attribute {
  return { id: uid(), name, type, nullable: false, unique: false, primary: false, autoIncrement: false, ...options };
}

function entity(name: string, attributes: Attribute[]): Entity {
  return { id: uid(), kind: 'entity', name, x: 0, y: 0, attributes };
}

function association(name: string, links: Array<{ entityId: string; cardinality: Association['links'][number]['cardinality'] }>, attributes: Attribute[] = []): Association {
  return { id: uid(), kind: 'association', name, x: 0, y: 0, links, attributes };
}

export function createSampleSchema(): Schema {
  const client = entity('Client', [
    attr('id', 'integer', { primary: true, autoIncrement: true }),
    attr('nom', 'varchar', { size: '120' }),
    attr('prenom', 'varchar', { size: '120', nullable: true }),
    attr('email', 'varchar', { size: '190', unique: true }),
    attr('date_inscription', 'date'),
  ]);

  const commande = entity('Commande', [
    attr('id', 'integer', { primary: true, autoIncrement: true }),
    attr('numero', 'varchar', { size: '32', unique: true }),
    attr('date_commande', 'datetime'),
    attr('statut', 'varchar', { size: '20' }),
    attr('total', 'decimal', { size: '10,2' }),
  ]);

  const produit = entity('Produit', [
    attr('id', 'integer', { primary: true, autoIncrement: true }),
    attr('reference', 'varchar', { size: '40', unique: true }),
    attr('libelle', 'varchar', { size: '160' }),
    attr('prix', 'decimal', { size: '10,2' }),
    attr('stock', 'integer'),
    attr('actif', 'boolean'),
  ]);

  const categorie = entity('Categorie', [
    attr('id', 'integer', { primary: true, autoIncrement: true }),
    attr('nom', 'varchar', { size: '80', unique: true }),
    attr('description', 'text', { nullable: true }),
  ]);

  const adresse = entity('Adresse', [
    attr('id', 'integer', { primary: true, autoIncrement: true }),
    attr('rue', 'varchar', { size: '160' }),
    attr('code_postal', 'varchar', { size: '10' }),
    attr('ville', 'varchar', { size: '80' }),
    attr('pays', 'varchar', { size: '80' }),
  ]);

  const passer = association('Passer', [
    { entityId: client.id, cardinality: '0,n' },
    { entityId: commande.id, cardinality: '1,1' },
  ]);

  const contenir = association(
    'Contenir',
    [
      { entityId: commande.id, cardinality: '1,n' },
      { entityId: produit.id, cardinality: '0,n' },
    ],
    [attr('quantite', 'integer'), attr('prix_unitaire', 'decimal', { size: '10,2' })],
  );

  const classer = association('Classer', [
    { entityId: categorie.id, cardinality: '0,n' },
    { entityId: produit.id, cardinality: '1,1' },
  ]);

  const livrer = association('Livrer', [
    { entityId: commande.id, cardinality: '1,1' },
    { entityId: adresse.id, cardinality: '1,n' },
  ]);

  const note: Note = {
    id: uid(),
    kind: 'note',
    x: 0,
    y: 0,
    text: "Contenir est une association porteuse : ses attributs (quantite, prix_unitaire) rejoignent la table de liaison.",
  };

  const schema: Schema = {
    version: 1,
    name: 'Boutique',
    entities: [client, commande, produit, categorie, adresse],
    associations: [passer, contenir, classer, livrer],
    inheritances: [],
    notes: [note],
  };

  return withAutoLayout(schema);
}

export function emptyInheritance(parentId: string, childIds: string[]): Inheritance {
  return {
    id: uid(),
    kind: 'inheritance',
    name: 'Héritage',
    x: 0,
    y: 0,
    parentId,
    childIds,
    total: true,
    exclusive: true,
  };
}
