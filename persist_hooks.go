package handovertoken

import "github.com/LYH2263/go-handovertoken/internal/store"

func tokenToRecord(t Token, secret string) store.TokenRecord {
	return store.TokenRecord{
		ID: t.ID, Subject: t.Subject, Issuer: t.Issuer, Holder: t.Holder,
		Payload: t.Payload, State: string(t.State), Secret: secret,
		IssuedAt: t.IssuedAt, LeaseExpiresAt: t.LeaseExpiresAt,
		ConsumedAt: t.ConsumedAt, RevokedAt: t.RevokedAt,
		Consumer: t.Consumer, RenewCount: t.RenewCount,
		TTLNanos: int64(t.TTL), RevokeReason: t.RevokeReason,
	}
}

func recordToToken(r store.TokenRecord) Token {
	return Token{
		ID: r.ID, Subject: r.Subject, Issuer: r.Issuer, Holder: r.Holder,
		Payload: r.Payload, State: TokenState(r.State),
		IssuedAt: r.IssuedAt, LeaseExpiresAt: r.LeaseExpiresAt,
		ConsumedAt: r.ConsumedAt, RevokedAt: r.RevokedAt,
		Consumer: r.Consumer, RenewCount: r.RenewCount,
		TTL: r.TTL(), RevokeReason: r.RevokeReason,
	}
}
