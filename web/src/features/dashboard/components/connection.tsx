import { useNavigate } from "react-router-dom";
import { storageFilesURL } from "@/utils/urls";
import { useQueryClient } from "@tanstack/react-query";
import { QUERY_KEYS } from "@/utils/constants";
import { DirectStorageSetup } from "./setup";
import type { SavedConnection } from "../types";

export function ConnectionForm() {
  const client = useQueryClient();
  const navigate = useNavigate();
  return (
    <DirectStorageSetup
      onSaved={(id, entry) => {
        void navigate(storageFilesURL(id), { replace: true });
        client.setQueryData<SavedConnection[]>(QUERY_KEYS.connections, (current) =>
          [...(current ?? []).filter((item) => item.id !== id), entry],
        );
        void client.invalidateQueries({ queryKey: QUERY_KEYS.connections });
      }}
    />
  );
}
