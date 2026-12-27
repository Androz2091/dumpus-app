"use client";

import { BellIcon } from "@heroicons/react/24/solid";
import { useEffect, useState } from "react";
import {
  canRemind,
  cancelReminders,
  nextReminder,
  setReminders,
} from "~/capacitor/reminder";
import Button from "~/components/Button";
import { useTranslation } from "~/i18n/client";
import { languageTag } from "~/i18n/settings";

/** Brings people back when Discord's email may be there, on a phone. */
export default function Reminder() {
  const { t, i18n } = useTranslation();
  // `undefined` until the phone answers.
  const [next, setNext] = useState<Date | null>();
  const [refused, setRefused] = useState(false);

  useEffect(() => {
    if (!canRemind) return;
    const read = () => {
      if (document.visibilityState === "visible") nextReminder().then(setNext);
    };
    read();
    // The app comes back from a reminder that isn't the next one anymore.
    document.addEventListener("visibilitychange", read);
    return () => document.removeEventListener("visibilitychange", read);
  }, []);

  if (next === undefined) return null;

  if (next) {
    const date = new Intl.DateTimeFormat(
      languageTag(i18n.resolvedLanguage || i18n.language),
      { weekday: "long", month: "long", day: "numeric" },
    ).format(next);
    return (
      <div className="max-w-xs text-center">
        <p className="text-white">
          {t("onboarding.access.reminder.next", { date })}
        </p>
        <button
          type="button"
          onClick={async () => {
            await cancelReminders();
            setNext(null);
          }}
          className="pressable px-4 py-2 text-gray-400 underline hover:text-gray-300 active:text-gray-200"
        >
          {t("onboarding.access.reminder.cancel")}
        </button>
      </div>
    );
  }

  return (
    <div className="flex max-w-xs flex-col items-center space-y-2 text-center">
      <Button
        variant="gray"
        size="sm"
        onClick={async () => {
          setRefused(
            !(await setReminders({
              title: t("onboarding.access.reminder.title"),
              body: t("onboarding.access.reminder.body"),
            })),
          );
          setNext(await nextReminder());
        }}
      >
        <BellIcon className="mr-2 h-5 w-5 shrink-0" aria-hidden="true" />
        {t("onboarding.access.reminder.set")}
      </Button>
      {refused && (
        <p role="alert" className="text-gray-400">
          {t("onboarding.access.reminder.refused")}
        </p>
      )}
    </div>
  );
}
