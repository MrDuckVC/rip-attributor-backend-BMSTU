package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"attributor/internal/app/ds"
)

type feedStore interface {
	CorpusBatch(context.Context, string, func([]uint) ([]uint, error)) ([]uint, error)
}

func (h *Handler) sessionFeed(ctx *gin.Context, id *uint, next bool) (*ds.Corpus, error) {
	request := ctx.Request.Context()
	if id != nil && !next {
		return h.Repository.GetFeed(request, id, false)
	}
	key := feedSessionKey(ctx)
	rotated := false
	candidates, err := h.Feed.CorpusBatch(request, key, func(batch []uint) ([]uint, error) {
		rotated = len(batch) == 0 || (next && id != nil && batch[len(batch)-1] == *id)
		if rotated {
			return h.Repository.RandomCorpusIDs(request, batch)
		}
		return batch, nil
	})
	if err != nil {
		return nil, err
	}
	if !rotated {
		candidates = afterCorpus(candidates, id)
	}
	for _, candidate := range candidates {
		corpus, err := h.Repository.GetFeed(request, &candidate, false)
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return corpus, err
		}
	}
	// The remaining candidates may have been deleted since the batch was created.
	if len(candidates) != 0 {
		fresh, err := h.Feed.CorpusBatch(request, key, func(batch []uint) ([]uint, error) {
			return h.Repository.RandomCorpusIDs(request, batch)
		})
		if err != nil {
			return nil, err
		}
		for _, candidate := range fresh {
			corpus, err := h.Repository.GetFeed(request, &candidate, false)
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return corpus, err
			}
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func afterCorpus(batch []uint, id *uint) []uint {
	if id != nil {
		for i, candidate := range batch {
			if candidate == *id {
				return batch[i+1:]
			}
		}
	}
	return batch
}

func feedSessionKey(ctx *gin.Context) string {
	key := fmt.Sprintf("author.%d", currentUser(ctx))
	if currentUser(ctx) == 0 {
		cookie, _ := ctx.Cookie("attributor_corpus_feed")
		session, err := uuid.Parse(cookie)
		if err != nil {
			session = uuid.New()
			http.SetCookie(ctx.Writer, &http.Cookie{Name: "attributor_corpus_feed", Value: session.String(), Path: "/api/corpora", HttpOnly: true, Secure: ctx.Request.TLS != nil || ctx.GetHeader("X-Forwarded-Proto") == "https", SameSite: http.SameSiteLaxMode, MaxAge: 86400})
		}
		key = "guest." + session.String()
	}
	return key
}
