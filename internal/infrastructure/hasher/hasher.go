package hasher

import "context"

type Hasher struct{}

func NewHasher() *Hasher {
	return &Hasher{}
}

func (h *Hasher) Compare(ctx context.Context, hash string, text string) error {
	return nil
}

func (h *Hasher) Hash(ctx context.Context, text string) (string, error) {
	return "", nil
}
