"use client";

import { useSelectedPackage } from "~/stores";
import type { PackageAPIUserResponse } from "~/types/package-api";
import type { PackageData } from "~/types/sql";
import useUserDetails from "../use-user-details";

/**
 * A package's owner's username, else the user lookup's in `usersCache`, as an
 * export without "Account" has none.
 */
export function ownerName(
  pkg: Pick<PackageData, "package_owner_id" | "package_owner_name">,
  usersCache: PackageAPIUserResponse[],
) {
  return (
    pkg.package_owner_name ||
    usersCache.find(({ user_id }) => user_id === pkg.package_owner_id)
      ?.username ||
    ""
  );
}

export default function useUserData() {
  const selectedPackage = useSelectedPackage();
  const data = useUserDetails({
    userID: selectedPackage?.package_owner_id || "",
  });

  const name = selectedPackage.package_owner_name || data?.username || "";
  return {
    ...selectedPackage,
    package_owner_name: name,
    package_owner_display_name:
      data?.display_name || selectedPackage.package_owner_display_name || name,
    package_owner_avatar_url:
      data?.avatar_url ||
      selectedPackage.package_owner_avatar_url ||
      "https://cdn.discordapp.com/embed/avatars/0.png",
  };
}
