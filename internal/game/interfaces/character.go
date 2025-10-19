package interfaces

type Character interface {
	Do(string) bool
	GetIsPlayer() bool
	GetPic() string
	GetName() string
	GetId() int
}
