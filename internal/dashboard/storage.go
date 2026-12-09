package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/devchux/freesync/internal/config"
	"github.com/devchux/freesync/internal/httpapi"
	"github.com/devchux/freesync/internal/service"
)

type dashboardStorage struct {
	fileMutations sync.Mutex
	transfers     map[string]fileTransfer
	ctx           context.Context
	dir           string
	mountState
}

func dashboardJSON(w http.ResponseWriter, status int, value any) {
	_ = httpapi.WriteLocalJSON(w, status, value)
}

type setupAction uint8

const (
	testConnection setupAction = iota
	saveConnection
	mountConnection
)

func (d *dashboardStorage) test(w http.ResponseWriter, r *http.Request) {
	d.setup(w, r, testConnection)
}

func (d *dashboardStorage) save(w http.ResponseWriter, r *http.Request) {
	d.setup(w, r, saveConnection)
}

func (d *dashboardStorage) mount(w http.ResponseWriter, r *http.Request) {
	d.setup(w, r, mountConnection)
}

func (d *dashboardStorage) setup(w http.ResponseWriter, r *http.Request, action setupAction) {
	if !localMutation(w, r) {
		return
	}
	var input struct {
		ReplaceID    string                 `json:"replaceId"`
		Name         string                 `json:"name"`
		ConnectionID string                 `json:"connectionId"`
		Settings     config.StorageSettings `json:"settings"`
		Passphrase   string                 `json:"passphrase"`
		Writable     bool                   `json:"writable"`
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if mediaType != "application/json" || decoder.Decode(&input) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	mount := action == mountConnection
	save := action == saveConnection
	if save {
		input.Name = strings.TrimSpace(input.Name)
		if input.ReplaceID == "" && (input.Name == "" || len([]rune(input.Name)) > 80 || strings.EqualFold(input.Name, "Default connection")) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	if input.ReplaceID != "" && !save {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if input.Settings.S3.CredentialRef != "" || input.Settings.AzureBlob.CredentialRef != "" ||
		(input.Settings.Cloudinary != nil && input.Settings.Cloudinary.CredentialRef != "") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var mountCtx context.Context
	if mount {
		if d.mountDrive == nil {
			w.WriteHeader(http.StatusNotImplemented)
			return
		}
		mountCtx = d.reserveMount(input.ConnectionID)
		if mountCtx == nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
	}
	handedOff := false
	defer func() {
		if mount && !handedOff {
			d.finishMount("idle")
		}
	}()

	if input.ConnectionID != "" {
		if !mount {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		saved, err := readDashboardConnection(d.dir, input.ConnectionID)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				w.WriteHeader(http.StatusNotFound)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			return
		}
		input.Settings = saved.Settings
	}
	passphrase := []byte(input.Passphrase)
	defer clear(passphrase)
	cfg, err := prepareDashboardStorage(input.Settings, passphrase)
	if err != nil {
		dashboardJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": service.StorageConnectionMessage(input.Settings.Provider, err)})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if mountCtx != nil {
		detach := context.AfterFunc(mountCtx, cancel)
		defer detach()
	}
	store, err := service.NewStorage(ctx, cfg.StorageConfig)
	if err == nil {
		_, err = store.ReadDir(ctx, "")
	}
	if ctx.Err() != nil {
		dashboardJSON(w, http.StatusRequestTimeout, map[string]string{"message": "The connection timed out. Check the provider address and network connection."})
		return
	}
	if err != nil {
		dashboardJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": service.StorageConnectionMessage(cfg.Provider, err)})
		return
	}
	if save {
		d.mu.Lock()
		defer d.mu.Unlock()
		id := connectionID(input.Name)
		var previous savedDashboardConnection
		if input.ReplaceID != "" {
			id = input.ReplaceID
			previous, err = readDashboardConnection(d.dir, id)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if previous.Settings.Provider != cfg.Provider {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if cfg.Provider == service.StorageS3 && cfg.S3.Endpoint == previous.Settings.S3.Endpoint {
				cfg.S3.ConditionalCopyMoves = previous.Settings.S3.ConditionalCopyMoves
			}
			if d.done != nil && (d.status.ConnectionID == id || id == "default") {
				dashboardJSON(w, http.StatusConflict, map[string]string{"message": "Unmount this drive before updating credentials."})
				return
			}
		}
		err := cfg.SaveWithStorageCredentials(func(saved config.StorageSettings) error {
			switch id {
			case input.ReplaceID:
				if id == "default" {
					return config.WriteSettings(filepath.Join(d.dir, "storage.json"), saved)
				}
				return config.WriteSettings(filepath.Join(d.dir, "connections", id+".json"), savedDashboardConnection{previous.Name, saved})
			default:
				return saveDashboardConnection(d.dir, savedDashboardConnection{input.Name, saved})
			}
		})

		if errors.Is(err, os.ErrExist) {
			w.WriteHeader(http.StatusConflict)
		} else if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			result := map[string]string{"id": id}
			if err := previous.Settings.DeleteStorageCredentials(); err != nil {
				result["message"] = "Remove the previous credentials from your system credential store."
			}
			dashboardJSON(w, http.StatusCreated, result)
		}
		return
	}
	if !mount {
		dashboardJSON(w, http.StatusOK, struct {
			Writable bool `json:"writable"`
		}{store.WritableMount()})
		return
	}
	if input.Writable && !store.WritableMount() {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	configDir := d.dir
	writes, err := d.directMountWrites(cfg.StorageConfig, input.Writable)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if ctx.Err() != nil || mountCtx.Err() != nil {
		w.WriteHeader(http.StatusRequestTimeout)
		return
	}
	if input.ConnectionID == "" {
		if err := cfg.SaveWithStorageCredentials(func(saved config.StorageSettings) error {
			return config.WriteSettings(filepath.Join(configDir, "storage.json"), saved)
		}); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	d.mu.Lock()
	err = mountCtx.Err()
	if err == nil {
		err = config.WriteSettings(filepath.Join(d.dir, "mount.json"), directMountPreference{
			ConnectionID: input.ConnectionID, Writable: input.Writable,
		})
	}
	d.mu.Unlock()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	handedOff = true
	d.launchMount(mountCtx, store, writes, input.ConnectionID, config.StorageCachePath(configDir, cfg.StorageConfig))
	w.WriteHeader(http.StatusAccepted)
}

func prepareDashboardStorage(cfg config.StorageSettings, passphrase []byte) (config.StorageSettings, error) {
	if err := cfg.LoadProviderCredentials(); err != nil {
		return cfg, err
	}
	if cfg.Provider != service.StorageSFTP {
		return cfg, nil
	}
	if strings.TrimSpace(cfg.PrivateKeyFile) == "" {
		return cfg, errors.New("SSH private key file is required")
	}
	if strings.TrimSpace(cfg.SFTP.KnownHostsFile) == "" {
		cfg.SFTP.KnownHostsFile = "~/.ssh/known_hosts"
	}
	var err error
	cfg.PrivateKeyFile, err = config.LocalStoragePath(cfg.PrivateKeyFile)
	if err != nil {
		return cfg, err
	}
	cfg.SFTP.KnownHostsFile, err = config.LocalStoragePath(cfg.SFTP.KnownHostsFile)
	if err != nil {
		return cfg, err
	}
	return config.LoadStorageSignerWithPassphrase(cfg, passphrase, false)
}
