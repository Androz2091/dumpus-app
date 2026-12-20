import { InformationCircleIcon } from "@heroicons/react/24/solid";

/**
 * Why a channel or a server the export lacks shows, and why its count can be
 * short: its messages are counted from the activity.
 */
export default function FromActivityNote({ text }: { text: string }) {
  return (
    <div className="desktop-container px-2 pt-4 sm:pt-8">
      <div className="flex items-center space-x-2 rounded-lg bg-gray-900 p-2">
        <InformationCircleIcon className="h-8 w-8 shrink-0 text-gray-400" />
        <p className="text-sm text-gray-400">{text}</p>
      </div>
    </div>
  );
}
