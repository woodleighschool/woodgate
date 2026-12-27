import { z } from "zod";

// Set this before modules construct schemas. The CSP blocks Zod's eval probe.
z.config({ jitless: true });

export { z };
