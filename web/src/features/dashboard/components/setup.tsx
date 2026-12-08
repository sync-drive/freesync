import { Save } from "lucide-react";
import { useState } from "react";
import { useForm, useWatch, type SubmitHandler } from "react-hook-form";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/select";
import { toast } from "@/components/ui/toast";
import { S3_SERVICES, STORAGE_PROVIDERS, type StorageSetupValues } from "@/features/dashboard/lib/storage-providers";
import { readStorageSettings, validateStorageField } from "@/features/dashboard/lib/storage";
import type { SavedConnection } from "../types";
import { useSaveConnection } from "../hooks/storage";

export function DirectStorageSetup({ onSaved, connection }: { onSaved: (id: string, connection: SavedConnection) => void; connection?: SavedConnection }) {
  const {
    control,
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<StorageSetupValues>({
    defaultValues: { provider: connection?.provider ?? "", name: connection?.name ?? "", azureAuth: "identity", s3Service: "aws" },
    shouldUnregister: true,
  });
  const provider = useWatch({ control, name: "provider" });
  const azureAuth = useWatch({ control, name: "azureAuth" });
  const s3Service = useWatch({ control, name: "s3Service" });
  const temporary = useWatch({ control, name: "temporary" });
  const [advanced, setAdvanced] = useState(false);
  const [showSecrets, setShowSecrets] = useState(false);
  const [error, setError] = useState("");
  const save = useSaveConnection();

  const submit: SubmitHandler<StorageSetupValues> = async (data) => {
    if (!data.provider) return;
    setError("");
    try {
      const settings = readStorageSettings(data.provider, data);
      const { id, message } = await save.mutateAsync({
        name: data.name?.trim() ?? "",
        replaceId: connection?.id,
        settings,
        passphrase: data.passphrase ?? "",
      });
      toast.add({ title: connection ? "Connection updated" : "Storage connected", description: message });
      onSaved(id, { id, name: data.name?.trim() || connection?.name || "", provider: settings.provider });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Try again.");
    } finally {
      save.reset();
    }
  };

  const selected = provider ? STORAGE_PROVIDERS[provider] : undefined;
  const isS3 = provider === "s3";
  const fields = selected?.fields.filter(({ name }) =>
    (name !== "endpoint" || s3Service !== "aws") &&
    (name !== "region" || s3Service !== "r2") &&
    (name !== "sessionToken" || temporary) &&
    (name !== "accountKey" || azureAuth === "key") &&
    (name !== "url" || advanced) &&
    (name !== "account" || !advanced || azureAuth === "key")
  );
  return (
    <form noValidate onSubmit={handleSubmit(submit)}>
      <fieldset disabled={isSubmitting} className="flex min-w-0 flex-col gap-4">
        <FieldGroup className="gap-4">
          <Field data-invalid={Boolean(errors.provider)}>
            <FieldLabel htmlFor="direct-provider">Provider</FieldLabel>
            <NativeSelect
              id="direct-provider"
              className="w-full"
              required
              aria-invalid={Boolean(errors.provider)}
              aria-describedby={
                errors.provider ? "direct-provider-error" : undefined
              }
              {...register("provider", {
                required: "Choose a storage provider.",
              })}
            >
              <NativeSelectOption value="" disabled>
                Choose a provider
              </NativeSelectOption>
              {Object.entries(STORAGE_PROVIDERS).filter(([value]) => !connection || value === connection.provider).map(([value, item]) => (
                <NativeSelectOption key={value} value={value}>
                  {item.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            {selected && <FieldDescription>{provider === "azure-blob" && azureAuth === "key" ? "FreeSync saves the storage account key in your system credential store." : selected.hint}</FieldDescription>}
            {errors.provider && (
              <FieldError id="direct-provider-error">
                {errors.provider.message}
              </FieldError>
            )}
          </Field>
          {!connection && <Field data-invalid={Boolean(errors.name)}>
            <FieldLabel htmlFor="direct-name">Connection name</FieldLabel>
            <Input
              id="direct-name"
              required
              maxLength={80}
              aria-invalid={Boolean(errors.name)}
              aria-describedby={errors.name ? "direct-name-error" : undefined}
              {...register("name", {
                validate: (value) =>
                  Boolean(value.trim()) || "Enter a connection name.",
              })}
            />
            {errors.name && (
              <FieldError id="direct-name-error">
                {errors.name.message}
              </FieldError>
            )}
          </Field>}
          {provider === "azure-blob" && (
            <Field>
              <FieldLabel htmlFor="azure-auth">Authentication</FieldLabel>
              <NativeSelect id="azure-auth" {...register("azureAuth")}>
                <NativeSelectOption value="identity">Use an Azure identity</NativeSelectOption>
                <NativeSelectOption value="key">Use a storage account key</NativeSelectOption>
              </NativeSelect>
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={advanced} onChange={(event) => setAdvanced(event.target.checked)} />
                Use a custom endpoint
              </label>
            </Field>
          )}
          {isS3 && (
            <Field>
              <FieldLabel htmlFor="s3-service">S3 service</FieldLabel>
              <NativeSelect id="s3-service" {...register("s3Service")}>
                {Object.entries(S3_SERVICES).map(([value, label]) => (
                  <NativeSelectOption key={value} value={value}>{label}</NativeSelectOption>
                ))}
              </NativeSelect>
            </Field>
          )}
          {isS3 && (
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" {...register("temporary")} />
              Temporary credentials
            </label>
          )}
          {fields?.map((field) => {
            const error = errors[field.name];
            const id = `direct-${field.name}`;
            return (
              <Field
                key={`${provider}-${field.name}`}
                data-invalid={Boolean(error)}
              >
                <FieldLabel htmlFor={id}>{field.name === "region" && s3Service === "aws" ? "AWS region" : field.label}</FieldLabel>
                <Input
                  id={id}
                  type={field.type === "password" && showSecrets ? "text" : field.type ?? "text"}
                  required={!field.optional || field.name === "url" || field.name === "sessionToken"}
                  aria-invalid={Boolean(error)}
                  aria-describedby={error ? `${id}-error` : undefined}
                  {...register(field.name, {
                    validate: (value) => {
                      if (field.name === "account") {
                        return /^[a-z0-9]{3,24}$/.test(value?.trim() ?? "") || "Enter a valid Azure storage account name.";
                      }
                      return validateStorageField(field.name === "url" || field.name === "sessionToken" ? { ...field, optional: false } : field, value);
                    },
                  })}
                />
                {error && (
                  <FieldError id={`${id}-error`}>{error.message}</FieldError>
                )}
              </Field>
            );
          })}
          {fields?.some(({ type }) => type === "password") && (
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={showSecrets} onChange={(event) => setShowSecrets(event.target.checked)} />
              Show credentials
            </label>
          )}
        </FieldGroup>

        {error && (
          <Alert variant="destructive">
            <AlertTitle>Couldn’t connect</AlertTitle>
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        <Button type="submit" className="self-start">
          <Save aria-hidden="true" data-icon="inline-start" />
          {isSubmitting ? "Connecting…" : connection ? "Update connection" : "Connect"}
        </Button>
      </fieldset>
    </form>
  );
}
