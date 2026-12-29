package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	app "github.com/dure-one/dure-mycart/internal"
	"github.com/dure-one/dure-mycart/internal/models"
	"github.com/dure-one/dure-mycart/pkg/update"
)

// cmdServe creates and returns the serve command.
func cmdServe() *cobra.Command {
	var noSite, devMode bool
	var httpAddr, httpsAddr, tlsCert, tlsKey string

	cmd := &cobra.Command{
		Use:   "serve [flags]",
		Short: "Starts the web server (default to 0.0.0.0:8080)",
		Run: func(_ *cobra.Command, _ []string) {
			handleCommandError(app.NewApp(resolveDB(), httpAddr, httpsAddr, noSite, devMode, "sqlc", tlsCert, tlsKey))
		},
	}

	cmd.PersistentFlags().StringVar(&httpAddr, "http", "0.0.0.0:8080", "server address")
	cmd.PersistentFlags().StringVar(&httpsAddr, "https", "", "https server address (auto TLS)")
	cmd.PersistentFlags().StringVar(&tlsCert, "tls-cert", "", "TLS certificate: PEM content or file path (overrides MYCART_TLS_CERT)")
	cmd.PersistentFlags().StringVar(&tlsKey, "tls-key", "", "TLS private key: PEM content or file path (overrides MYCART_TLS_KEY)")
	cmd.PersistentFlags().BoolVar(&noSite, "no-site", false, "disable create site")
	cmd.PersistentFlags().BoolVar(&devMode, "dev", false, "develop mode")

	if err := cmd.PersistentFlags().MarkHidden("dev"); err != nil {
		fmt.Println("warning: failed to hide dev flag:", err)
	}

	return cmd
}

// cmdInstall creates and returns the install command.
func cmdInstall() *cobra.Command {
	var email, password, domain string
	var sellerEnabled bool
	var sellerBizName, sellerRep, sellerCS, sellerRegNum, sellerAddr, sellerLicense, sellerEmail string

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Create the admin account (first-time setup)",
		Run: func(_ *cobra.Command, _ []string) {
			install := &models.Install{
				Email:    email,
				Password: password,
				Domain:   domain,
			}
			if sellerEnabled || sellerBizName != "" || sellerRep != "" || sellerCS != "" ||
				sellerRegNum != "" || sellerAddr != "" || sellerLicense != "" || sellerEmail != "" {
				install.Sellerinfo = &models.Sellerinfo{
					Enabled:           sellerEnabled,
					BusinessName:      sellerBizName,
					Representative:    sellerRep,
					CustomerService:   sellerCS,
					BusinessRegNumber: sellerRegNum,
					BusinessAddress:   sellerAddr,
					EcommerceLicense:  sellerLicense,
					Email:             sellerEmail,
				}
			}
			handleCommandError(app.InstallAdmin(context.Background(), resolveDB(), install))
			fmt.Println("Cart installed successfully")
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "admin email address")
	cmd.Flags().StringVar(&password, "password", "", "admin password (6-72 chars)")
	cmd.Flags().StringVar(&domain, "domain", "localhost", "public store domain")
	_ = cmd.MarkFlagRequired("email")
	_ = cmd.MarkFlagRequired("password")

	cmd.Flags().BoolVar(&sellerEnabled, "seller-enabled", false, "enable seller info display (Korean e-commerce disclosure)")
	cmd.Flags().StringVar(&sellerBizName, "seller-business-name", "", "business name")
	cmd.Flags().StringVar(&sellerRep, "seller-representative", "", "representative name")
	cmd.Flags().StringVar(&sellerCS, "seller-customer-service", "", "customer service contact")
	cmd.Flags().StringVar(&sellerRegNum, "seller-business-reg-number", "", "business registration number")
	cmd.Flags().StringVar(&sellerAddr, "seller-business-address", "", "business address")
	cmd.Flags().StringVar(&sellerLicense, "seller-ecommerce-license", "", "e-commerce license number")
	cmd.Flags().StringVar(&sellerEmail, "seller-email", "", "seller contact email")

	return cmd
}

// cmdInit creates and returns the init command.
func cmdInit() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Creating the basic structure",
		Run: func(_ *cobra.Command, _ []string) {
			handleCommandError(app.Init(resolveDB()))
		},
	}
}

// cmdUpdate creates and returns the update command.
func cmdUpdate() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Updating the application to the latest version",
		Run: func(_ *cobra.Command, _ []string) {
			cfg := &update.Config{
				Owner:             "shurco",
				Repo:              "mycart",
				CurrentVersion:    version,
				ArchiveExecutable: "mycart",
			}

			if err := update.Init(cfg); err != nil {
				handleCommandError(err)
				return
			}

			handleCommandError(app.Migrate(resolveDB()))
		},
	}
}

// cmdMigrate creates and returns the migrate command.
func cmdMigrate() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Migrate on the latest version of database schema",
		Run: func(_ *cobra.Command, _ []string) {
			handleCommandError(app.Migrate(resolveDB()))
		},
	}
}
