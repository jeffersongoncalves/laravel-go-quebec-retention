![Laravel Go Quebec Retention](banners/laravel-go-quebec-retention.png)

# Laravel Go Quebec Retention

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-quebec-retention?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-retention/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-quebec-retention/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-retention/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-quebec-retention?style=flat-square)](LICENSE.md)

Quebec Law 25 retention (s. 23: destroy or anonymize once the purposes are achieved) for [Laravel for Go](https://go.laravel.com): once a column's retention period ends, anonymize it with its own strategy (`Keep` columns are nullified: the legal duty to keep them ended too). Runs daily; tombstones make it idempotent and let `quebec:retention-reapply` erase data a backup restore brought back. The work is the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine's, over the retention periods declared with [laravel-go-quebec](https://github.com/jeffersongoncalves/laravel-go-quebec).

Go port of [jeffersongoncalves/laravel-quebec-retention](https://github.com/jeffersongoncalves/laravel-quebec-retention).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.
>
> This module gives you tooling. It does not make you compliant on its own. Retention periods need legal review.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-quebec-retention
```

```go
import (
	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-retention"
)

laravel.Options{
	Packages: []laravel.Package{
		quebec.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				{Column: "name", Anonymize: privacy.Mask, Retention: privacy.Years(1)},
				{Column: "tax_id", Anonymize: privacy.Keep, Retention: privacy.Years(5)}, // fiscal duty
			}}}
		}),
		quebecretention.New(), // quebec:retention daily
	},
}
```

Periods count from the model's `RetentionStart` column (`created_at` by default). Tombstones live in the engine's tables, added by its migrations.

## Usage

```bash
your-app quebec:retention --dry-run   # Customer.name (1y): would anonymize 1
your-app quebec:retention
your-app quebec:retention-reapply     # after restoring a backup
```

```go
report, err := quebecretention.Run(ctx, false) // []privacy.RetentionRow{Model, Column, Retention, Records}
n, err := quebecretention.Reapply(ctx)
```

Errors come back as `error` (no hash key: `QUEBEC_HASH_KEY` / `APP_KEY`, query errors), never a silent zero. Differences from the PHP package: no events; the engine does the work and keeps the tombstones.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
