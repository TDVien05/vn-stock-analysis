import { z } from 'zod';

// Shapes of /alerts and /notifications. Prices and price thresholds are in thousand VND, like the board.

export const KINDS = ['price_above', 'price_below', 'volume_spike', 'news'] as const;
export type AlertKind = (typeof KINDS)[number];

export const alertSchema = z.object({
  id: z.string(),
  symbol: z.string(),
  kind: z.enum(KINDS),
  threshold: z.number(),
  email: z.boolean(),
  active: z.boolean(),
  createdAt: z.string(),
  lastTriggeredAt: z.string().nullable(),
});
export type Alert = z.infer<typeof alertSchema>;

export const alertsSchema = z.object({
  alerts: z.array(alertSchema),
  emailEnabled: z.boolean(),
  max: z.number(),
});
export type Alerts = z.infer<typeof alertsSchema>;

export const notificationSchema = z.object({
  id: z.string(),
  kind: z.enum(KINDS),
  symbol: z.string(),
  threshold: z.number(),
  value: z.number(),
  title: z.string(),
  url: z.string(),
  createdAt: z.string(),
  read: z.boolean(),
});
export type Notification = z.infer<typeof notificationSchema>;

export const notificationsSchema = z.object({
  notifications: z.array(notificationSchema),
  unread: z.number(),
});
export type Notifications = z.infer<typeof notificationsSchema>;

export interface AlertInput {
  symbol: string;
  kind: AlertKind;
  threshold: number;
  email: boolean;
  locale: string;
}
