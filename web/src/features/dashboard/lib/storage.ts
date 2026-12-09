import type { MountStatus } from "@/features/dashboard/types";
import type { Provider, StorageFieldName, StorageProviderField, StorageSetupValues } from "@/features/dashboard/lib/storage-providers";

export function validateStorageField(field: StorageProviderField, value?: string) {
  const text = value?.trim() ?? "";
  if (!text)
    return field.optional || `Enter a value for ${field.label.toLowerCase()}.`;
  if (field.type === "url") {
    try {
      const url = new URL(text);
      if (
        (url.protocol === "https:" ||
          (field.name === "endpoint" && url.protocol === "http:")) &&
        url.hostname &&
        !url.username &&
        !url.password &&
        !text.includes("?") &&
        !text.includes("#")
      )
        return true;
    } catch {
      // Invalid URLs use the same guidance as unsupported URLs.
    }
    if (field.name === "endpoint")
      return "Enter an HTTP or HTTPS endpoint URL without credentials, a query, or a fragment.";
    return "Enter an HTTPS storage account URL without credentials, a query, or a fragment.";
  }
  return true;
}

export function readStorageSettings(provider: Provider, data: StorageSetupValues) {
  const get = (name: StorageFieldName) => data[name]?.trim() ?? "";
  switch (provider) {
    case "s3":
      return {
        provider: "s3" as const,
        s3: {
          bucket: get("bucket"),
          endpoint: data.s3Service === "aws" ? "" : get("endpoint"),
          region: data.s3Service === "r2" ? "auto" : get("region"),
          accessKeyId: get("accessKeyId"),
          secretAccessKey: get("secretAccessKey"),
          sessionToken: data.temporary ? get("sessionToken") : "",
        },
      };
    case "azure-blob":
      return {
        provider,
        azureBlob: {
          accountName: get("account"),
          serviceURL: get("url") || `https://${get("account")}.blob.core.windows.net`,
          container: get("container"),
          accountKey: data.azureAuth === "key" ? get("accountKey") : "",
        },
      };
    case "sftp":
      return {
        provider,
        privateKeyFile: get("key"),
        sftp: {
          address: get("address"),
          user: get("user"),
          root: get("root"),
          knownHostsFile: get("hosts"),
        },
      };
    case "cloudinary":
      return {
        provider,
        cloudinary: {
          cloudName: get("cloud"),
          apiKey: get("apiKey"),
          apiSecret: get("secret"),
        },
      };
  }
}

export function mountIsActive(status?: MountStatus) {
  return status?.state === "starting" || status?.state === "mounted" || status?.state === "stopping";
}
