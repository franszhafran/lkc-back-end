package telemetry

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

const gormContextKey = "otel_telemetry"

// GormPlugin is an OpenTelemetry plugin for GORM
type GormPlugin struct {
	tel *Telemetry
}

func NewGormPlugin(tel *Telemetry) *GormPlugin {
	return &GormPlugin{tel: tel}
}

func (p *GormPlugin) Name() string {
	return "otel_telemetry"
}

func (p *GormPlugin) Initialize(db *gorm.DB) error {
	hasOtelDisabled := !p.tel.IsEnabled()
	if hasOtelDisabled {
		return nil
	}

	// Register callbacks
	if err := db.Callback().Create().Before("gorm:create").Register("otel:before_create", p.before); err != nil {
		return err
	}
	if err := db.Callback().Create().After("gorm:create").Register("otel:after_create", p.after); err != nil {
		return err
	}

	if err := db.Callback().Query().Before("gorm:query").Register("otel:before_query", p.before); err != nil {
		return err
	}
	if err := db.Callback().Query().After("gorm:query").Register("otel:after_query", p.after); err != nil {
		return err
	}

	if err := db.Callback().Update().Before("gorm:update").Register("otel:before_update", p.before); err != nil {
		return err
	}
	if err := db.Callback().Update().After("gorm:update").Register("otel:after_update", p.after); err != nil {
		return err
	}

	if err := db.Callback().Delete().Before("gorm:delete").Register("otel:before_delete", p.before); err != nil {
		return err
	}
	if err := db.Callback().Delete().After("gorm:delete").Register("otel:after_delete", p.after); err != nil {
		return err
	}

	if err := db.Callback().Row().Before("gorm:row").Register("otel:before_row", p.before); err != nil {
		return err
	}
	if err := db.Callback().Row().After("gorm:row").Register("otel:after_row", p.after); err != nil {
		return err
	}

	if err := db.Callback().Raw().Before("gorm:raw").Register("otel:before_raw", p.before); err != nil {
		return err
	}
	if err := db.Callback().Raw().After("gorm:raw").Register("otel:after_raw", p.after); err != nil {
		return err
	}

	return nil
}

func (p *GormPlugin) before(db *gorm.DB) {
	hasOtelDisabled := !p.tel.IsEnabled()
	if hasOtelDisabled {
		return
	}

	ctx := db.Statement.Context
	operation := getOperation(db)

	ctx, span := p.tel.StartSpan(ctx,
		fmt.Sprintf("db.%s", operation),
		attribute.String("db.system", "postgresql"),
		attribute.String("db.operation", operation),
		attribute.String("db.table", db.Statement.Table),
	)

	db.Statement.Context = ctx
	db.InstanceSet(gormContextKey, span)
}

func (p *GormPlugin) after(db *gorm.DB) {
	hasOtelDisabled := !p.tel.IsEnabled()
	if hasOtelDisabled {
		return
	}

	spanValue, exists := db.InstanceGet(gormContextKey)
	notExists := !exists
	if notExists {
		return
	}

	span, ok := spanValue.(trace.Span)
	notOk := !ok
	if notOk {
		return
	}
	defer span.End()

	// Add SQL query to span
	hasSql := db.Statement.SQL.String() != ""
	if hasSql {
		p.tel.SetAttributes(span,
			attribute.String("db.statement", db.Statement.SQL.String()),
		)
	}

	// Add rows affected
	rowsAffected := db.Statement.RowsAffected
	p.tel.SetAttributes(span,
		attribute.Int64("db.rows_affected", rowsAffected),
	)

	// Record error if exists
	hasError := db.Error != nil
	if hasError {
		p.tel.RecordError(span, db.Error)
		span.SetStatus(codes.Error, db.Error.Error())
	} else {
		span.SetStatus(codes.Ok, "")
	}
}

func getOperation(db *gorm.DB) string {
	switch {
	case db.Statement.Schema != nil:
		switch db.Statement.ReflectValue.Kind() {
		case 23: // reflect.Slice
			return "query"
		default:
			if db.Statement.SQL.String() != "" {
				if db.Statement.RowsAffected > 0 {
					return "update"
				}
			}
			return "create"
		}
	default:
		return "raw"
	}
}
