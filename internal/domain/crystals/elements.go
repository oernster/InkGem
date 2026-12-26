package crystals

// elements are the names of those in the structures, as a key writes them.
var elements = map[string]string{
	"H": "hydrogen", "Li": "lithium", "Be": "beryllium", "B": "boron", "C": "carbon", "O": "oxygen", "F": "fluorine", "Na": "sodium", "Mg": "magnesium",
	"Al": "aluminium", "Si": "silicon", "S": "sulfur", "K": "potassium", "Ca": "calcium", "Ti": "titanium", "Fe": "iron", "Zn": "zinc", "Zr": "zirconium",
}

// ElementName is an element's name by its symbol; the symbol where it is not known.
func ElementName(symbol string) string {
	if name, ok := elements[symbol]; ok {
		return name
	}
	return symbol
}
