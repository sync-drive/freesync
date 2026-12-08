export type Provider = "s3" | "azure-blob" | "sftp" | "cloudinary";

export type S3Service = "aws" | "r2" | "custom";

export type StorageFieldName =
  | "account"
  | "accountKey"
  | "bucket"
  | "endpoint"
  | "region"
  | "accessKeyId"
  | "secretAccessKey"
  | "sessionToken"
  | "url"
  | "container"
  | "address"
  | "user"
  | "root"
  | "key"
  | "passphrase"
  | "hosts"
  | "cloud"
  | "apiKey"
  | "secret";
export type StorageSetupValues = { provider: Provider | ""; name: string; s3Service?: S3Service; azureAuth?: string; temporary?: boolean } & Partial<
  Record<StorageFieldName, string>
>;
export type StorageProviderField = {
  name: StorageFieldName;
  label: string;
  type?: string;
  optional?: boolean;
  placeholder?: string;
};

export const STORAGE_PROVIDERS: Record<
  Provider,
  { label: string; hint: string; fields: StorageProviderField[] }
> = {
  s3: {
    label: "S3-compatible storage",
    hint: "Use the access keys issued by your storage provider. FreeSync saves them in your system credential store.",
    fields: [
      { name: "bucket", label: "Bucket name" },
      { name: "endpoint", label: "Endpoint URL", type: "url" },
      {
        name: "region",
        label: "Signing region",
      },
      { name: "accessKeyId", label: "Access key ID" },
      { name: "secretAccessKey", label: "Secret access key", type: "password" },
      {
        name: "sessionToken",
        label: "Session token (temporary credentials only)",
        type: "password",
        optional: true,
      },
    ],
  },
  "azure-blob": {
    label: "Azure Blob Storage",
    hint: "Uses the Azure credentials available to FreeSync on this computer.",
    fields: [
      { name: "account", label: "Storage account name" },
      { name: "url", label: "Custom storage account URL", type: "url", optional: true },
      { name: "accountKey", label: "Storage account key", type: "password" },
      { name: "container", label: "Container name" },
    ],
  },
  sftp: {
    label: "SFTP",
    hint: "Use a local SSH private key and a known hosts file. If your key has a passphrase, you’ll enter it again when mounting.",
    fields: [
      { name: "address", label: "Server hostname or address" },
      { name: "user", label: "SSH username" },
      { name: "root", label: "Remote directory" },
      { name: "key", label: "Private key file path" },
      {
        name: "passphrase",
        label: "Private key passphrase",
        type: "password",
        optional: true,
      },
      {
        name: "hosts",
        label: "Known hosts file path (defaults to your SSH known hosts)",
        optional: true,
      },
    ],
  },
  cloudinary: {
    label: "Cloudinary",
    hint: "Use the API credentials for one Cloudinary product environment. Mounts are read-only.",
    fields: [
      { name: "cloud", label: "Cloud name" },
      { name: "apiKey", label: "API key" },
      { name: "secret", label: "API secret", type: "password" },
    ],
  },
};

export const S3_SERVICES: Record<S3Service, string> = {
  aws: "Amazon S3",
  r2: "Cloudflare R2",
  custom: "Other S3-compatible storage",
};
