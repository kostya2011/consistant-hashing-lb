package hash

type Hasher interface {
	AddNode(node string)
	RemoveNode(node string) error
	FindNodeFor(key string) (string, error)
}
