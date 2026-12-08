package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/devchux/freesync/internal/service"
	"github.com/zalando/go-keyring"
)

const storageKeyringService = "FreeSync S3"

type s3Credentials struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

func (cfg *StorageSettings) LoadS3Credentials() error {
	if cfg.Provider != service.StorageS3 || cfg.S3.CredentialRef == "" {
		return nil
	}
	value, err := keyring.Get(storageKeyringService, cfg.S3.CredentialRef)
	if err != nil {
		return fmt.Errorf("load S3 credentials from the system credential store: %w", err)
	}
	var keys s3Credentials
	if err := json.Unmarshal([]byte(value), &keys); err != nil || keys.AccessKeyID == "" || keys.SecretAccessKey == "" {
		return errors.New("invalid S3 credentials in the system credential store")
	}
	cfg.S3.AccessKeyID = keys.AccessKeyID
	cfg.S3.SecretAccessKey = keys.SecretAccessKey
	cfg.S3.SessionToken = keys.SessionToken
	return nil
}

func (cfg StorageSettings) SaveWithStorageCredentials(save func(StorageSettings) error) error {
	if cfg.Provider != service.StorageS3 {
		cfg.S3 = service.S3StorageConfig{}
	}
	if cfg.Provider != service.StorageAzureBlob {
		cfg.AzureBlob = service.AzureBlobStorageConfig{}
	}
	if cfg.Provider != service.StorageCloudinary {
		cfg.Cloudinary = nil
	}
	switch cfg.Provider {
	case service.StorageAzureBlob:
		if cfg.AzureBlob.AccountKey == "" {
			return save(cfg)
		}
		return saveProviderSecret("FreeSync Azure", cfg.AzureBlob.AccountKey, func(ref string) error {
			cfg.AzureBlob.AccountKey = ""
			cfg.AzureBlob.CredentialRef = ref
			return save(cfg)
		})
	case service.StorageCloudinary:
		if cfg.Cloudinary == nil || cfg.Cloudinary.APISecret == "" {
			return save(cfg)
		}
		return saveProviderSecret("FreeSync Cloudinary", cfg.Cloudinary.APISecret, func(ref string) error {
			cloud := *cfg.Cloudinary
			cloud.APISecret = ""
			cloud.CredentialRef = ref
			cfg.Cloudinary = &cloud
			return save(cfg)
		})
	}
	if cfg.Provider != service.StorageS3 {
		return save(cfg)
	}
	if cfg.S3.AccessKeyID == "" && cfg.S3.SecretAccessKey == "" && cfg.S3.SessionToken == "" {
		return save(cfg)
	}
	if cfg.S3.AccessKeyID == "" || cfg.S3.SecretAccessKey == "" {
		return errors.New("both an S3 access key ID and secret access key are required")
	}
	keys := s3Credentials{cfg.S3.AccessKeyID, cfg.S3.SecretAccessKey, cfg.S3.SessionToken}
	value, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	var id [16]byte
	rand.Read(id[:])
	ref := hex.EncodeToString(id[:])
	if err := keyring.Set(storageKeyringService, ref, string(value)); err != nil {
		return fmt.Errorf("save S3 credentials in the system credential store: %w", err)
	}
	cfg.S3.CredentialRef = ref
	cfg.S3.AccessKeyID = ""
	cfg.S3.SecretAccessKey = ""
	cfg.S3.SessionToken = ""
	if err := save(cfg); err != nil {
		return errors.Join(err, keyring.Delete(storageKeyringService, ref))
	}
	return nil
}

func saveProviderSecret(serviceName, secret string, save func(string) error) error {
	var id [16]byte
	rand.Read(id[:])
	ref := hex.EncodeToString(id[:])
	if err := keyring.Set(serviceName, ref, secret); err != nil {
		return fmt.Errorf("save credentials in the system credential store: %w", err)
	}
	if err := save(ref); err != nil {
		return errors.Join(err, keyring.Delete(serviceName, ref))
	}
	return nil
}

func (cfg *StorageSettings) LoadProviderCredentials() error {
	switch cfg.Provider {
	case service.StorageAzureBlob:
		if cfg.AzureBlob.CredentialRef != "" {
			key, err := keyring.Get("FreeSync Azure", cfg.AzureBlob.CredentialRef)
			cfg.AzureBlob.AccountKey = key
			return err
		}
	case service.StorageCloudinary:
		if cfg.Cloudinary != nil && cfg.Cloudinary.CredentialRef != "" {
			secret, err := keyring.Get("FreeSync Cloudinary", cfg.Cloudinary.CredentialRef)
			cfg.Cloudinary.APISecret = secret
			return err
		}
	}
	return cfg.LoadS3Credentials()
}

func (cfg StorageSettings) DeleteStorageCredentials() error {
	var serviceName, ref string
	switch cfg.Provider {
	case service.StorageS3:
		serviceName, ref = storageKeyringService, cfg.S3.CredentialRef
	case service.StorageAzureBlob:
		serviceName, ref = "FreeSync Azure", cfg.AzureBlob.CredentialRef
	case service.StorageCloudinary:
		if cfg.Cloudinary != nil {
			serviceName, ref = "FreeSync Cloudinary", cfg.Cloudinary.CredentialRef
		}
	}
	if ref == "" {
		return nil
	}
	err := keyring.Delete(serviceName, ref)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
