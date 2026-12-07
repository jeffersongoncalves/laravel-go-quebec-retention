package quebecretention_test

import (
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-retention"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestAnonymizesOnceAndReappliesAfterARestore(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			quebec.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "name", Anonymize: privacy.Mask, Retention: privacy.Years(1)},
					{Column: "tax_id", Anonymize: privacy.Keep, Retention: privacy.Years(5)},
				}}}
			}),
			quebecretention.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":         "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"QUEBEC_HASH_KEY": "quebec-secret",
		"DATABASE_URL":    "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("name").Nullable()
		t.String("tax_id").Nullable()
		t.Timestamp("created_at")
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("customers").Insert(ctx, db.Values{"name": "Ana", "tax_id": "123", "created_at": time.Now().AddDate(-2, 0, 0)}); err != nil {
		t.Fatal(err)
	}
	name := func() string { return must(db.Table("customers").Pluck[string](ctx, "name"))[0] }

	total := 0
	for _, row := range must(quebecretention.Run(ctx, true)) {
		total += row.Records
	}
	if total != 1 || name() != "Ana" {
		t.Fatalf("dry run: %d records, name %q: only name expired, nothing changes", total, name())
	}

	client.Command("quebec:retention").AssertSuccessful().AssertOutputContains("Customer.name (1y): anonymized 1")
	if name() != "A**" {
		t.Errorf("name = %q", name())
	}
	must(quebecretention.Run(ctx, false))
	if name() != "A**" {
		t.Errorf("anonymized twice: %q", name())
	}

	if _, err := db.Table("customers").Update(ctx, db.Values{"name": "Ana"}); err != nil {
		t.Fatal(err)
	}
	if n := must(quebecretention.Reapply(ctx)); n != 1 || name() != "A**" {
		t.Errorf("reapply = %d, name %q: the restored value is erased again", n, name())
	}
	client.Command("quebec:retention-reapply").AssertSuccessful().AssertErrorOutputContains("0 column(s)")
}
