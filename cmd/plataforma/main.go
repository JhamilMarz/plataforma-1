// Comando plataforma: el servidor y sus tareas de administración.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/plataforma"
)

const uso = `uso: plataforma <comando>
  preparar              aplica migraciones y configura Keycloak; se corre en cada despliegue
  servir                atiende peticiones
  super-admin <correo>  invita a un super admin`

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := ejecutar(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func ejecutar(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(uso)
	}
	cfg, err := plataforma.LeerConfig()
	if err != nil {
		return err
	}
	switch {
	case args[0] == "preparar" && len(args) == 1:
		return plataforma.Preparar(ctx, cfg)
	case args[0] == "servir" && len(args) == 1:
		return conPlataforma(ctx, cfg, func(p *plataforma.Plataforma) error { return servir(ctx, cfg, p) })
	case args[0] == "super-admin" && len(args) == 2:
		return conPlataforma(ctx, cfg, func(p *plataforma.Plataforma) error {
			if err := p.InvitarSuperAdmin(ctx, args[1]); err != nil {
				return err
			}
			fmt.Println("Invitación enviada. Vence en 7 días.")
			return nil
		})
	}
	return errors.New(uso)
}

func conPlataforma(ctx context.Context, cfg plataforma.Config, f func(*plataforma.Plataforma) error) error {
	bd, err := pgxpool.New(ctx, cfg.AppURL)
	if err != nil {
		return err
	}
	defer bd.Close()
	p, err := plataforma.Nueva(ctx, cfg, bd, slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	return f(p)
}

func servir(ctx context.Context, cfg plataforma.Config, p *plataforma.Plataforma) error {
	go p.Limpiar(ctx)
	srv := &http.Server{Addr: cfg.Direccion, Handler: p, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10}
	listo := make(chan struct{})
	go func() {
		defer close(listo)
		<-ctx.Done()
		fin, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelar()
		srv.Shutdown(fin)
	}()
	slog.Info("plataforma lista", "url", cfg.URLPublica)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-listo
	return nil
}
