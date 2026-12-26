package anfitrion

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"regexp"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
)

//go:embed migraciones/*.sql
var propias embed.FS

// RolApp es el usuario de PostgreSQL con el que se conecta la aplicación.
const RolApp = "plataforma_app"

var reMigracion = regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)

// Migrar deja la base al día: primero lo común y luego cada módulo. Se
// conecta con el rol migrador, nunca con el de la aplicación.
func Migrar(ctx context.Context, url string, modulos ...sdk.Modulo) error {
	return MigrarCon(ctx, url, nil, modulos...)
}

// Esquema es un esquema de la propia plataforma. Sus migraciones están en la
// carpeta "migraciones" y ellas mismas dan permisos a RolApp.
type Esquema struct {
	Nombre   string
	Archivos fs.FS
}

// MigrarCon aplica también los esquemas de la plataforma, antes que los módulos.
func MigrarCon(ctx context.Context, url string, esquemas []Esquema, modulos ...sdk.Modulo) error {
	c, err := pgx.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer c.Close(ctx)

	// Evita que dos instancias migren a la vez. Se libera al desconectar.
	if _, err := c.Exec(ctx, `SELECT pg_advisory_lock(727001)`); err != nil {
		return err
	}
	if _, err := c.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS sdk;
		CREATE TABLE IF NOT EXISTS sdk.migracion (
		  modulo      text NOT NULL,
		  archivo     text NOT NULL,
		  huella      text NOT NULL,
		  aplicada_en timestamptz NOT NULL DEFAULT now(),
		  PRIMARY KEY (modulo, archivo)
		)`); err != nil {
		return fmt.Errorf("preparar migraciones: %w", err)
	}
	if err := aplicar(ctx, c, "sdk", propias, "migraciones"); err != nil {
		return err
	}
	for _, e := range esquemas {
		if _, err := c.Exec(ctx, fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS %[1]s; GRANT USAGE ON SCHEMA %[1]s TO %[2]s`, e.Nombre, RolApp)); err != nil {
			return fmt.Errorf("preparar %s: %w", e.Nombre, err)
		}
		if err := aplicar(ctx, c, e.Nombre, e.Archivos, "migraciones"); err != nil {
			return err
		}
	}
	for _, m := range modulos {
		man, err := sdk.LeerManifiesto(m.Archivos())
		if err != nil {
			return err
		}
		if err := migrarModulo(ctx, c, man, m.Archivos()); err != nil {
			return err
		}
	}
	return nil
}

func migrarModulo(ctx context.Context, c *pgx.Conn, man sdk.Manifiesto, f fs.FS) error {
	// man.ID ya fue validado como identificador simple.
	esquema, rol := man.ID, "mod_"+man.ID
	if _, err := c.Exec(ctx, fmt.Sprintf(`
		CREATE SCHEMA IF NOT EXISTS %[1]s;
		DO $$ BEGIN CREATE ROLE %[2]s NOLOGIN;
		EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL; END $$;
		GRANT %[2]s TO %[3]s WITH INHERIT FALSE, SET TRUE`, esquema, rol, RolApp)); err != nil {
		return fmt.Errorf("preparar %s: %w", esquema, err)
	}
	if err := aplicar(ctx, c, man.ID, f, "datos/migraciones"); err != nil {
		return err
	}
	// Sin TRUNCATE, porque se salta RLS.
	_, err := c.Exec(ctx, fmt.Sprintf(`
		GRANT USAGE ON SCHEMA %[1]s, sdk TO %[2]s;
		GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %[1]s TO %[2]s;
		GRANT USAGE ON ALL SEQUENCES IN SCHEMA %[1]s TO %[2]s;
		GRANT INSERT ON sdk.auditoria TO %[2]s`, esquema, rol))
	if err != nil {
		return fmt.Errorf("permisos de %s: %w", esquema, err)
	}
	return nil
}

func aplicar(ctx context.Context, c *pgx.Conn, modulo string, f fs.FS, dir string) error {
	archivos, err := fs.ReadDir(f, dir) // ordenados por nombre
	if err != nil {
		return fmt.Errorf("%s: %w", modulo, err)
	}
	for _, a := range archivos {
		if !reMigracion.MatchString(a.Name()) {
			return fmt.Errorf("%s: la migración %q debe llamarse 0001_nombre.sql", modulo, a.Name())
		}
		b, err := fs.ReadFile(f, path.Join(dir, a.Name()))
		if err != nil {
			return err
		}
		if err := aplicarUna(ctx, c, modulo, a.Name(), b); err != nil {
			return fmt.Errorf("%s/%s: %w", modulo, a.Name(), err)
		}
	}
	return nil
}

func aplicarUna(ctx context.Context, c *pgx.Conn, modulo, archivo string, contenido []byte) error {
	suma := sha256.Sum256(contenido)
	huella := hex.EncodeToString(suma[:])
	return pgx.BeginFunc(ctx, c, func(tx pgx.Tx) error {
		var anterior string
		err := tx.QueryRow(ctx, `SELECT huella FROM sdk.migracion WHERE modulo = $1 AND archivo = $2`, modulo, archivo).Scan(&anterior)
		switch {
		case err == nil && anterior == huella:
			return nil
		case err == nil:
			return fmt.Errorf("ya se aplicó y su contenido cambió: agrega una migración nueva")
		case err != pgx.ErrNoRows:
			return err
		}
		if _, err := tx.Exec(ctx, string(contenido)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO sdk.migracion (modulo, archivo, huella) VALUES ($1, $2, $3)`, modulo, archivo, huella)
		return err
	})
}
