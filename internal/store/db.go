package store

type DB struct {
	Name string
}

func NewDB(name string) *DB {
	return &DB{Name: name}
}
