import { useMutation } from "@tanstack/react-query";
import { digest, upload } from "@woodleighschool/bloby-client";

import { toast } from "@components/ui/toast";
import { createLocationBackgroundUpload, createLocationLogoUpload, unwrap } from "@lib/api";

import type { LocationImageValue } from "./editable-image";

export function useLocationImageUpload(kind: "background" | "logo") {
  const createIntent =
    kind === "background" ? createLocationBackgroundUpload : createLocationLogoUpload;
  const label = kind === "background" ? "Background" : "Logo";
  return useMutation({
    mutationKey: ["location-image-upload", kind],
    meta: { inlineError: true },
    mutationFn: async ({ image, signal }: { image: LocationImageValue; signal: AbortSignal }) => {
      if (image.kind === "stored") return image.objectID;
      if (image.kind !== "upload") return undefined;
      const { file } = image;
      const toastID = toast.add({
        title: `Uploading ${label}`,
        description: "Preparing upload",
        type: "loading",
        timeout: 0,
      });
      try {
        const content = await digest(file, { signal });
        signal.throwIfAborted();
        const target = await unwrap(
          createIntent({ body: { filename: file.name, ...content }, signal }),
        );
        if (target.upload.strategy !== "direct-put") {
          throw new Error("Location images require a direct upload.");
        }
        // Only file uploads go through Vite. S3 signs the original host.
        if (import.meta.env.DEV) {
          const url = new URL(target.upload.target.url);
          if (url.pathname.startsWith("/storage/") && url.searchParams.has("cap")) {
            target.upload.target.url = url.pathname + url.search;
          }
        }
        await upload({
          ...target.upload,
          blob: file,
          signal,
          onProgress: ({ percent }) =>
            toast.update(toastID, { description: `Uploading ${percent}%` }),
        });
        signal.throwIfAborted();
        return target.object_id;
      } finally {
        toast.close(toastID);
      }
    },
  });
}
