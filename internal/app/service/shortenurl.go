package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"time"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/repository"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const defaultCodeLength = 7
const maxCodeGenerationAttempts = 10

var errCodeGenerationAttemptsExceeded = errors.New("unable to generate a unique short URL code")

// ShortenURL creates and stores shortened URL codes.
//
//go:generate mockery --name=ShortenURL --filename=shortenurl.go --outpkg svc_mocks
type ShortenURL interface {
	CreateShortenLink(ctx context.Context, url string, expireTime time.Duration) (string, error)
	GetUrlFromCode(ctx context.Context, code string) (string, error)
}

type shortenURL struct {
	r repository.URLStorage
}

// NewShortenURL creates a URL-shortening service backed by r.
func NewShortenURL(r repository.URLStorage) ShortenURL {
	return &shortenURL{r: r}
}

// CreateShortenLink generates a random code, stores the URL under that code,
// and returns the generated code.
func (s *shortenURL) CreateShortenLink(ctx context.Context, url string, expireTime time.Duration) (string, error) {
	for attempt := 0; attempt < maxCodeGenerationAttempts; attempt++ {
		code, err := generateCode()
		if err != nil {
			return "", err
		}

		created, err := s.r.StoreURLIfAbsent(ctx, code, url, expireTime)
		if err != nil {
			return "", err
		}
		if created {
			return code, nil
		}
	}

	return "", errCodeGenerationAttemptsExceeded
}

func generateCode() (string, error) {
	code := make([]byte, defaultCodeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		code[i] = charset[n.Int64()]
	}
	return string(code), nil
}

var ErrUrlDoesNotExist = errors.New("url does not exist")

func (s *shortenURL) GetUrlFromCode(ctx context.Context, code string) (string, error) {
	res, err := s.r.GetURL(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrUrlDoesNotExist) {
			return "", ErrUrlDoesNotExist
		}
		return "", err
	}
	return res, nil
}
