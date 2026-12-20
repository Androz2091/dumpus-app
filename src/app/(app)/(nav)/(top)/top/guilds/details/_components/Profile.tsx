"use client";

import ProfileHeader from "~/components/ProfileHeader";
import Header from "~/components/layout/Header";
import { SimpleIconsDiscord } from "~/components/icons";
import type { Guild } from "~/types/sql";
import useWidgetAPI from "~/hooks/use-widget-api";
import { useQuery } from "@tanstack/react-query";
import { guildName, iconColor } from "~/utils/discord";
import { firstCharFromUnicode } from "~/utils";
import DiscordImage from "~/components/DiscordImage";
import { useTranslation } from "~/i18n/client";
import { formatNumber } from "~/utils/format";

export default function Profile({
  guild,
  memberCount,
  discordLink,
}: {
  guild: Guild;
  memberCount: number | null;
  discordLink: string;
}) {
  const { t } = useTranslation();
  const { getGuild } = useWidgetAPI({});

  const { isSuccess, data } = useQuery({
    queryKey: ["widget", guild.guild_id],
    queryFn: () => getGuild({ id: guild.guild_id }),
    staleTime: Infinity,
  });

  // The bot's count is today's, the package's dates from the last time a
  // channel of the server was opened.
  const members =
    isSuccess && data.error === undefined ? data.member_count : memberCount;

  return (
    <ProfileHeader
      description={t("members", {
        value: formatNumber(members, { notation: "standard" }),
      })}
      title={guildName(guild, t)}
      imageSlot={
        isSuccess && data.error === undefined ? (
          <div className="relative aspect-square w-16 sm:w-32">
            <DiscordImage
              src={data.icon_url}
              alt={t("avatar", { name: data.name })}
              fill
              className="rounded-lg object-cover object-center"
            />
          </div>
        ) : (
          <div
            className="relative flex aspect-square w-16 shrink-0 items-center justify-center rounded-lg text-4xl font-bold text-gray-950 uppercase sm:w-32 sm:text-6xl"
            style={{
              backgroundColor: iconColor(guild.guild_id),
            }}
          >
            <div>{firstCharFromUnicode(guildName(guild, t))}</div>
          </div>
        )
      }
    >
      <Header.Icon
        href={discordLink}
        target="_blank"
        icon={SimpleIconsDiscord}
        className="absolute top-4 right-2 hidden sm:block"
      />
    </ProfileHeader>
  );
}
