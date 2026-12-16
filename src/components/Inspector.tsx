import { useEffect, useRef, type Dispatch } from 'react';
import type { Association, Attribute, Entity, Inheritance, Note, Schema } from '../types';
import { ATTRIBUTE_TYPES, CARDINALITIES } from '../types';
import type { Action } from '../state/store';
import { SelectField, TextArea, TextField, Toggle } from './fields';

interface Props {
  schema: Schema;
  selectedId: string | null;
  dispatch: Dispatch<Action>;
}

function AttributesEditor({
  owner,
  ownerKind,
  dispatch,
}: {
  owner: Entity | Association;
  ownerKind: 'entity' | 'association';
  dispatch: Dispatch<Action>;
}) {
  return (
    <section className="section">
      <div className="section-head">
        <h3>Attributs</h3>
        <span className="count">{owner.attributes.length}</span>
      </div>

      {owner.attributes.length === 0 && <p className="hint">Aucun attribut pour le moment.</p>}

      {owner.attributes.map((attribute: Attribute, index) => (
        <div className="attr-editor" key={attribute.id}>
          <div className="attr-editor-top">
            <span className="attr-index">{index + 1}</span>
            <TextField
              ariaLabel="Nom de l'attribut"
              value={attribute.name}
              placeholder="nom"
              onChange={(name) => dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { name } })}
            />
            <button
              type="button"
              className="icon-btn danger"
              title="Supprimer l'attribut"
              onClick={() => dispatch({ type: 'remove_attribute', ownerId: owner.id, attrId: attribute.id })}
            >
              ✕
            </button>
          </div>

          <div className="attr-editor-grid">
            <SelectField
              ariaLabel="Type"
              value={attribute.type}
              options={ATTRIBUTE_TYPES.map((type) => ({ value: type.value, label: type.label }))}
              onChange={(value) => {
                const option = ATTRIBUTE_TYPES.find((type) => type.value === value);
                dispatch({
                  type: 'update_attribute',
                  ownerId: owner.id,
                  attrId: attribute.id,
                  patch: {
                    type: value as Attribute['type'],
                    size: option?.size ?? (value === 'varchar' || value === 'decimal' ? attribute.size : undefined),
                  },
                });
              }}
            />
            <TextField
              ariaLabel="Taille ou précision"
              value={attribute.size ?? ''}
              placeholder="Taille"
              onChange={(size) => dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { size } })}
            />
          </div>

          <div className="attr-editor-toggles">
            <Toggle
              checked={Boolean(attribute.primary)}
              label="Clé"
              title="Identifiant (clé primaire)"
              onChange={(primary) => dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { primary } })}
            />
            <Toggle
              checked={Boolean(attribute.nullable)}
              label="NULL"
              title="Valeur facultative"
              onChange={(nullable) => dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { nullable } })}
            />
            <Toggle
              checked={Boolean(attribute.unique)}
              label="Unique"
              title="Valeur unique"
              onChange={(unique) => dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { unique } })}
            />
            {ownerKind === 'entity' && (
              <Toggle
                checked={Boolean(attribute.autoIncrement)}
                label="Auto"
                title="Valeur auto-incrémentée"
                onChange={(autoIncrement) =>
                  dispatch({ type: 'update_attribute', ownerId: owner.id, attrId: attribute.id, patch: { autoIncrement } })
                }
              />
            )}
          </div>
        </div>
      ))}

      <button
        type="button"
        className="btn ghost full"
        onClick={() => dispatch({ type: 'add_attribute', ownerKind, ownerId: owner.id })}
      >
        + Ajouter un attribut
      </button>
    </section>
  );
}

export function Inspector({ schema, selectedId, dispatch }: Props) {
  const entity = schema.entities.find((item) => item.id === selectedId);
  const association = schema.associations.find((item) => item.id === selectedId);
  const inheritance = schema.inheritances.find((item) => item.id === selectedId);
  const note = schema.notes.find((item) => item.id === selectedId);

  // One undo entry per comment edit: the first keystroke records the change.
  const noteHistory = useRef(true);
  useEffect(() => {
    noteHistory.current = true;
  }, [selectedId]);

  if (!entity && !association && !inheritance && !note) {
    return (
      <aside className="inspector">
        <div className="inspector-empty">
          <h3>Propriétés</h3>
          <p>Sélectionnez une entité, une association ou un héritage dans le diagramme.</p>
          <ul>
            <li><strong>Entité</strong> : un objet du domaine, avec ses attributs et sa clé.</li>
            <li><strong>Association</strong> : un lien entre entités, avec les cardinalités.</li>
            <li><strong>Héritage</strong> : une spécialisation entre une entité parente et ses filles.</li>
            <li><strong>Commentaire</strong> : une note libre, affichée sur le plan.</li>
          </ul>
        </div>
      </aside>
    );
  }

  return (
    <aside className="inspector">
      {entity && (
        <>
          <header className="inspector-head">
            <span className="chip entity-chip">Entité</span>
            <button type="button" className="btn danger small" onClick={() => dispatch({ type: 'delete_node', id: entity.id })}>
              Supprimer
            </button>
          </header>
          <section className="section">
            <label className="field">
              <span className="field-label">Nom</span>
              <TextField
                value={entity.name}
                placeholder="Nom de l'entité"
                onChange={(name) => dispatch({ type: 'update_entity', id: entity.id, patch: { name } })}
              />
            </label>
            <label className="field">
              <span className="field-label">Commentaire</span>
              <TextField
                value={entity.comment ?? ''}
                placeholder="Facultatif"
                onChange={(comment) => dispatch({ type: 'update_entity', id: entity.id, patch: { comment } })}
              />
            </label>
          </section>
          <AttributesEditor owner={entity} ownerKind="entity" dispatch={dispatch} />
        </>
      )}

      {association && (
        <>
          <header className="inspector-head">
            <span className="chip assoc-chip">Association</span>
            <button type="button" className="btn danger small" onClick={() => dispatch({ type: 'delete_node', id: association.id })}>
              Supprimer
            </button>
          </header>

          <section className="section">
            <label className="field">
              <span className="field-label">Nom</span>
              <TextField
                value={association.name}
                placeholder="Nom de l'association"
                onChange={(name) => dispatch({ type: 'update_association', id: association.id, patch: { name } })}
              />
            </label>
            <label className="field">
              <span className="field-label">Commentaire</span>
              <TextField
                value={association.comment ?? ''}
                placeholder="Facultatif"
                onChange={(comment) => dispatch({ type: 'update_association', id: association.id, patch: { comment } })}
              />
            </label>
          </section>

          <section className="section">
            <div className="section-head">
              <h3>Entités liées</h3>
              <span className="count">{association.links.length}</span>
            </div>
            <p className="hint">La cardinalité se place côté entité : « 0,n » signifie 0 à plusieurs.</p>
            {association.links.map((link) => {
              const linked = schema.entities.find((item) => item.id === link.entityId);
              return (
                <div className="link-row" key={link.entityId}>
                  <span className="link-entity" title={linked?.name ?? 'Entité supprimée'}>
                    {linked?.name ?? 'Entité supprimée'}
                  </span>
                  <SelectField
                    ariaLabel="Cardinalité"
                    value={link.cardinality}
                    options={CARDINALITIES.map((cardinality) => ({ value: cardinality, label: cardinality }))}
                    onChange={(cardinality) =>
                      dispatch({
                        type: 'set_cardinality',
                        assocId: association.id,
                        entityId: link.entityId,
                        cardinality: cardinality as typeof link.cardinality,
                      })
                    }
                  />
                  <button
                    type="button"
                    className="icon-btn danger"
                    title="Retirer ce lien"
                    disabled={association.links.length <= 2}
                    onClick={() => dispatch({ type: 'remove_link', assocId: association.id, entityId: link.entityId })}
                  >
                    ✕
                  </button>
                </div>
              );
            })}

            {schema.entities.some((item) => !association.links.some((link) => link.entityId === item.id)) && (
              <SelectField
                ariaLabel="Ajouter une entité liée"
                value=""
                options={[
                  { value: '', label: '+ Relier une entité…' },
                  ...schema.entities
                    .filter((item) => !association.links.some((link) => link.entityId === item.id))
                    .map((item) => ({ value: item.id, label: item.name || 'Sans nom' })),
                ]}
                onChange={(entityId) => {
                  if (entityId) dispatch({ type: 'add_link', assocId: association.id, entityId });
                }}
              />
            )}
          </section>

          <AttributesEditor owner={association} ownerKind="association" dispatch={dispatch} />
        </>
      )}

      {inheritance && (
        <>
          <header className="inspector-head">
            <span className="chip inherit-chip">Héritage</span>
            <button type="button" className="btn danger small" onClick={() => dispatch({ type: 'delete_node', id: inheritance.id })}>
              Supprimer
            </button>
          </header>

          <section className="section">
            <label className="field">
              <span className="field-label">Entité parente</span>
              <SelectField
                ariaLabel="Entité parente"
                value={inheritance.parentId}
                options={schema.entities.map((item) => ({ value: item.id, label: item.name || 'Sans nom' }))}
                onChange={(parentId) =>
                  dispatch({
                    type: 'update_inheritance',
                    id: inheritance.id,
                    patch: { parentId, childIds: inheritance.childIds.filter((id) => id !== parentId) },
                  })
                }
              />
            </label>

            <div className="field">
              <span className="field-label">Entités filles</span>
              <div className="check-list">
                {schema.entities
                  .filter((item) => item.id !== inheritance.parentId)
                  .map((item) => (
                    <Toggle
                      key={item.id}
                      checked={inheritance.childIds.includes(item.id)}
                      label={item.name || 'Sans nom'}
                      onChange={(checked) => {
                        const childIds = checked
                          ? [...inheritance.childIds, item.id]
                          : inheritance.childIds.filter((id) => id !== item.id);
                        dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { childIds } });
                      }}
                    />
                  ))}
              </div>
            </div>

            <Toggle
              checked={inheritance.total}
              label="Couverture totale"
              title="Toutes les occurrences du parent sont dans une entité fille"
              onChange={(total) => dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { total } })}
            />
            <Toggle
              checked={inheritance.exclusive}
              label="Exclusion mutuelle"
              title="Une occurrence du parent appartient à une seule entité fille"
              onChange={(exclusive) => dispatch({ type: 'update_inheritance', id: inheritance.id, patch: { exclusive } })}
            />
            <p className="hint">Un héritage total et exclusif rend l'entité parente abstraite : elle ne crée pas de table.</p>
          </section>
        </>
      )}

      {note && (
        <>
          <header className="inspector-head">
            <span className="chip note-chip">Commentaire</span>
            <button type="button" className="btn danger small" onClick={() => dispatch({ type: 'delete_node', id: note.id })}>
              Supprimer
            </button>
          </header>
          <section className="section">
            <label className="field">
              <span className="field-label">Texte</span>
              <TextArea
                ariaLabel="Texte du commentaire"
                value={note.text}
                rows={8}
                placeholder="Écrivez votre commentaire…"
                onChange={(text: Note['text']) => {
                  dispatch({ type: 'update_note', id: note.id, patch: { text }, history: noteHistory.current });
                  noteHistory.current = false;
                }}
                onBlur={() => {
                  noteHistory.current = true;
                }}
              />
            </label>
            <p className="hint">Le texte s'affiche sur le plan. Glissez la carte pour la placer où vous voulez.</p>
          </section>
        </>
      )}
    </aside>
  );
}
