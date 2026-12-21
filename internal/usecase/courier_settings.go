package usecase

import (
	"context"
	"encoding/json"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
)

// ShippingCouriersKey is the site_contents key the admin edits
// (Konten Website → Kurir Pengiriman). No schema change: it reuses the
// generic key/value store.
const ShippingCouriersKey = "shipping_couriers"

// knownCouriers are the domestic courier codes the admin may enable.
var knownCouriers = map[string]bool{
	"jne": true, "sicepat": true, "jnt": true, "tiki": true, "pos": true,
	"ninja": true, "ide": true, "sap": true,
	"anteraja": true, "lion": true, "wahana": true, "sentral": true, "ncs": true,
}

// enabledCouriers returns the couriers the admin switched on. It falls back to
// the built-in set when nothing is saved yet or the saved value is unusable, so
// checkout never ends up with zero courier options.
func enabledCouriers(ctx context.Context, repo repository.SiteContentRepository) []string {
	if repo == nil {
		return defaultCouriers
	}
	row, err := repo.FindByKey(ctx, ShippingCouriersKey)
	if err != nil || row == nil {
		return defaultCouriers
	}
	var v struct {
		Couriers []string `json:"couriers"`
	}
	if json.Unmarshal([]byte(row.Value), &v) != nil {
		return defaultCouriers
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range v.Couriers {
		if knownCouriers[c] && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return defaultCouriers
	}
	return out
}

func courierEnabled(list []string, code string) bool {
	for _, c := range list {
		if c == code {
			return true
		}
	}
	return false
}

// defaultPackagingGrams is added to every parcel (box + wrapping) unless the
// admin saved another value.
const defaultPackagingGrams = 250

// maxPackagingGrams guards against a typo inflating every shipping quote.
const maxPackagingGrams = 5000

// packagingGrams returns the extra weight per parcel for box and wrapping.
// It lives in the same setting as the courier list (Konten Website → Kurir
// Pengiriman) and falls back to the default when not saved or invalid.
func packagingGrams(ctx context.Context, repo repository.SiteContentRepository) int {
	if repo == nil {
		return defaultPackagingGrams
	}
	row, err := repo.FindByKey(ctx, ShippingCouriersKey)
	if err != nil || row == nil {
		return defaultPackagingGrams
	}
	var v struct {
		PackagingGrams *int `json:"packaging_grams"`
	}
	if json.Unmarshal([]byte(row.Value), &v) != nil || v.PackagingGrams == nil {
		return defaultPackagingGrams
	}
	g := *v.PackagingGrams
	if g < 0 || g > maxPackagingGrams {
		return defaultPackagingGrams
	}
	return g
}
