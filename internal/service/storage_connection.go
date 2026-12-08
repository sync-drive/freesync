package service

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/aws/smithy-go"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// StorageConnectionMessage summarizes errors without displaying provider requests or credentials.
func StorageConnectionMessage(provider string, err error) string {
	if provider == StorageS3 {
		return s3ConnectionMessage(err)
	}
	var networkError net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &networkError) {
		return "Couldn’t reach storage. Check the address and network connection."
	}
	switch provider {
	case StorageAzureBlob:
		var response *azcore.ResponseError
		if errors.As(err, &response) {
			switch response.ErrorCode {
			case "ContainerNotFound":
				return "Azure couldn’t find the container. Check its name and storage account."
			case "AuthorizationPermissionMismatch":
				return "Azure denied access. Check that your identity can list blobs in the container."
			case "KeyBasedAuthenticationNotPermitted":
				return "This Azure storage account requires identity sign-in. Choose Use an Azure identity."
			case "AuthenticationFailed":
				return "Azure rejected the credentials. Check the account key or sign in again."
			}
			if response.StatusCode == 403 {
				return "Azure denied access. Check the credentials and the storage account’s network rules."
			}
		}
		return "Couldn’t connect to Azure. Check the storage account, container, and selected authentication method."
	case StorageSFTP:
		var hostKey *knownhosts.KeyError
		var encrypted *ssh.PassphraseMissingError
		switch {
		case errors.As(err, &hostKey):
			return "The SFTP host key could not be verified. Confirm the server fingerprint and update your known hosts file."
		case errors.As(err, &encrypted), strings.Contains(err.Error(), "decrypt"):
			return "Couldn’t unlock the SSH key. Check its passphrase."
		case errors.Is(err, os.ErrNotExist):
			return "Check that the SSH private key, known hosts file, and remote directory exist."
		}
		return "Couldn’t open the SFTP directory. Check the SSH username, key, and directory permissions."
	case StorageCloudinary:
		return "Couldn’t list Cloudinary assets. Check that the cloud name, API key, and API secret belong to the same product environment."
	default:
		return "Couldn’t open storage. Check the provider settings and credentials."
	}
}

func s3ConnectionMessage(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "The S3 endpoint timed out. Check the endpoint URL and network connection."
	}
	var apiError smithy.APIError
	if errors.As(err, &apiError) {
		switch apiError.ErrorCode() {
		case "NoSuchBucket", "NotFound":
			return "The S3 provider couldn’t find the bucket. Check the bucket name and endpoint."
		case "AccessDenied", "Forbidden":
			return "The S3 provider denied access. Check that the access key has permission to list this bucket."
		case "InvalidAccessKeyId", "InvalidToken", "ExpiredToken":
			return "The S3 provider rejected the credentials. Check the access key ID and any session token."
		case "SignatureDoesNotMatch", "AuthorizationHeaderMalformed":
			return "The S3 provider rejected the request signature. Check the secret access key, signing region, and endpoint."
		case "PermanentRedirect", "IncorrectEndpoint":
			return "The S3 provider expects a different endpoint. Check the endpoint and signing region for this bucket."
		}
	}
	var networkError net.Error
	if errors.As(err, &networkError) {
		return "FreeSync couldn’t reach the S3 endpoint. Check the URL and network connection."
	}
	return "Couldn’t list the S3 bucket. Check the endpoint, bucket name, signing region, and access keys."
}
