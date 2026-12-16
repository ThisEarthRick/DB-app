package studio

import (
	"strconv"
	"strings"
)

type ForeignKey struct {
	EntityID   Id     `json:"entityId"`
	ColumnName string `json:"columnName"`
}

type ColumnReference struct {
	TableID    Id     `json:"tableId"`
	TableName  string `json:"tableName"`
	ColumnName string `json:"columnName"`
}

type MldColumn struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Type          AttributeType    `json:"type"`
	Size          string           `json:"size,omitempty"`
	Nullable      bool             `json:"nullable"`
	Unique        bool             `json:"unique"`
	Primary       bool             `json:"primary"`
	AutoIncrement bool             `json:"autoIncrement"`
	Inherited     bool             `json:"inherited,omitempty"`
	Source        string           `json:"source"`
	FK            *ForeignKey      `json:"fk,omitempty"`
	References    *ColumnReference `json:"references,omitempty"`
}

type MldTable struct {
	ID      Id          `json:"id"`
	Name    string      `json:"name"`
	Label   string      `json:"label"`
	Source  string      `json:"source"`
	Comment string      `json:"comment,omitempty"`
	Columns []MldColumn `json:"columns"`
}

type MldIssue struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	NodeID  Id     `json:"nodeId,omitempty"`
}

type Mld struct {
	Tables []MldTable `json:"tables"`
	Issues []MldIssue `json:"issues"`
}

func preferredName(alias, name string) string {
	if trimmed := strings.TrimSpace(alias); trimmed != "" {
		return trimmed
	}
	return name
}

func expandForeignKeyPattern(pattern, entity, column string) string {
	replacer := strings.NewReplacer(
		"{entity}", entity,
		"{table}", entity,
		"{column}", column,
		"{attribute}", column,
		"{pk}", column,
	)
	return replacer.Replace(pattern)
}

func columnFromAttribute(attr Attribute, source string) MldColumn {
	return MldColumn{
		ID:            "col_" + Uid(),
		Name:          CleanIdentifier(preferredName(attr.Alias, attr.Name), "colonne"),
		Type:          attr.Type,
		Size:          attr.Size,
		Nullable:      attr.Nullable,
		Unique:        attr.Unique,
		Primary:       attr.Primary,
		AutoIncrement: attr.AutoIncrement,
		Source:        source,
	}
}

func hasColumn(table *MldTable, name string) bool {
	for _, c := range table.Columns {
		if strings.EqualFold(c.Name, name) {
			return true
		}
	}
	return false
}

func uniqueColumnName(table *MldTable, base string) string {
	name := CleanIdentifier(base, "colonne")
	i := 2
	for hasColumn(table, name) {
		name = CleanIdentifier(base, "colonne") + "_" + strconv.Itoa(i)
		i++
	}
	return name
}

func BuildMld(schema Schema) Mld {
	issues := []MldIssue{}
	entityByID := map[Id]Entity{}
	for _, e := range schema.Entities {
		entityByID[e.ID] = e
	}
	inheritancesOf := func(entityID Id) []Inheritance {
		out := []Inheritance{}
		for _, inh := range schema.Inheritances {
			for _, child := range inh.ChildIDs {
				if child == entityID {
					out = append(out, inh)
					break
				}
			}
		}
		return out
	}

	inheritsByParent := map[Id]int{}
	for _, inh := range schema.Inheritances {
		inheritsByParent[inh.ParentID]++
	}

	// An entity is abstract when every inheritance where it is the parent is total and exclusive.
	abstract := map[Id]bool{}
	for parentID, count := range inheritsByParent {
		if count == 0 {
			continue
		}
		all := true
		for _, inh := range schema.Inheritances {
			if inh.ParentID == parentID && !(inh.Total && inh.Exclusive) {
				all = false
				break
			}
		}
		if all {
			abstract[parentID] = true
		}
	}

	tables := []*MldTable{}
	tableByEntity := map[Id]*MldTable{}
	usedTableNames := map[string]bool{}
	fkPattern := strings.TrimSpace(schema.ForeignKeyPattern)
	if fkPattern == "" {
		fkPattern = "{entity}_{column}"
	}

	makeTable := func(baseName, source, comment string) *MldTable {
		name := UniqueName(baseName, usedTableNames, "table")
		label := strings.TrimSpace(baseName)
		if label == "" {
			label = name
		}
		table := &MldTable{
			ID:      "tbl_" + Uid(),
			Name:    name,
			Label:   label,
			Source:  source,
			Comment: comment,
			Columns: []MldColumn{},
		}
		tables = append(tables, table)
		return table
	}

	columnsForEntity := func(entityID Id) []MldColumn {
		ordered := []MldColumn{}
		indexByName := map[string]int{}
		seen := map[Id]bool{}

		addAttributes := func(entity Entity, inherited, includeAll bool) {
			for _, attr := range entity.Attributes {
				if !includeAll && !attr.Primary {
					continue
				}
				source := "Entité " + entity.Name
				if inherited {
					source = "Hérité de " + entity.Name
				}
				column := columnFromAttribute(attr, source)
				if inherited {
					column.Inherited = true
				}
				key := strings.ToLower(column.Name)
				if existing, ok := indexByName[key]; ok {
					if !inherited {
						ordered[existing] = column
					}
					continue
				}
				indexByName[key] = len(ordered)
				ordered = append(ordered, column)
			}
		}

		var visit func(id Id)
		visit = func(id Id) {
			if seen[id] {
				return
			}
			seen[id] = true
			for _, inh := range inheritancesOf(id) {
				if _, ok := entityByID[inh.ParentID]; ok {
					visit(inh.ParentID)
				}
			}
			entity, ok := entityByID[id]
			if !ok {
				return
			}
			isTarget := id == entityID
			addAttributes(entity, !isTarget, isTarget || abstract[id])
		}

		visit(entityID)
		return ordered
	}

	for _, entity := range schema.Entities {
		if abstract[entity.ID] {
			continue
		}
		table := makeTable(preferredName(entity.Alias, entity.Name), "Entité "+entity.Name, entity.Comment)
		tableByEntity[entity.ID] = table
		table.Columns = columnsForEntity(entity.ID)
	}

	addForeignKeyColumns := func(target Entity, table *MldTable, nullable, primary, unique bool, preferredNames []string) int {
		targetTable, ok := tableByEntity[target.ID]
		if !ok {
			issues = append(issues, MldIssue{
				Level:   "error",
				Message: "L'entité « " + target.Name + " » est abstraite : elle ne peut pas recevoir de clé étrangère.",
				NodeID:  target.ID,
			})
			return 0
		}

		primaryKey := []MldColumn{}
		for _, c := range targetTable.Columns {
			if c.Primary {
				primaryKey = append(primaryKey, c)
			}
		}
		if len(primaryKey) == 0 {
			issues = append(issues, MldIssue{
				Level:   "error",
				Message: "L'entité « " + target.Name + " » n'a pas d'identifiant : sa clé étrangère ne peut pas être créée.",
				NodeID:  target.ID,
			})
			return 0
		}

		prefix := SnakeName(preferredName(target.Alias, target.Name))
		for index, keyColumn := range primaryKey {
			base := ""
			if index < len(preferredNames) {
				base = strings.TrimSpace(preferredNames[index])
			}
			if base == "" {
				pkName := SnakeName(keyColumn.Name)
				base = expandForeignKeyPattern(fkPattern, prefix, pkName)
			}
			column := MldColumn{
				ID:            "col_" + Uid(),
				Name:          uniqueColumnName(table, base),
				Type:          keyColumn.Type,
				Size:          keyColumn.Size,
				Nullable:      nullable,
				Unique:        unique && len(primaryKey) == 1,
				Primary:       primary,
				AutoIncrement: false,
				Source:        "Clé étrangère vers " + target.Name,
				FK:            &ForeignKey{EntityID: target.ID, ColumnName: keyColumn.Name},
			}
			table.Columns = append(table.Columns, column)
		}
		return len(primaryKey)
	}

	for _, assoc := range schema.Associations {
		type linkInfo struct {
			entity      Entity
			cardinality Cardinality
			max         string
			min         string
			fkColumns   []string
		}
		links := []linkInfo{}
		for _, l := range assoc.Links {
			if entity, ok := entityByID[l.EntityID]; ok {
				links = append(links, linkInfo{
					entity:      entity,
					cardinality: l.Cardinality,
					max:         l.Cardinality.Max(),
					min:         l.Cardinality.Min(),
					fkColumns:   l.ForeignKeyColumns,
				})
			}
		}
		if len(assoc.Links) < 2 {
			issues = append(issues, MldIssue{
				Level:   "error",
				Message: "L'association « " + assoc.Name + " » relie moins de deux entités.",
				NodeID:  assoc.ID,
			})
			continue
		}
		if len(links) < 2 {
			continue
		}

		allMany := true
		for _, item := range links {
			if item.max != "n" {
				allMany = false
				break
			}
		}
		functional := []int{}
		for i, item := range links {
			if item.max == "1" {
				functional = append(functional, i)
			}
		}

		mode := "join"
		holderIndex := -1
		if len(links) == 2 && !allMany {
			if len(functional) == 1 {
				mode = "holder"
				holderIndex = functional[0]
			} else if len(functional) == 2 {
				mode = "holder"
				mandatory := -1
				for i, item := range links {
					if item.min == "1" {
						mandatory = i
						break
					}
				}
				if mandatory >= 0 {
					holderIndex = mandatory
				} else {
					holderIndex = 1
				}
			}
		}

		if mode == "join" {
			table := makeTable(preferredName(assoc.Alias, assoc.Name), "Association "+assoc.Name, assoc.Comment)
			functionalInJoin := 0
			nonFunctionalCount := 0
			for _, item := range links {
				if item.max == "1" {
					functionalInJoin++
				}
				if item.max == "n" {
					nonFunctionalCount++
				}
			}
			functionalAsUnique := len(links) > 2 && functionalInJoin == 1 && nonFunctionalCount >= 2

			for _, item := range links {
				isPrimary := true
				if functionalAsUnique {
					isPrimary = item.max == "n"
				}
				addForeignKeyColumns(item.entity, table, false, isPrimary, functionalAsUnique && !isPrimary, item.fkColumns)
			}
			for _, attr := range assoc.Attributes {
				column := columnFromAttribute(attr, "Association "+assoc.Name)
				column.Primary = false
				column.AutoIncrement = false
				column.Name = uniqueColumnName(table, column.Name)
				table.Columns = append(table.Columns, column)
			}
			hasPK := false
			for _, c := range table.Columns {
				if c.Primary {
					hasPK = true
					break
				}
			}
			if !hasPK {
				issues = append(issues, MldIssue{
					Level:   "error",
					Message: "La table de l'association « " + assoc.Name + " » n'a pas de clé primaire.",
					NodeID:  assoc.ID,
				})
			}
			continue
		}

		holder := links[holderIndex]
		target := links[1-holderIndex]
		table, ok := tableByEntity[holder.entity.ID]
		if !ok {
			issues = append(issues, MldIssue{
				Level:   "error",
				Message: "L'association « " + assoc.Name + " » ne peut pas être portée par l'entité abstraite « " + holder.entity.Name + " ».",
				NodeID:  assoc.ID,
			})
			continue
		}

		addForeignKeyColumns(target.entity, table, holder.min == "0", false, len(functional) == 2, target.fkColumns)

		for _, attr := range assoc.Attributes {
			column := columnFromAttribute(attr, "Association "+assoc.Name)
			column.Primary = false
			column.AutoIncrement = false
			column.Name = uniqueColumnName(table, column.Name)
			table.Columns = append(table.Columns, column)
		}
	}

	// A child of a non-abstract parent keeps the parent's identifier as a foreign key.
	for _, inheritance := range schema.Inheritances {
		parentTable, ok := tableByEntity[inheritance.ParentID]
		if !ok {
			continue
		}
		parentKey := []MldColumn{}
		for _, c := range parentTable.Columns {
			if c.Primary {
				parentKey = append(parentKey, c)
			}
		}
		for _, childID := range inheritance.ChildIDs {
			childTable, ok := tableByEntity[childID]
			if !ok {
				continue
			}
			for _, parentColumn := range parentKey {
				found := false
				for i := range childTable.Columns {
					childColumn := &childTable.Columns[i]
					if strings.EqualFold(childColumn.Name, parentColumn.Name) {
						childColumn.Primary = true
						childColumn.Nullable = false
						childColumn.AutoIncrement = false
						childColumn.FK = &ForeignKey{EntityID: inheritance.ParentID, ColumnName: parentColumn.Name}
						found = true
						break
					}
				}
				if !found {
					issues = append(issues, MldIssue{
						Level:   "error",
						Message: "La table « " + childTable.Name + " » n'a pas la colonne « " + parentColumn.Name + " » de son parent « " + parentTable.Name + " ».",
						NodeID:  childID,
					})
				}
			}
		}
	}

	for _, table := range tables {
		for ci := range table.Columns {
			column := &table.Columns[ci]
			if column.FK == nil {
				continue
			}
			target, ok := tableByEntity[column.FK.EntityID]
			if !ok {
				issues = append(issues, MldIssue{
					Level:   "warning",
					Message: "La colonne « " + column.Name + " » de la table « " + table.Name + " » pointe vers une entité qui n'a pas de table.",
				})
				column.FK = nil
				continue
			}
			column.References = &ColumnReference{
				TableID:    target.ID,
				TableName:  target.Name,
				ColumnName: column.FK.ColumnName,
			}
		}
	}

	for _, entity := range schema.Entities {
		table, ok := tableByEntity[entity.ID]
		if !ok {
			continue
		}
		if len(table.Columns) == 0 {
			issues = append(issues, MldIssue{
				Level:   "warning",
				Message: "L'entité « " + entity.Name + " » n'a aucun attribut.",
				NodeID:  entity.ID,
			})
		} else {
			hasPK := false
			for _, c := range table.Columns {
				if c.Primary {
					hasPK = true
					break
				}
			}
			if !hasPK {
				issues = append(issues, MldIssue{
					Level:   "warning",
					Message: "L'entité « " + entity.Name + " » n'a pas d'identifiant (clé primaire).",
					NodeID:  entity.ID,
				})
			}
		}
	}

	for _, inh := range schema.Inheritances {
		if _, ok := entityByID[inh.ParentID]; !ok {
			issues = append(issues, MldIssue{
				Level:   "error",
				Message: "L'héritage « " + inh.Name + " » n'a pas d'entité parente valide.",
				NodeID:  inh.ID,
			})
		}
		validChildren := 0
		for _, id := range inh.ChildIDs {
			if _, ok := entityByID[id]; ok {
				validChildren++
			}
		}
		if validChildren == 0 {
			issues = append(issues, MldIssue{
				Level:   "warning",
				Message: "L'héritage « " + inh.Name + " » n'a aucune entité fille.",
				NodeID:  inh.ID,
			})
		}
	}

	for _, table := range tables {
		for _, column := range table.Columns {
			if column.Primary && column.Nullable {
				issues = append(issues, MldIssue{
					Level:   "warning",
					Message: "La colonne « " + column.Name + " » de « " + table.Name + " » est clé primaire mais accepte NULL.",
				})
			}
		}
	}

	outTables := make([]MldTable, len(tables))
	for i, table := range tables {
		outTables[i] = *table
	}

	return Mld{Tables: outTables, Issues: issues}
}
