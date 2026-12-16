package studio

import "strings"

type parsedColumn struct {
	Name          string
	Type          AttributeType
	Size          string
	Primary       bool
	Nullable      bool
	Unique        bool
	AutoIncrement bool
}

type parsedFK struct {
	LocalCols []string
	RefTable  string
	RefCols   []string
}

type parsedTable struct {
	Name         string
	Columns      []parsedColumn
	PK           []string
	UniqueGroups [][]string
	FKs          []parsedFK
}

type parsedAlter struct {
	Table        string
	Columns      []parsedColumn
	PK           []string
	UniqueGroups [][]string
	FKs          []parsedFK
}

type sqlToken struct {
	text string
	kind byte // 'w' word, 'i' quoted identifier, 's' string, 'p' punctuation
}

func isSQLWordByte(b byte) bool {
	return b == '_' || b == '$' || b == '@' || b >= 0x80 ||
		(b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// lexSQL splits a SQL script into tokens and skips comments and whitespace.
func lexSQL(sql string) []sqlToken {
	tokens := []sqlToken{}
	for i := 0; i < len(sql); {
		c := sql[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			i++
			continue
		}
		if c == '-' && i+1 < len(sql) && sql[i+1] == '-' {
			for i < len(sql) && sql[i] != '\n' {
				i++
			}
			continue
		}
		if c == '#' {
			for i < len(sql) && sql[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(sql) && sql[i+1] == '*' {
			i += 2
			for i+1 < len(sql) && !(sql[i] == '*' && sql[i+1] == '/') {
				i++
			}
			if i+1 < len(sql) {
				i += 2
			} else {
				i = len(sql)
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' || c == '[' {
			closeChar := c
			kind := byte('i')
			if c == '[' {
				closeChar = ']'
			}
			if c == '\'' {
				kind = 's'
			}
			var b strings.Builder
			i++
			for i < len(sql) {
				ch := sql[i]
				if ch == '\\' && c == '\'' && i+1 < len(sql) {
					i++
					b.WriteByte(sql[i])
					i++
					continue
				}
				if ch == closeChar {
					if i+1 < len(sql) && sql[i+1] == closeChar {
						i++
						b.WriteByte(sql[i])
						i++
						continue
					}
					i++
					break
				}
				b.WriteByte(ch)
				i++
			}
			tokens = append(tokens, sqlToken{text: b.String(), kind: kind})
			continue
		}
		if isSQLWordByte(c) {
			start := i
			for i < len(sql) && isSQLWordByte(sql[i]) {
				i++
			}
			tokens = append(tokens, sqlToken{text: sql[start:i], kind: 'w'})
			continue
		}
		tokens = append(tokens, sqlToken{text: string(c), kind: 'p'})
		i++
	}
	return tokens
}

func splitSQLStatements(tokens []sqlToken) [][]sqlToken {
	statements := [][]sqlToken{}
	current := []sqlToken{}
	for _, t := range tokens {
		if t.kind == 'p' && t.text == ";" {
			if len(current) > 0 {
				statements = append(statements, current)
			}
			current = nil
			continue
		}
		current = append(current, t)
	}
	if len(current) > 0 {
		statements = append(statements, current)
	}
	return statements
}

type sqlParser struct {
	tokens []sqlToken
	pos    int
}

func (p *sqlParser) eof() bool { return p.pos >= len(p.tokens) }

func (p *sqlParser) peek() sqlToken {
	if p.eof() {
		return sqlToken{}
	}
	return p.tokens[p.pos]
}

func (p *sqlParser) isKeyword(word string) bool {
	t := p.peek()
	return t.kind == 'w' && strings.EqualFold(t.text, word)
}

func (p *sqlParser) acceptKeyword(word string) bool {
	if p.isKeyword(word) {
		p.pos++
		return true
	}
	return false
}

func (p *sqlParser) isPunct(s string) bool {
	t := p.peek()
	return t.kind == 'p' && t.text == s
}

func (p *sqlParser) next() sqlToken {
	t := p.peek()
	if !p.eof() {
		p.pos++
	}
	return t
}

func (p *sqlParser) readIdentifier() (string, bool) {
	t := p.peek()
	if t.kind == 'w' || t.kind == 'i' {
		p.pos++
		return t.text, true
	}
	return "", false
}

func (p *sqlParser) readQualifiedName() (string, bool) {
	name, ok := p.readIdentifier()
	if !ok {
		return "", false
	}
	for p.isPunct(".") {
		p.pos++
		next, ok := p.readIdentifier()
		if !ok {
			return "", false
		}
		name = next
	}
	return name, true
}

func (p *sqlParser) readParenIdentifierList() ([]string, bool) {
	if !p.isPunct("(") {
		return nil, false
	}
	p.pos++
	names := []string{}
	for !p.eof() {
		if p.isPunct(")") {
			p.pos++
			return names, true
		}
		if p.isPunct(",") {
			p.pos++
			continue
		}
		name, ok := p.readIdentifier()
		if !ok {
			p.pos++
			continue
		}
		names = append(names, name)
	}
	return nil, false
}

func (p *sqlParser) readTypeArgs() string {
	if !p.isPunct("(") {
		return ""
	}
	p.pos++
	depth := 1
	var b strings.Builder
	for !p.eof() && depth > 0 {
		t := p.next()
		if t.kind == 'p' && t.text == "(" {
			depth++
		}
		if t.kind == 'p' && t.text == ")" {
			depth--
			if depth == 0 {
				break
			}
		}
		b.WriteString(t.text)
	}
	return b.String()
}

func splitTopLevelTokens(tokens []sqlToken) [][]sqlToken {
	sections := [][]sqlToken{}
	current := []sqlToken{}
	depth := 0
	for _, t := range tokens {
		if t.kind == 'p' && t.text == "(" {
			depth++
		} else if t.kind == 'p' && t.text == ")" {
			depth--
		} else if t.kind == 'p' && t.text == "," && depth == 0 {
			if len(current) > 0 {
				sections = append(sections, current)
			}
			current = nil
			continue
		}
		current = append(current, t)
	}
	if len(current) > 0 {
		sections = append(sections, current)
	}
	return sections
}

func mapSQLType(base, args string) (AttributeType, string) {
	upper := strings.ToUpper(strings.TrimSpace(base))
	size := ""
	if sqlSizePattern.MatchString(args) {
		size = whitespace.ReplaceAllString(strings.TrimSpace(args), "")
	}
	switch upper {
	case "INT", "INTEGER", "SMALLINT", "MEDIUMINT", "TINYINT", "SERIAL":
		if upper == "TINYINT" && args == "1" {
			return TypeBoolean, ""
		}
		return TypeInteger, size
	case "BIGINT", "BIGSERIAL":
		return TypeBigint, size
	case "BOOLEAN", "BOOL":
		return TypeBoolean, ""
	case "DECIMAL", "NUMERIC", "FLOAT", "DOUBLE", "DOUBLE PRECISION", "REAL":
		return TypeDecimal, size
	case "DATE":
		return TypeDate, ""
	case "DATETIME", "TIMESTAMP":
		return TypeDatetime, ""
	case "TEXT":
		return TypeText, ""
	case "VARCHAR", "CHAR", "CHARACTER":
		return TypeVarchar, size
	case "UUID":
		return TypeUUID, size
	case "JSON", "JSONB":
		return TypeJSON, ""
	default:
		return TypeVarchar, size
	}
}

func skipDefaultExpression(p *sqlParser) {
	if p.eof() {
		return
	}
	if p.isPunct("(") {
		skipParenGroup(p)
		return
	}
	p.pos++
	if p.isPunct("(") {
		skipParenGroup(p)
	}
}

func skipParenGroup(p *sqlParser) {
	if !p.isPunct("(") {
		return
	}
	depth := 0
	for !p.eof() {
		t := p.next()
		if t.kind == 'p' && t.text == "(" {
			depth++
		} else if t.kind == 'p' && t.text == ")" {
			depth--
			if depth == 0 {
				return
			}
		}
	}
}

func hasEquivalentFK(list []parsedFK, fk parsedFK) bool {
	for _, existing := range list {
		if strings.EqualFold(existing.RefTable, fk.RefTable) && sameColumnSet(existing.LocalCols, fk.LocalCols) {
			return true
		}
	}
	return false
}

func appendUniqueFK(list []parsedFK, fk parsedFK) []parsedFK {
	if fk.RefTable == "" || len(fk.LocalCols) == 0 || hasEquivalentFK(list, fk) {
		return list
	}
	return append(list, fk)
}

func parseReferenceTarget(p *sqlParser) (string, []string, bool) {
	parent, ok := p.readQualifiedName()
	if !ok {
		return "", nil, false
	}
	var refCols []string
	if p.isPunct("(") {
		refCols, _ = p.readParenIdentifierList()
	}
	return parent, refCols, true
}

func parseForeignKey(p *sqlParser) (parsedFK, bool) {
	if !p.acceptKeyword("FOREIGN") {
		return parsedFK{}, false
	}
	p.acceptKeyword("KEY")
	if !p.isPunct("(") {
		_, _ = p.readIdentifier()
	}
	cols, ok := p.readParenIdentifierList()
	if !ok || len(cols) == 0 || !p.acceptKeyword("REFERENCES") {
		return parsedFK{}, false
	}
	parent, refCols, ok := parseReferenceTarget(p)
	if !ok {
		return parsedFK{}, false
	}
	return parsedFK{LocalCols: cols, RefTable: parent, RefCols: refCols}, true
}

func parsePrimaryKeyColumns(p *sqlParser) ([]string, bool) {
	p.acceptKeyword("KEY")
	cols, ok := p.readParenIdentifierList()
	if !ok || len(cols) == 0 {
		return nil, false
	}
	return cols, true
}

func parseUniqueColumns(p *sqlParser) ([]string, bool) {
	p.acceptKeyword("KEY")
	p.acceptKeyword("INDEX")
	if !p.isPunct("(") {
		_, _ = p.readIdentifier()
	}
	cols, ok := p.readParenIdentifierList()
	if !ok || len(cols) == 0 {
		return nil, false
	}
	return cols, true
}

func isTableConstraintKeyword(t sqlToken) bool {
	if t.kind != 'w' {
		return false
	}
	switch strings.ToUpper(t.text) {
	case "CONSTRAINT", "PRIMARY", "FOREIGN", "UNIQUE", "CHECK", "KEY", "INDEX", "FULLTEXT", "SPATIAL":
		return true
	}
	return false
}

func parseColumnDef(tokens []sqlToken) (parsedColumn, *parsedFK, bool) {
	p := &sqlParser{tokens: tokens}
	name, ok := p.readIdentifier()
	if !ok {
		return parsedColumn{}, nil, false
	}
	col := parsedColumn{Name: name, Type: TypeVarchar, Nullable: true}
	if p.eof() {
		return col, nil, true
	}
	typeToken := p.next()
	base := strings.ToUpper(typeToken.text)
	if base == "CHARACTER" && p.acceptKeyword("VARYING") {
		base = "VARCHAR"
	}
	if base == "DOUBLE" && p.acceptKeyword("PRECISION") {
		base = "DOUBLE PRECISION"
	}
	args := ""
	if p.isPunct("(") {
		args = p.readTypeArgs()
	}
	col.Type, col.Size = mapSQLType(base, args)
	if base == "SERIAL" || base == "BIGSERIAL" {
		col.AutoIncrement = true
	}

	var inlineFK *parsedFK
	for !p.eof() {
		switch {
		case p.acceptKeyword("PRIMARY"):
			p.acceptKeyword("KEY")
			col.Primary = true
			col.Nullable = false
		case p.acceptKeyword("NOT"):
			if p.acceptKeyword("NULL") {
				col.Nullable = false
			}
		case p.acceptKeyword("UNIQUE"):
			p.acceptKeyword("KEY")
			col.Unique = true
		case p.acceptKeyword("AUTO_INCREMENT"), p.acceptKeyword("AUTOINCREMENT"):
			col.AutoIncrement = true
		case p.acceptKeyword("IDENTITY"):
			col.AutoIncrement = true
			if p.isPunct("(") {
				skipParenGroup(p)
			}
		case p.acceptKeyword("GENERATED"):
			if p.acceptKeyword("ALWAYS") {
				p.acceptKeyword("AS")
				if p.acceptKeyword("IDENTITY") {
					col.AutoIncrement = true
				}
			} else if p.acceptKeyword("BY") && p.acceptKeyword("DEFAULT") && p.acceptKeyword("AS") {
				if p.acceptKeyword("IDENTITY") {
					col.AutoIncrement = true
				}
			}
		case p.acceptKeyword("DEFAULT"):
			skipDefaultExpression(p)
		case p.acceptKeyword("REFERENCES"):
			if parent, refCols, ok := parseReferenceTarget(p); ok {
				inlineFK = &parsedFK{LocalCols: []string{col.Name}, RefTable: parent, RefCols: refCols}
			}
		case p.acceptKeyword("CHECK"):
			skipParenGroup(p)
		case p.acceptKeyword("CONSTRAINT"):
			_, _ = p.readIdentifier()
		case p.acceptKeyword("ON"):
			p.acceptKeyword("UPDATE")
			p.acceptKeyword("DELETE")
			if p.acceptKeyword("SET") {
				p.acceptKeyword("NULL")
				p.acceptKeyword("DEFAULT")
			} else {
				p.acceptKeyword("CASCADE")
				p.acceptKeyword("RESTRICT")
				p.acceptKeyword("NO")
				p.acceptKeyword("ACTION")
			}
		default:
			p.pos++
		}
	}
	return col, inlineFK, true
}

func parseTableConstraint(table *parsedTable, tokens []sqlToken) {
	p := &sqlParser{tokens: tokens}
	if p.acceptKeyword("CONSTRAINT") {
		_, _ = p.readIdentifier()
	}
	switch {
	case p.acceptKeyword("PRIMARY"):
		if cols, ok := parsePrimaryKeyColumns(p); ok {
			table.PK = cols
		}
	case p.isKeyword("FOREIGN"):
		if fk, ok := parseForeignKey(p); ok {
			table.FKs = appendUniqueFK(table.FKs, fk)
		}
	case p.acceptKeyword("UNIQUE"):
		if cols, ok := parseUniqueColumns(p); ok {
			table.UniqueGroups = append(table.UniqueGroups, cols)
		}
	}
}

func parseCreateTable(tokens []sqlToken) (*parsedTable, bool) {
	p := &sqlParser{tokens: tokens}
	if !p.acceptKeyword("CREATE") {
		return nil, false
	}
	p.acceptKeyword("TEMP")
	p.acceptKeyword("TEMPORARY")
	if !p.acceptKeyword("TABLE") {
		return nil, false
	}
	if p.acceptKeyword("IF") {
		p.acceptKeyword("NOT")
		p.acceptKeyword("EXISTS")
	}
	name, ok := p.readQualifiedName()
	if !ok || !p.isPunct("(") {
		return nil, false
	}
	depth := 0
	start := p.pos + 1
	end := -1
	for i := p.pos; i < len(p.tokens); i++ {
		t := p.tokens[i]
		if t.kind == 'p' && t.text == "(" {
			depth++
		} else if t.kind == 'p' && t.text == ")" {
			depth--
			if depth == 0 {
				end = i
				break
			}
		}
	}
	if end < 0 {
		return nil, false
	}
	table := &parsedTable{Name: name, Columns: []parsedColumn{}, FKs: []parsedFK{}, UniqueGroups: [][]string{}}
	for _, section := range splitTopLevelTokens(p.tokens[start:end]) {
		if len(section) == 0 {
			continue
		}
		if isTableConstraintKeyword(section[0]) {
			parseTableConstraint(table, section)
			continue
		}
		col, inlineFK, ok := parseColumnDef(section)
		if !ok {
			continue
		}
		table.Columns = append(table.Columns, col)
		if col.Unique {
			table.UniqueGroups = append(table.UniqueGroups, []string{col.Name})
		}
		if inlineFK != nil {
			table.FKs = appendUniqueFK(table.FKs, *inlineFK)
		}
	}
	return table, true
}

func parseAlterTable(tokens []sqlToken) (*parsedAlter, bool) {
	p := &sqlParser{tokens: tokens}
	if !p.acceptKeyword("ALTER") || !p.acceptKeyword("TABLE") {
		return nil, false
	}
	p.acceptKeyword("ONLY")
	name, ok := p.readQualifiedName()
	if !ok {
		return nil, false
	}
	changes := &parsedAlter{Table: name}
	for _, action := range splitTopLevelTokens(p.tokens[p.pos:]) {
		ap := &sqlParser{tokens: action}
		if !ap.acceptKeyword("ADD") {
			continue
		}
		if ap.acceptKeyword("CONSTRAINT") {
			_, _ = ap.readIdentifier()
			switch {
			case ap.isKeyword("FOREIGN"):
				if fk, ok := parseForeignKey(ap); ok {
					changes.FKs = appendUniqueFK(changes.FKs, fk)
				}
			case ap.acceptKeyword("PRIMARY"):
				if cols, ok := parsePrimaryKeyColumns(ap); ok {
					changes.PK = cols
				}
			case ap.acceptKeyword("UNIQUE"):
				if cols, ok := parseUniqueColumns(ap); ok {
					changes.UniqueGroups = append(changes.UniqueGroups, cols)
				}
			}
			continue
		}
		if ap.isKeyword("FOREIGN") {
			if fk, ok := parseForeignKey(ap); ok {
				changes.FKs = appendUniqueFK(changes.FKs, fk)
			}
			continue
		}
		if ap.acceptKeyword("PRIMARY") {
			if cols, ok := parsePrimaryKeyColumns(ap); ok {
				changes.PK = cols
			}
			continue
		}
		if ap.acceptKeyword("UNIQUE") {
			if cols, ok := parseUniqueColumns(ap); ok {
				changes.UniqueGroups = append(changes.UniqueGroups, cols)
			}
			continue
		}
		if isTableConstraintKeyword(ap.peek()) {
			continue
		}
		// ADD [COLUMN] [IF NOT EXISTS] column definition
		ap.acceptKeyword("COLUMN")
		if ap.acceptKeyword("IF") {
			ap.acceptKeyword("NOT")
			ap.acceptKeyword("EXISTS")
		}
		rest := ap.tokens[ap.pos:]
		if len(rest) < 2 {
			continue
		}
		col, inlineFK, ok := parseColumnDef(rest)
		if !ok {
			continue
		}
		changes.Columns = append(changes.Columns, col)
		if inlineFK != nil {
			changes.FKs = appendUniqueFK(changes.FKs, *inlineFK)
		}
	}
	return changes, true
}

func findParsedColumnIndex(table *parsedTable, name string) int {
	for i, col := range table.Columns {
		if strings.EqualFold(col.Name, name) {
			return i
		}
	}
	return -1
}

func applyParsedTableRules(table *parsedTable) {
	for _, name := range table.PK {
		if idx := findParsedColumnIndex(table, name); idx >= 0 {
			table.Columns[idx].Primary = true
			table.Columns[idx].Nullable = false
		}
	}
	for _, group := range table.UniqueGroups {
		if len(group) != 1 {
			continue
		}
		if idx := findParsedColumnIndex(table, group[0]); idx >= 0 {
			table.Columns[idx].Unique = true
		}
	}
}

func attributeFromParsedColumn(col parsedColumn) Attribute {
	size := col.Size
	if col.Type != TypeVarchar && col.Type != TypeDecimal && col.Type != TypeUUID {
		size = ""
	}
	attr := Attribute{
		ID:            Uid(),
		Name:          col.Name,
		Type:          col.Type,
		Size:          size,
		Primary:       col.Primary,
		Nullable:      col.Nullable && !col.Primary,
		Unique:        col.Unique,
		AutoIncrement: col.AutoIncrement,
	}
	if attr.Primary {
		attr.Nullable = false
	}
	return attr
}

func containsFold(list []string, value string) bool {
	for _, item := range list {
		if strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

func sameColumnSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, item := range a {
		if !containsFold(b, item) {
			return false
		}
	}
	return true
}

func fkColumnsUnique(table *parsedTable, cols []string) bool {
	if len(cols) == 1 {
		if idx := findParsedColumnIndex(table, cols[0]); idx >= 0 && table.Columns[idx].Unique {
			return true
		}
	}
	for _, group := range table.UniqueGroups {
		if sameColumnSet(group, cols) {
			return true
		}
	}
	return sameColumnSet(table.PK, cols)
}

func fkColumnsNullable(table *parsedTable, cols []string) bool {
	for _, name := range cols {
		idx := findParsedColumnIndex(table, name)
		if idx < 0 || table.Columns[idx].Nullable {
			return true
		}
	}
	return false
}

// orderedForeignKeyColumns returns the original SQL FK column names in the
// order of the parent table's primary key columns. Empty entries fall back to
// names derived from the parent entity.
func orderedForeignKeyColumns(fk parsedFK, parent *parsedTable) []string {
	byRef := map[string]string{}
	if len(fk.RefCols) > 0 && len(fk.RefCols) == len(fk.LocalCols) {
		for i, ref := range fk.RefCols {
			byRef[strings.ToLower(ref)] = fk.LocalCols[i]
		}
	} else {
		pkNames := parent.PK
		if len(pkNames) == 0 {
			for _, col := range parent.Columns {
				if col.Primary {
					pkNames = append(pkNames, col.Name)
				}
			}
		}
		if len(pkNames) > 0 && len(pkNames) == len(fk.LocalCols) {
			for i, ref := range pkNames {
				byRef[strings.ToLower(ref)] = fk.LocalCols[i]
			}
		}
	}
	if len(byRef) == 0 {
		return nil
	}
	names := []string{}
	for _, col := range parent.Columns {
		if !col.Primary {
			continue
		}
		names = append(names, byRef[strings.ToLower(col.Name)])
	}
	return names
}

func buildSchemaFromParsedTables(tables []*parsedTable) Schema {
	byName := map[string]*parsedTable{}
	for _, t := range tables {
		byName[strings.ToLower(t.Name)] = t
	}
	findTable := func(name string) *parsedTable {
		if name == "" {
			return nil
		}
		return byName[strings.ToLower(name)]
	}
	resolveParent := func(fk parsedFK) *parsedTable {
		return findTable(fk.RefTable)
	}

	joinFlags := map[*parsedTable]bool{}
	for _, t := range tables {
		if len(t.FKs) != 2 || len(t.PK) == 0 {
			continue
		}
		distinctTargets := map[*parsedTable]bool{}
		localCols := []string{}
		ok := true
		for _, fk := range t.FKs {
			parent := resolveParent(fk)
			if parent == nil {
				ok = false
				break
			}
			distinctTargets[parent] = true
			localCols = append(localCols, fk.LocalCols...)
		}
		if !ok || len(distinctTargets) != 2 || !sameColumnSet(localCols, t.PK) {
			continue
		}
		joinFlags[t] = true
	}
	changed := true
	for changed {
		changed = false
		for _, t := range tables {
			if !joinFlags[t] {
				continue
			}
			for _, fk := range t.FKs {
				parent := resolveParent(fk)
				if parent == nil || parent == t || joinFlags[parent] {
					joinFlags[t] = false
					changed = true
					break
				}
			}
		}
	}

	schema := EmptySchema()
	schema.Name = "Schéma importé"

	entityByTable := map[*parsedTable]Id{}
	type pendingAssoc struct {
		child   *parsedTable
		childID Id
		parent  *parsedTable
		fk      parsedFK
	}
	pending := []pendingAssoc{}

	for _, t := range tables {
		if joinFlags[t] {
			continue
		}
		assocFKs := []parsedFK{}
		removeCols := map[string]bool{}
		for _, fk := range t.FKs {
			parent := resolveParent(fk)
			if parent == nil || joinFlags[parent] {
				continue
			}
			overlapsPK := false
			for _, col := range fk.LocalCols {
				if containsFold(t.PK, col) {
					overlapsPK = true
					break
				}
			}
			if overlapsPK {
				continue
			}
			assocFKs = append(assocFKs, fk)
			for _, col := range fk.LocalCols {
				removeCols[strings.ToLower(col)] = true
			}
		}
		entity := Entity{
			ID:         Uid(),
			Kind:       "entity",
			Name:       t.Name,
			Attributes: []Attribute{},
		}
		for _, col := range t.Columns {
			if removeCols[strings.ToLower(col.Name)] {
				continue
			}
			entity.Attributes = append(entity.Attributes, attributeFromParsedColumn(col))
		}
		schema.Entities = append(schema.Entities, entity)
		entityByTable[t] = entity.ID
		for _, fk := range assocFKs {
			pending = append(pending, pendingAssoc{child: t, childID: entity.ID, parent: resolveParent(fk), fk: fk})
		}
	}

	for _, t := range tables {
		if !joinFlags[t] {
			continue
		}
		fkCols := []string{}
		for _, fk := range t.FKs {
			fkCols = append(fkCols, fk.LocalCols...)
		}
		assoc := Association{
			ID:         Uid(),
			Kind:       "association",
			Name:       t.Name,
			Links:      []AssociationLink{},
			Attributes: []Attribute{},
		}
		for _, col := range t.Columns {
			if containsFold(fkCols, col.Name) {
				continue
			}
			attr := attributeFromParsedColumn(col)
			attr.Primary = false
			attr.AutoIncrement = false
			assoc.Attributes = append(assoc.Attributes, attr)
		}
		for _, fk := range t.FKs {
			parent := resolveParent(fk)
			parentID := entityByTable[parent]
			minCard := "1"
			if fkColumnsNullable(t, fk.LocalCols) {
				minCard = "0"
			}
			maxCard := "n"
			if fkColumnsUnique(t, fk.LocalCols) {
				maxCard = "1"
			}
			assoc.Links = append(assoc.Links, AssociationLink{
				EntityID:          parentID,
				Cardinality:       Cardinality(minCard + "," + maxCard),
				ForeignKeyColumns: orderedForeignKeyColumns(fk, parent),
			})
		}
		schema.Associations = append(schema.Associations, assoc)
	}

	for _, item := range pending {
		parentID := entityByTable[item.parent]
		if parentID == "" {
			continue
		}
		parentMax := "n"
		if fkColumnsUnique(item.child, item.fk.LocalCols) {
			parentMax = "1"
		}
		childMin := "1"
		if fkColumnsNullable(item.child, item.fk.LocalCols) {
			childMin = "0"
		}
		assoc := Association{
			ID:   Uid(),
			Kind: "association",
			Name: item.child.Name + "_" + item.parent.Name,
			Links: []AssociationLink{
				{
					EntityID:          parentID,
					Cardinality:       Cardinality("0," + parentMax),
					ForeignKeyColumns: orderedForeignKeyColumns(item.fk, item.parent),
				},
				{EntityID: item.childID, Cardinality: Cardinality(childMin + ",1")},
			},
			Attributes: []Attribute{},
		}
		schema.Associations = append(schema.Associations, assoc)
	}

	return WithAutoLayout(schema)
}

// ParseSQLSchema reads CREATE TABLE and ALTER TABLE statements and builds a
// MCD schema from them. Foreign keys become associations; link tables with a
// composite primary key made only of foreign keys become associations too.
func ParseSQLSchema(sql string) (Schema, bool) {
	sql = strings.TrimPrefix(sql, "\uFEFF")
	tables := []*parsedTable{}
	byName := map[string]*parsedTable{}
	for _, statement := range splitSQLStatements(lexSQL(sql)) {
		if len(statement) == 0 {
			continue
		}
		if statement[0].kind == 'w' && strings.EqualFold(statement[0].text, "CREATE") {
			table, ok := parseCreateTable(statement)
			if ok {
				key := strings.ToLower(table.Name)
				if _, exists := byName[key]; !exists {
					applyParsedTableRules(table)
					tables = append(tables, table)
					byName[key] = table
				}
			}
			continue
		}
		if len(statement) > 1 && statement[0].kind == 'w' && strings.EqualFold(statement[0].text, "ALTER") &&
			statement[1].kind == 'w' && strings.EqualFold(statement[1].text, "TABLE") {
			changes, ok := parseAlterTable(statement)
			if !ok {
				continue
			}
			table := byName[strings.ToLower(changes.Table)]
			if table == nil {
				continue
			}
			for _, col := range changes.Columns {
				if findParsedColumnIndex(table, col.Name) < 0 {
					table.Columns = append(table.Columns, col)
					if col.Unique {
						table.UniqueGroups = append(table.UniqueGroups, []string{col.Name})
					}
				}
			}
			if len(changes.PK) > 0 {
				table.PK = changes.PK
			}
			for _, fk := range changes.FKs {
				table.FKs = appendUniqueFK(table.FKs, fk)
			}
			table.UniqueGroups = append(table.UniqueGroups, changes.UniqueGroups...)
			applyParsedTableRules(table)
		}
	}
	if len(tables) == 0 {
		return Schema{}, false
	}
	return buildSchemaFromParsedTables(tables), true
}
