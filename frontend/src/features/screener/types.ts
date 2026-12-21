import { z } from 'zod';

/** Saved filter criteria, same names and units as the market board query. */
export const criteriaSchema = z.object({
  marketId: z.string().optional(),
  groupId: z.string().optional(),
  index: z.string().optional(),
  sector: z.string().optional(),
  minPrice: z.number().optional(),
  maxPrice: z.number().optional(),
  minChange: z.number().optional(),
  maxChange: z.number().optional(),
  minVolume: z.number().optional(),
  minValue: z.number().optional(),
  minCap: z.number().optional(),
  maxCap: z.number().optional(),
});
export type Criteria = z.infer<typeof criteriaSchema>;

export const savedFilterSchema = z.object({
  id: z.string(),
  name: z.string(),
  criteria: criteriaSchema,
  createdAt: z.string(),
});
export type SavedFilter = z.infer<typeof savedFilterSchema>;

export const savedFiltersSchema = z.object({ filters: z.array(savedFilterSchema), max: z.number() });
export type SavedFilters = z.infer<typeof savedFiltersSchema>;
