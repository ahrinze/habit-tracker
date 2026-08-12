package tokenizer

import "context"

type Tokenizer struct{}

func NewTokenizer() *Tokenizer {
	return &Tokenizer{}
}

func (t *Tokenizer) GenerateAccessToken(ctx context.Context) (string, error) {
	return "", nil
}

func (t *Tokenizer) GenerateRefreshToken(ctx context.Context) (string, error) {
	return "", nil
}

func (t *Tokenizer) VerifyRefreshToken(ctx context.Context, token string) error {
	return nil
}

func (t *Tokenizer) VerifyAccessToken(ctx context.Context, token string) error {
	return nil
}
