package studio

func attr(name string, t AttributeType, opts ...func(*Attribute)) Attribute {
	a := Attribute{
		ID:            Uid(),
		Name:          name,
		Type:          t,
		Primary:       false,
		Nullable:      false,
		Unique:        false,
		AutoIncrement: false,
	}
	for _, opt := range opts {
		opt(&a)
	}
	return a
}

func withSize(size string) func(*Attribute) {
	return func(a *Attribute) { a.Size = size }
}
func primary() func(*Attribute)       { return func(a *Attribute) { a.Primary = true } }
func nullable() func(*Attribute)      { return func(a *Attribute) { a.Nullable = true } }
func unique() func(*Attribute)        { return func(a *Attribute) { a.Unique = true } }
func autoIncrement() func(*Attribute) { return func(a *Attribute) { a.AutoIncrement = true } }

func sampleEntity(name string, attributes []Attribute) Entity {
	return Entity{ID: Uid(), Kind: "entity", Name: name, Attributes: attributes}
}

func sampleAssociation(name string, links []AssociationLink, attributes []Attribute) Association {
	if attributes == nil {
		attributes = []Attribute{}
	}
	return Association{ID: Uid(), Kind: "association", Name: name, Links: links, Attributes: attributes}
}

func CreateSampleSchema() Schema {
	client := sampleEntity("Client", []Attribute{
		attr("id", TypeInteger, primary(), autoIncrement()),
		attr("nom", TypeVarchar, withSize("120")),
		attr("prenom", TypeVarchar, withSize("120"), nullable()),
		attr("email", TypeVarchar, withSize("190"), unique()),
		attr("date_inscription", TypeDate),
	})

	commande := sampleEntity("Commande", []Attribute{
		attr("id", TypeInteger, primary(), autoIncrement()),
		attr("numero", TypeVarchar, withSize("32"), unique()),
		attr("date_commande", TypeDatetime),
		attr("statut", TypeVarchar, withSize("20")),
		attr("total", TypeDecimal, withSize("10,2")),
	})

	produit := sampleEntity("Produit", []Attribute{
		attr("id", TypeInteger, primary(), autoIncrement()),
		attr("reference", TypeVarchar, withSize("40"), unique()),
		attr("libelle", TypeVarchar, withSize("160")),
		attr("prix", TypeDecimal, withSize("10,2")),
		attr("stock", TypeInteger),
		attr("actif", TypeBoolean),
	})

	categorie := sampleEntity("Categorie", []Attribute{
		attr("id", TypeInteger, primary(), autoIncrement()),
		attr("nom", TypeVarchar, withSize("80"), unique()),
		attr("description", TypeText, nullable()),
	})

	adresse := sampleEntity("Adresse", []Attribute{
		attr("id", TypeInteger, primary(), autoIncrement()),
		attr("rue", TypeVarchar, withSize("160")),
		attr("code_postal", TypeVarchar, withSize("10")),
		attr("ville", TypeVarchar, withSize("80")),
		attr("pays", TypeVarchar, withSize("80")),
	})

	passer := sampleAssociation("Passer", []AssociationLink{
		{EntityID: client.ID, Cardinality: Card0N},
		{EntityID: commande.ID, Cardinality: Card11},
	}, nil)

	contenir := sampleAssociation("Contenir", []AssociationLink{
		{EntityID: commande.ID, Cardinality: Card1N},
		{EntityID: produit.ID, Cardinality: Card0N},
	}, []Attribute{
		attr("quantite", TypeInteger),
		attr("prix_unitaire", TypeDecimal, withSize("10,2")),
	})

	classer := sampleAssociation("Classer", []AssociationLink{
		{EntityID: categorie.ID, Cardinality: Card0N},
		{EntityID: produit.ID, Cardinality: Card11},
	}, nil)

	livrer := sampleAssociation("Livrer", []AssociationLink{
		{EntityID: commande.ID, Cardinality: Card11},
		{EntityID: adresse.ID, Cardinality: Card1N},
	}, nil)

	note := Note{
		ID:   Uid(),
		Kind: "note",
		Text: "Contenir est une association porteuse : ses attributs (quantite, prix_unitaire) rejoignent la table de liaison.",
	}

	schema := Schema{
		Version:      1,
		Name:         "Boutique",
		Entities:     []Entity{client, commande, produit, categorie, adresse},
		Associations: []Association{passer, contenir, classer, livrer},
		Inheritances: []Inheritance{},
		Notes:        []Note{note},
	}
	return WithAutoLayout(schema)
}
