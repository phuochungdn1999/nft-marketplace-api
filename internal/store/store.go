package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

type Listing struct {
	ID          string    `json:"id"`
	Seller      string    `json:"seller"`
	TokenAddr   string    `json:"tokenAddress"`
	TokenID     string    `json:"tokenId"`
	PriceWei    string    `json:"priceWei"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (s *Store) IssueNonce(ctx context.Context, wallet string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	nonce := hex.EncodeToString(b)
	_, err := s.db.Exec(ctx,
		`INSERT INTO auth_nonces(wallet, nonce, expires_at)
		 VALUES($1, $2, now() + interval '5 minutes')
		 ON CONFLICT (wallet) DO UPDATE SET nonce=EXCLUDED.nonce, expires_at=EXCLUDED.expires_at`,
		wallet, nonce)
	return nonce, err
}

func (s *Store) ConsumeNonce(ctx context.Context, wallet string) (string, error) {
	var nonce string
	err := s.db.QueryRow(ctx,
		`DELETE FROM auth_nonces WHERE wallet=$1 AND expires_at > now() RETURNING nonce`,
		wallet).Scan(&nonce)
	if err != nil {
		return "", errors.New("nonce expired or not found")
	}
	return nonce, nil
}

func (s *Store) UpsertUser(ctx context.Context, wallet string) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO users(wallet) VALUES($1) ON CONFLICT(wallet) DO NOTHING`, wallet)
	return err
}

func (s *Store) CreateListing(ctx context.Context, idemKey, seller, tokenAddr, tokenID, priceWei string) (*Listing, error) {
	if idemKey != "" {
		if l, err := s.findByIdem(ctx, idemKey); err == nil {
			return l, nil
		}
	}
	id := uuid.NewString()
	row := s.db.QueryRow(ctx,
		`INSERT INTO listings(id, seller, token_address, token_id, price_wei, status, idem_key)
		 VALUES($1,$2,$3,$4,$5,'open',NULLIF($6,''))
		 RETURNING id, seller, token_address, token_id, price_wei, status, created_at`,
		id, seller, tokenAddr, tokenID, priceWei, idemKey)
	var l Listing
	if err := row.Scan(&l.ID, &l.Seller, &l.TokenAddr, &l.TokenID, &l.PriceWei, &l.Status, &l.CreatedAt); err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *Store) findByIdem(ctx context.Context, key string) (*Listing, error) {
	row := s.db.QueryRow(ctx,
		`SELECT id, seller, token_address, token_id, price_wei, status, created_at
		   FROM listings WHERE idem_key=$1`, key)
	var l Listing
	err := row.Scan(&l.ID, &l.Seller, &l.TokenAddr, &l.TokenID, &l.PriceWei, &l.Status, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *Store) ListListings(ctx context.Context, limit int) ([]Listing, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.Query(ctx,
		`SELECT id, seller, token_address, token_id, price_wei, status, created_at
		   FROM listings WHERE status='open' ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(&l.ID, &l.Seller, &l.TokenAddr, &l.TokenID, &l.PriceWei, &l.Status, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) CreateOffer(ctx context.Context, listingID, buyer, amountWei string) (string, error) {
	id := uuid.NewString()
	_, err := s.db.Exec(ctx,
		`INSERT INTO offers(id, listing_id, buyer, amount_wei) VALUES($1,$2,$3,$4)`,
		id, listingID, buyer, amountWei)
	return id, err
}
