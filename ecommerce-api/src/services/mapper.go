package services

// CategoryMapper maps category names to IDs and vice versa
var CategoryMapper = map[string]int32{
	"Electronics":    1,
	"Books":         2,
	"Home & Garden": 3,
	"Clothing":      4,
	"Sports":        5,
	"Toys":          6,
	"Automotive":    7,
	"Health":        8,
	"Beauty":        9,
	"Food":          10,
	"Music":         11,
	"Office":        12,
}

// CategoryIDToName maps category IDs back to names (reverse mapping)
var CategoryIDToName = map[int32]string{
	1:  "Electronics",
	2:  "Books",
	3:  "Home & Garden",
	4:  "Clothing",
	5:  "Sports",
	6:  "Toys",
	7:  "Automotive",
	8:  "Health",
	9:  "Beauty",
	10: "Food",
	11: "Music",
	12: "Office",
}

// GetCategoryID returns the ID for a given category name
func GetCategoryID(name string) (int32, bool) {
	id, exists := CategoryMapper[name]
	return id, exists
}

// GetCategoryName returns the name for a given category ID
func GetCategoryName(id int32) (string, bool) {
	name, exists := CategoryIDToName[id]
	return name, exists
}