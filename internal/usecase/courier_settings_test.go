package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
)

type fakeContentRepo struct {
	val string
	err error
}

func (f fakeContentRepo) FindAll(context.Context) ([]entity.SiteContent, error) { return nil, nil }
func (f fakeContentRepo) FindByKey(context.Context, string) (*entity.SiteContent, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &entity.SiteContent{Value: f.val}, nil
}
func (f fakeContentRepo) Upsert(context.Context, *entity.SiteContent) error { return nil }
func (f fakeContentRepo) Delete(context.Context, string) error              { return nil }

func TestEnabledCouriers(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		repo fakeContentRepo
		want []string
	}{
		{"belum disimpan -> bawaan", fakeContentRepo{err: errors.New("not found")}, defaultCouriers},
		{"pilihan admin", fakeContentRepo{val: `{"couriers":["jne","jnt","jne"]}`}, []string{"jne", "jnt"}},
		{"kode asing dibuang", fakeContentRepo{val: `{"couriers":["jne","cod"]}`}, []string{"jne"}},
		{"kosong -> bawaan", fakeContentRepo{val: `{"couriers":[]}`}, defaultCouriers},
		{"rusak -> bawaan", fakeContentRepo{val: `nope`}, defaultCouriers},
	}
	for _, c := range cases {
		if got := enabledCouriers(ctx, c.repo); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
	if courierEnabled([]string{"jne"}, "jnt") || !courierEnabled([]string{"jne"}, "jne") {
		t.Error("courierEnabled salah")
	}
}

func TestPackagingGrams(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		repo fakeContentRepo
		want int
	}{
		{"belum disimpan", fakeContentRepo{err: errors.New("x")}, defaultPackagingGrams},
		{"tanpa field", fakeContentRepo{val: `{"couriers":["jne"]}`}, defaultPackagingGrams},
		{"diisi admin", fakeContentRepo{val: `{"couriers":["jne"],"packaging_grams":400}`}, 400},
		{"nol boleh", fakeContentRepo{val: `{"packaging_grams":0}`}, 0},
		{"negatif -> bawaan", fakeContentRepo{val: `{"packaging_grams":-5}`}, defaultPackagingGrams},
		{"terlalu besar -> bawaan", fakeContentRepo{val: `{"packaging_grams":99999}`}, defaultPackagingGrams},
	}
	for _, c := range cases {
		if got := packagingGrams(ctx, c.repo); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}
