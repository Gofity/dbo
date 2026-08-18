package dbo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Gofity/gokit"
	"github.com/fatih/color"

	"gorm.io/gorm"
)

type SeederEntry interface {
	Name() string
	Handler(db *gorm.DB) (err error)
}

type Runner func(db *gorm.DB) (err error)

type Instance struct {
	opts Options
	db   *gorm.DB
}

func (x *Instance) Run(db *gorm.DB, runners []Runner) (err error) {
	db, err = x.Get(O{DB: db})

	if err != nil {
		return
	}

	for _, runner := range runners {
		tx := db.Session(&gorm.Session{})
		err = runner(tx)

		if err != nil {
			break
		}
	}

	return
}

func (x *Instance) Get(options ...O) (db *gorm.DB, err error) {
	opts := x.dbOptions(options...)

	if db = opts.DB; db == nil {
		db = NewSession(x.db)
	}

	if db == nil {
		err = errors.New("Database connection not found")
		return
	}

	db = db.Session(&gorm.Session{})

	// Add Clauses
	if len(opts.Clauses) > 0 {
		db = db.Clauses(opts.Clauses...).Session(&gorm.Session{})
	}

	// Add Scopes
	if len(opts.Scopes) > 0 {
		db = db.Scopes(opts.Scopes...).Session(&gorm.Session{})
	}

	return
}

func (x *Instance) WithCancel(options ...O) (db *gorm.DB, cancel context.CancelFunc, err error) {
	opts := x.dbOptions(options...)

	db, err = x.Get(opts)

	if err != nil {
		return
	}

	ctx, cancel := opts.newContext()

	db = db.WithContext(ctx)

	return
}

func (x *Instance) Migrate(models ...any) (err error) {
	color.New(color.FgMagenta).Print("Running Database Migration... ")

	db, err := x.Get()

	if err != nil {
		return
	}

	switch x.opts.getDriver() {
	case DRIVER_MYSQL:
		db = db.Set("gorm:table_options", fmt.Sprintf(
			"ENGINE=%s CHARSET=%s COLLATE=%s",
			x.opts.getEngine(),
			x.opts.getCharset(),
			x.opts.getCollation(),
		))
	}

	err = db.AutoMigrate(models...)

	if err != nil {
		return
	}

	color.New(color.FgMagenta).Println("Completed!")
	fmt.Println()

	return
}

func (x *Instance) RunMigration(models ...any) gokit.Runner {
	return func() (err error) {
		return x.Migrate(models...)
	}
}

func (x *Instance) Seed(entries ...SeederEntry) (err error) {
	magenta := color.New(color.FgMagenta)

	magenta.Println("Running Database Seeders...")

	db, err := x.Get()

	if err != nil {
		return
	}

	for _, entry := range entries {
		err = x.seed(NewSession(db), entry)

		if err != nil {
			return
		}
	}

	magenta.Println("Database Seeders Completed!")

	fmt.Println()

	return
}

func (x *Instance) RunSeeders(seeders ...SeederEntry) gokit.Runner {
	return func() (err error) {
		return x.Seed(seeders...)
	}
}

func (x *Instance) seed(db *gorm.DB, entry SeederEntry) (err error) {
	name := strings.TrimSpace(entry.Name())

	name = color.New(color.FgBlue).Sprint(name)
	fmt.Printf("Seeding %v... ", name)

	err = entry.Handler(db)

	if err != nil {
		return
	}

	color.New(color.FgGreen).Println("Completed!")

	return
}

func (x *Instance) dbOptions(options ...O) O {
	if len(options) > 0 {
		return options[0]
	}

	return O{}
}
