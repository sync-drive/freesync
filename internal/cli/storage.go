package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/devchux/freesync/internal/config"
	"github.com/devchux/freesync/internal/service"
	"golang.org/x/term"
)

func configureProvider(conditionalMoves *bool) error {
	settingsFile, err := config.SettingsPath()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(settingsFile), "storage.json")
	interactive := term.IsTerminal(int(os.Stdin.Fd()))
	reader := bufio.NewScanner(os.Stdin)
	var cfg config.StorageSettings
	var entries []service.DriveEntry
	answers := make(map[string]string)
	for {
		cfg, err = promptStorage(reader, interactive, answers)
		if err == nil {
			entries, err = openStorageRoot(cfg)
		}
		if err == nil {
			break
		}
		if !interactive || errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			return err
		}
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprint(os.Stderr, "Change connection settings? [Y/n]: ")
		if !reader.Scan() || strings.EqualFold(strings.TrimSpace(reader.Text()), "n") {
			return err
		}
	}
	previous, _ := config.LoadStorageSettings(path)
	if cfg.Provider == service.StorageS3 && cfg.S3.Endpoint != "" {
		if conditionalMoves != nil {
			cfg.S3.ConditionalCopyMoves = *conditionalMoves
		} else if interactive && previous.Provider == service.StorageS3 && cfg.S3.Endpoint == previous.S3.Endpoint {
			cfg.S3.ConditionalCopyMoves = previous.S3.ConditionalCopyMoves
		}
	}

	if err := cfg.SaveWithStorageCredentials(func(saved config.StorageSettings) error {
		return config.WriteSettings(path, saved)
	}); err != nil {
		return fmt.Errorf("save storage settings: %w", err)
	}
	if err := previous.DeleteStorageCredentials(); err != nil {
		fmt.Fprintln(os.Stderr, "Remove the previous credentials from your system credential store.")
	}
	fmt.Fprintf(os.Stderr, "Connected to %s (%d entries). Run freesync drive mount to mount it.\n", storageTarget(cfg), len(entries))
	return nil
}

func promptStorage(reader *bufio.Scanner, interactive bool, answers map[string]string) (config.StorageSettings, error) {
	var cfg config.StorageSettings
	var inputErr error
	ask := func(label string) string {
		previous := answers[label]
		if interactive && previous != "" {
			fmt.Fprintf(os.Stderr, "%s [%s]: ", strings.TrimSuffix(label, ": "), previous)
		} else {
			fmt.Fprint(os.Stderr, label)
		}
		if !reader.Scan() {
			inputErr = reader.Err()
			if inputErr == nil {
				inputErr = io.EOF
			}
			return ""
		}
		value := strings.TrimSpace(reader.Text())
		if interactive && value == "" {
			return previous
		}
		answers[label] = value
		return value
	}
	askSecret := func(label string) (string, error) {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			value := ask(label)
			return value, inputErr
		}
		if answers[label] != "" {
			fmt.Fprintf(os.Stderr, "%s [Enter to keep]: ", strings.TrimSuffix(label, ": "))
		} else {
			fmt.Fprint(os.Stderr, label)
		}
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		defer clear(value)
		if err != nil {
			return "", err
		}
		secret := strings.TrimSpace(string(value))
		if secret == "" {
			return answers[label], nil
		}
		answers[label] = secret
		return secret, nil
	}
	if interactive {
		fmt.Fprintln(os.Stderr, "1. S3-compatible storage\n2. Azure Blob Storage\n3. SFTP\n4. Cloudinary")
	}
	choice := strings.ToLower(ask("Storage provider: "))
	switch choice {
	case "1", "aws", "r2":
		cfg.Provider = service.StorageS3
	case "2":
		cfg.Provider = service.StorageAzureBlob
	case "3":
		cfg.Provider = service.StorageSFTP
	case "4":
		cfg.Provider = service.StorageCloudinary
	default:
		cfg.Provider = choice
	}
	if inputErr != nil {
		return cfg, inputErr
	}
	switch cfg.Provider {
	case service.StorageS3:
		if interactive && (choice == "1" || choice == "s3") {
			fmt.Fprintln(os.Stderr, "1. Amazon S3\n2. Cloudflare R2\n3. Other S3-compatible storage")
			switch strings.ToLower(ask("S3 service: ")) {
			case "1", "aws":
				choice = "aws"
			case "2", "r2":
				choice = "r2"
			case "3", "custom":
				choice = "custom"
			default:
				if inputErr != nil {
					return cfg, inputErr
				}
				return cfg, errors.New("choose an S3 service")
			}
		}
		cfg.S3.Bucket = ask("Bucket name: ")
		if choice != "aws" {
			cfg.S3.Endpoint = ask("S3 endpoint URL: ")
			if !interactive && choice == "s3" && cfg.S3.Endpoint != "" {
				cfg.S3.ConditionalCopyMoves = strings.EqualFold(ask("Enable conditional server-side moves? [y/N]: "), "y")
			}
		}
		if choice == "r2" {
			cfg.S3.Region = "auto"
		} else {
			cfg.S3.Region = ask("Signing region: ")
		}
		cfg.S3.AccessKeyID = ask("S3 access key ID: ")
		var err error
		cfg.S3.SecretAccessKey, err = askSecret("S3 secret access key: ")
		if err != nil {
			return cfg, err
		}
		if inputErr != nil {
			return cfg, inputErr
		}
		if cfg.S3.Region == "" || cfg.S3.AccessKeyID == "" || cfg.S3.SecretAccessKey == "" {
			return cfg, errors.New("S3 signing region, access key ID, and secret access key are required")
		}
		if !interactive || strings.EqualFold(ask("Use temporary credentials? [y/N]: "), "y") {
			cfg.S3.SessionToken, err = askSecret("S3 session token: ")
			if !interactive && errors.Is(err, io.EOF) {
				inputErr, err = nil, nil
			}
			if err != nil {
				return cfg, err
			}
			if interactive && cfg.S3.SessionToken == "" {
				return cfg, errors.New("enter the session token for your temporary credentials")
			}
		}
	case service.StorageAzureBlob:
		if interactive {
			method := ask("Authentication [1 Azure identity, 2 storage account key] (default 1): ")
			if method != "" && method != "1" && method != "2" {
				return cfg, errors.New("choose an Azure authentication method")
			}
			account := ask("Storage account name: ")
			cfg.AzureBlob.AccountName = account
			cfg.AzureBlob.ServiceURL = ask("Custom storage account URL [optional]: ")
			if cfg.AzureBlob.ServiceURL == "" && account != "" {
				cfg.AzureBlob.ServiceURL = "https://" + account + ".blob.core.windows.net"
			}
			cfg.AzureBlob.Container = ask("Container name: ")
			if method == "2" {
				key, err := askSecret("Storage account key: ")
				if err != nil {
					return cfg, err
				}
				if key == "" {
					return cfg, errors.New("enter the Azure storage account key")
				}
				cfg.AzureBlob.AccountKey = key
			}
		} else {
			cfg.AzureBlob.ServiceURL = ask("Azure storage account URL: ")
			cfg.AzureBlob.Container = ask("Azure container name: ")
		}

	case service.StorageSFTP:
		cfg.SFTP.Address = ask("SFTP hostname or address (default port 22): ")
		cfg.SFTP.User = ask("SSH username: ")
		cfg.SFTP.Root = ask("Remote directory: ")
		keyPath := ask("SSH private key file: ")
		hosts := ask("Known hosts file [default ~/.ssh/known_hosts]: ")
		if keyPath == "" {
			if inputErr != nil {
				return cfg, inputErr
			}
			return cfg, errors.New("SSH private key file is required")
		}
		if hosts == "" {
			hosts = "~/.ssh/known_hosts"
		}
		var err error
		cfg.PrivateKeyFile, err = config.LocalStoragePath(keyPath)
		if err != nil {
			return cfg, err
		}
		cfg.SFTP.KnownHostsFile, err = config.LocalStoragePath(hosts)
		if err != nil {
			return cfg, err
		}
	case service.StorageCloudinary:
		cloud := &service.CloudinaryStorageConfig{
			CloudName: ask("Cloudinary cloud name: "),
			APIKey:    ask("Cloudinary API key: "),
		}
		if err := reader.Err(); err != nil {
			return cfg, err
		}
		var err error
		cloud.APISecret, err = askSecret("Cloudinary API secret: ")
		if err != nil {
			return cfg, err
		}
		cfg.Cloudinary = cloud
	default:
		return cfg, fmt.Errorf("unsupported storage provider %q", cfg.Provider)
	}
	return cfg, inputErr
}

func openStorageRoot(cfg config.StorageSettings) ([]service.DriveEntry, error) {
	cfg, err := config.LoadStorageCredentials(cfg)
	if err != nil {
		return nil, errors.New(service.StorageConnectionMessage(cfg.Provider, err))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	store, err := service.NewStorage(ctx, cfg.StorageConfig)
	if err == nil {
		var entries []service.DriveEntry
		entries, err = store.ReadDir(ctx, "")
		if err == nil {
			return entries, nil
		}
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return nil, ctx.Err()
	}
	return nil, errors.New(service.StorageConnectionMessage(cfg.Provider, err))
}

func storageTarget(cfg config.StorageSettings) string {
	switch cfg.Provider {
	case service.StorageS3:
		return cfg.S3.Bucket
	case service.StorageAzureBlob:
		return cfg.AzureBlob.Container
	case service.StorageSFTP:
		return cfg.SFTP.Address
	case service.StorageCloudinary:
		return cfg.Cloudinary.CloudName
	}
	return cfg.Provider
}

func disconnectStorage() error {
	settings, err := config.SettingsPath()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(settings), "storage.json")
	cfg, err := config.LoadStorageSettings(path)
	if err == nil {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := cfg.DeleteStorageCredentials(); err != nil {
			fmt.Fprintln(os.Stderr, "Storage disconnected. Remove its saved credentials from your system credential store.")
			return nil
		}
	} else if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		return err
	}
	fmt.Fprintln(os.Stderr, "Direct storage disconnected.")
	return nil
}
