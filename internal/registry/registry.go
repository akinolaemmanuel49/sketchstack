package registry

import (
	"fmt"
	"slices"
	"strings"
)

const (
	DBNone     = "none"
	DBPostgres = "postgres"
	DBMongo    = "mongo"

	FeatureAuth   = "auth"
	FeatureUser   = "user"
	FeatureDocker = "docker"
)

// DriverSpec describes a database driver or ORM supported for a framework+database.
type DriverSpec struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Database    string `json:"database"` // "postgres" or "mongo"
	Description string `json:"description"`
}

// OptionSpec describes a stack-specific boolean toggle (e.g. Async, Pydantic, DRF).
type OptionSpec struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Default     bool   `json:"default"`
}

// FrameworkSpec describes a web framework within a language.
type FrameworkSpec struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Drivers     []DriverSpec `json:"drivers"`
	Options     []OptionSpec `json:"options,omitempty"`
}

// LanguageSpec describes a supported programming language and its frameworks.
type LanguageSpec struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	NeedsModulePath bool            `json:"needsModulePath"`
	Frameworks      []FrameworkSpec `json:"frameworks"`
}

// FeatureSpec describes an opt-in feature and its dependencies.
type FeatureSpec struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	DependsOn   []string `json:"dependsOn,omitempty"`
}

var goDrivers = []DriverSpec{
	{ID: "sqlx", Name: "sqlx + pgx", Database: DBPostgres, Description: "Lightweight SQL extensions over database/sql with pgx/v5"},
	{ID: "pgx", Name: "pgx/v5 Pool", Database: DBPostgres, Description: "Native high-performance PostgreSQL driver and pool"},
	{ID: "gorm", Name: "GORM", Database: DBPostgres, Description: "Full-featured Go ORM with PostgreSQL driver"},
	{ID: "mongo-driver", Name: "Official Mongo Driver", Database: DBMongo, Description: "Official MongoDB Go driver (v2)"},
}

var fastAPIDrivers = []DriverSpec{
	{ID: "sqlalchemy", Name: "SQLAlchemy 2.0", Database: DBPostgres, Description: "SQLAlchemy 2.0 ORM (asyncpg or psycopg)"},
	{ID: "psycopg", Name: "psycopg 3", Database: DBPostgres, Description: "Modern PostgreSQL adapter (sync & async)"},
	{ID: "motor", Name: "Motor", Database: DBMongo, Description: "Async MongoDB driver for Python"},
	{ID: "pymongo", Name: "PyMongo", Database: DBMongo, Description: "Official MongoDB driver (sync & async)"},
	{ID: "beanie", Name: "Beanie ODM", Database: DBMongo, Description: "Async Pydantic-based MongoDB ODM"},
}

var flaskDrivers = []DriverSpec{
	{ID: "sqlalchemy", Name: "SQLAlchemy 2.0", Database: DBPostgres, Description: "SQLAlchemy 2.0 ORM with psycopg 3"},
	{ID: "psycopg", Name: "psycopg 3", Database: DBPostgres, Description: "Modern PostgreSQL adapter (sync & async)"},
	{ID: "pymongo", Name: "PyMongo", Database: DBMongo, Description: "Official MongoDB Python driver"},
	{ID: "motor", Name: "Motor", Database: DBMongo, Description: "Async MongoDB driver"},
}

var djangoDrivers = []DriverSpec{
	{ID: "django-orm", Name: "Django ORM (psycopg 3)", Database: DBPostgres, Description: "Built-in Django ORM with psycopg 3"},
	{ID: "pymongo", Name: "PyMongo", Database: DBMongo, Description: "Official MongoDB driver alongside Django"},
}

var tsDrivers = []DriverSpec{
	{ID: "prisma", Name: "Prisma ORM", Database: DBPostgres, Description: "Type-safe Prisma client and schema migrations"},
	{ID: "drizzle", Name: "Drizzle ORM", Database: DBPostgres, Description: "Lightweight TypeScript SQL ORM with pg"},
	{ID: "typeorm", Name: "TypeORM", Database: DBPostgres, Description: "Decorator-based TypeScript ORM for PostgreSQL"},
	{ID: "mongoose", Name: "Mongoose", Database: DBMongo, Description: "Schema-based MongoDB ODM for Node.js"},
	{ID: "mongodb", Name: "MongoDB Driver", Database: DBMongo, Description: "Official MongoDB Node.js driver"},
}

var languages = []LanguageSpec{
	{
		ID:              "go",
		Name:            "Go",
		Description:     "Compiled, high-concurrency backend services",
		NeedsModulePath: true,
		Frameworks: []FrameworkSpec{
			{ID: "fiber", Name: "Fiber", Description: "Express-inspired fast HTTP framework", Drivers: goDrivers},
			{ID: "gin", Name: "Gin", Description: "High-performance HTTP web framework", Drivers: goDrivers},
			{ID: "echo", Name: "Echo", Description: "High performance, extensible, minimalist Go web framework", Drivers: goDrivers},
			{ID: "chi", Name: "Chi", Description: "Lightweight, idiomatic router for Go HTTP services", Drivers: goDrivers},
			{ID: "nethttp", Name: "net/http", Description: "Go 1.22+ standard library enhanced routing, zero router deps", Drivers: goDrivers},
		},
	},
	{
		ID:              "python",
		Name:            "Python",
		Description:     "Python 3.12+ typed backend services (FastAPI, Flask, Django)",
		NeedsModulePath: false,
		Frameworks: []FrameworkSpec{
			{
				ID:          "fastapi",
				Name:        "FastAPI",
				Description: "Modern, high-performance API framework with Pydantic v2",
				Drivers:     fastAPIDrivers,
				Options: []OptionSpec{
					{ID: "async", Name: "Async Mode", Description: "Use async/await handlers and async DB drivers", Default: true},
				},
			},
			{
				ID:          "flask",
				Name:        "Flask",
				Description: "Lightweight WSGI/ASGI microframework",
				Drivers:     flaskDrivers,
				Options: []OptionSpec{
					{ID: "pydantic", Name: "Pydantic v2", Description: "Use Pydantic v2 schemas & pydantic-settings (dataclasses when off)", Default: false},
					{ID: "async", Name: "Async Mode", Description: "Use async Flask views (flask[async])", Default: false},
				},
			},
			{
				ID:          "django",
				Name:        "Django",
				Description: "Batteries-included Python web framework (minimal deps by default)",
				Drivers:     djangoDrivers,
				Options: []OptionSpec{
					{ID: "drf", Name: "Django REST Framework", Description: "Use DRF serializers & APIViews (stdlib JsonResponse when off)", Default: false},
					{ID: "async", Name: "Async Mode", Description: "Use ASGI (uvicorn) and async views", Default: false},
				},
			},
		},
	},
	{
		ID:              "typescript",
		Name:            "TypeScript",
		Description:     "Modern Node.js / TypeScript backend services",
		NeedsModulePath: false,
		Frameworks: []FrameworkSpec{
			{ID: "nestjs", Name: "NestJS", Description: "Progressive, modular TypeScript framework with DI & class-validator", Drivers: tsDrivers},
			{ID: "express", Name: "Express", Description: "Minimalist Node.js web framework with Zod validation", Drivers: tsDrivers},
			{ID: "fastify", Name: "Fastify", Description: "Fast, low-overhead Node.js web framework with Zod validation", Drivers: tsDrivers},
			{ID: "hono", Name: "Hono", Description: "Ultrafast Web-Standards framework with @hono/node-server & Zod", Drivers: tsDrivers},
		},
	},
}

var features = []FeatureSpec{
	{
		ID:          FeatureUser,
		Name:        "User Module",
		Description: "User model, CRUD handlers, and REST endpoints",
	},
	{
		ID:          FeatureAuth,
		Name:        "JWT Auth",
		Description: "JWT authentication, password hashing, and auth middleware",
		DependsOn:   []string{FeatureUser},
	},
	{
		ID:          FeatureDocker,
		Name:        "Docker",
		Description: "Dockerfile and docker-compose.yml (with selected database)",
	},
}

// AllLanguages returns all registered languages.
func AllLanguages() []LanguageSpec {
	out := make([]LanguageSpec, len(languages))
	copy(out, languages)
	return out
}

// GetLanguage looks up a language by ID (case-insensitive).
func GetLanguage(id string) (LanguageSpec, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	for _, l := range languages {
		if l.ID == needle {
			return l, true
		}
	}
	return LanguageSpec{}, false
}

// GetFramework looks up a framework within a language (case-insensitive).
func GetFramework(langID, fwID string) (FrameworkSpec, bool) {
	lang, ok := GetLanguage(langID)
	if !ok {
		return FrameworkSpec{}, false
	}
	needle := strings.ToLower(strings.TrimSpace(fwID))
	for _, fw := range lang.Frameworks {
		if fw.ID == needle {
			return fw, true
		}
	}
	return FrameworkSpec{}, false
}

// ValidDrivers returns drivers matching the given language, framework, and database.
func ValidDrivers(langID, fwID, db string) []DriverSpec {
	fw, ok := GetFramework(langID, fwID)
	if !ok {
		return nil
	}
	dbNorm := strings.ToLower(strings.TrimSpace(db))
	if dbNorm == "" || dbNorm == DBNone {
		return nil
	}
	var out []DriverSpec
	for _, d := range fw.Drivers {
		if d.Database == dbNorm {
			out = append(out, d)
		}
	}
	return out
}

// DefaultDriver returns the default driver ID for a language, framework, and database.
func DefaultDriver(langID, fwID, db string) string {
	drivers := ValidDrivers(langID, fwID, db)
	if len(drivers) == 0 {
		return ""
	}
	return drivers[0].ID
}

// AllFeatures returns all registered features.
func AllFeatures() []FeatureSpec {
	out := make([]FeatureSpec, len(features))
	copy(out, features)
	return out
}

// GetFeature looks up a feature by ID.
func GetFeature(id string) (FeatureSpec, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	for _, f := range features {
		if f.ID == needle {
			return f, true
		}
	}
	return FeatureSpec{}, false
}

// DependentFeatures returns enabled features that depend on targetFeature.
func DependentFeatures(targetFeature string, enabled []string) []string {
	target := strings.ToLower(strings.TrimSpace(targetFeature))
	var deps []string
	for _, f := range features {
		if !slices.Contains(enabled, f.ID) {
			continue
		}
		if slices.Contains(f.DependsOn, target) {
			deps = append(deps, f.ID)
		}
	}
	return deps
}

// NormalizeFeatureID maps legacy TUI names or aliases to canonical feature IDs.
func NormalizeFeatureID(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "jwt auth", "auth":
		return FeatureAuth
	case "user module", "user", "users":
		return FeatureUser
	case "docker":
		return FeatureDocker
	case "postgresql", "postgres":
		return DBPostgres
	case "mongodb", "mongo":
		return DBMongo
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

// ValidateSelection validates language, framework, database, and driver selections.
func ValidateSelection(langID, fwID, db, driver string) error {
	lang, ok := GetLanguage(langID)
	if !ok {
		return fmt.Errorf("unsupported language %q", langID)
	}
	if _, ok := GetFramework(lang.ID, fwID); !ok {
		return fmt.Errorf("unsupported framework %q for language %q", fwID, lang.ID)
	}
	dbNorm := strings.ToLower(strings.TrimSpace(db))
	if dbNorm == "" {
		dbNorm = DBNone
	}
	if dbNorm != DBNone && dbNorm != DBPostgres && dbNorm != DBMongo {
		return fmt.Errorf("unsupported database %q (expected none, postgres, or mongo)", db)
	}
	if dbNorm == DBNone {
		return nil
	}
	drivers := ValidDrivers(lang.ID, fwID, dbNorm)
	if driver == "" {
		return nil
	}
	for _, d := range drivers {
		if d.ID == strings.ToLower(strings.TrimSpace(driver)) {
			return nil
		}
	}
	return fmt.Errorf("unsupported driver %q for %s/%s with %s", driver, lang.ID, fwID, dbNorm)
}
