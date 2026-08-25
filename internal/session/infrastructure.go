package session

type KeyRotation struct {
	Current  string
	Previous string
}

func (k *KeyRotation) Rotate(next string) { k.Previous = k.Current; k.Current = next }
