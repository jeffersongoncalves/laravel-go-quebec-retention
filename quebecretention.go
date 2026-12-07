// Package quebecretention is Quebec Law 25 retention (s. 23: destroy or anonymize once the
// purposes are achieved) for Laravel for Go: once a column's retention period ends, anonymize it
// with its own strategy (Keep columns are nullified: the legal duty to keep them ended too). Runs
// daily; tombstones make it idempotent and let quebec:retention-reapply erase data a backup
// restore brought back. The work is the laravel-go-privacy engine's, over the retention periods
// declared on the quebec fields.
package quebecretention

import (
	"context"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Run anonymizes what expired (or only counts it, dryRun): one row per model column with a
// retention period.
func Run(ctx context.Context, dryRun bool) ([]privacy.RetentionRow, error) {
	return privacy.From(ctx).ApplyRetention(ctx, dryRun)
}

// Reapply re-anonymizes tombstoned columns that came back and returns how many.
func Reapply(ctx context.Context) (int, error) { return privacy.From(ctx).Reapply(ctx) }

// RetentionCommand is quebec:retention [--dry-run].
type RetentionCommand struct{ dryRun bool }

func (*RetentionCommand) Name() string { return "quebec:retention" }
func (*RetentionCommand) Description() string {
	return "Anonymize personal information whose Law 25 retention period ended"
}
func (c *RetentionCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.dryRun, "dry-run", false, "Only count the records that would be anonymized")
}
func (c *RetentionCommand) Run(ctx context.Context, out *console.Console) error {
	report, err := Run(ctx, c.dryRun)
	if err != nil {
		return err
	}
	if len(report) == 0 {
		out.Info("No personal information with a retention period declared.")
	}
	verb := "anonymized"
	if c.dryRun {
		verb = "would anonymize"
	}
	for _, row := range report {
		out.Linef("%s.%s (%s): %s %d", row.Model, row.Column, row.Retention, verb, row.Records)
	}
	return nil
}

// ReapplyCommand is quebec:retention-reapply.
type ReapplyCommand struct{}

func (ReapplyCommand) Name() string { return "quebec:retention-reapply" }
func (ReapplyCommand) Description() string {
	return "Re-anonymize tombstoned columns that came back (backup restore)"
}
func (ReapplyCommand) Run(ctx context.Context, out *console.Console) error {
	n, err := Reapply(ctx)
	if err != nil {
		return err
	}
	out.Infof("%d column(s) re-anonymized.", n)
	return nil
}

// Package registers both commands and runs the retention daily.
type Package struct{}

// New returns the package.
func New() *Package { return &Package{} }

// Register adds the commands and the daily run.
func (*Package) Register(app *laravel.Registrar) error {
	app.Commands(&RetentionCommand{}, ReapplyCommand{})
	app.Schedule(func(_ context.Context, s *schedule.Schedule) {
		s.Call("quebec:retention", func(ctx context.Context) error {
			_, err := Run(ctx, false)
			return err
		}).Daily()
	})
	return nil
}
