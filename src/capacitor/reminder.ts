"use client";

import { OS } from "~/constants";
import { createLogger } from "~/utils/logger";

const logger = createLogger({ tag: "reminder" });

/** From the day it's set. Discord can take up to 30 days to send a package. */
const DAYS = [5, 12, 30];
const HOUR = 18;

/** A browser can't notify anyone once its tab is closed. */
export const canRemind = OS !== "web";

/** When the next reminder shows, `null` when none will. */
export async function nextReminder() {
  try {
    const { LocalNotifications } =
      await import("@capacitor/local-notifications");
    const { display } = await LocalNotifications.checkPermissions();
    if (display !== "granted") return null;
    const { notifications } = await LocalNotifications.getPending();
    // Not `schedule.at`, which Android writes as text that `Date` may not
    // read. It also lists the reminders already shown.
    const times = notifications
      .map(({ extra }) => Number(extra?.at))
      .filter((at) => at > Date.now());
    return times.length > 0 ? new Date(Math.min(...times)) : null;
  } catch (err) {
    logger.error("couldn't read the reminders", err);
    return null;
  }
}

/** Resolves to `false` when the phone doesn't let the app notify. */
export async function setReminders(text: { title: string; body: string }) {
  try {
    const { LocalNotifications } =
      await import("@capacitor/local-notifications");
    const { display } = await LocalNotifications.requestPermissions();
    if (display !== "granted") return false;
    await LocalNotifications.schedule({
      notifications: DAYS.map((days) => {
        const at = new Date();
        at.setDate(at.getDate() + days);
        at.setHours(HOUR, 0, 0, 0);
        return {
          ...text,
          id: days,
          schedule: { at },
          extra: { at: at.getTime() },
          // To the minute, Android first opens its "Alarms & reminders"
          // settings to ask for one more permission.
          isExactNotification: false,
        };
      }),
    });
    return true;
  } catch (err) {
    logger.error("couldn't set the reminders", err);
    return false;
  }
}

export async function cancelReminders() {
  if (!canRemind) return;
  try {
    const { LocalNotifications } =
      await import("@capacitor/local-notifications");
    await LocalNotifications.cancelAll();
  } catch (err) {
    logger.error("couldn't cancel the reminders", err);
  }
}
