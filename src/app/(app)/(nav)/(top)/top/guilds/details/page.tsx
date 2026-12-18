"use client";

import { useSearchParams } from "next/navigation";
import FromActivityNote from "~/components/FromActivityNote";
import useGuildData from "~/hooks/data/use-guild-data";
import { useTranslation } from "~/i18n/client";
import { guildName } from "~/utils/discord";
import DailySentMessages from "./_components/DailySentMessages";
import PageHeader from "./_components/PageHeader";
import Profile from "./_components/Profile";
import Stats from "./_components/Stats";
import TopChannels from "./_components/TopChannels";
import TopUsedBots from "./_components/TopUsedBots";
import NoDataAvailable from "~/components/NoDataAvailable";
import NotFoundState from "~/components/NotFoundState";
import { formatHour, formatNumber } from "~/utils/format";
import Deferred from "~/components/Deferred";
import DetailsSkeleton from "~/components/DetailsSkeleton";
import PageEnter from "~/components/PageEnter";

export default function Page() {
  const id = useSearchParams()!.get("id")!;

  return (
    <Deferred
      fallback={
        <DetailsSkeleton
          header={
            <PageHeader
              title=""
              discordLink={`https://discord.com/channels/${id}`}
            />
          }
          stats={3}
        />
      }
    >
      <PageEnter className="flex grow flex-col">
        <GuildDetails />
      </PageEnter>
    </Deferred>
  );
}

function GuildDetails() {
  const { t } = useTranslation();
  const params = useSearchParams()!;
  const id = params.get("id")!;

  const {
    hasData,
    guild,
    memberCount,
    stats,
    topBots,
    topChannels,
    dailySentMessages,
  } = useGuildData({
    guildID: id,
  });

  if (!guild) return <NotFoundState />;

  const discordLink = `https://discord.com/channels/${guild.guild_id}`;

  return (
    <>
      <PageHeader title={guildName(guild, t)} discordLink={discordLink} />
      <Profile
        guild={guild}
        memberCount={memberCount}
        discordLink={discordLink}
      />
      {!!guild.from_activity && (
        <FromActivityNote text={t("fromActivity.serverNote")} />
      )}
      {hasData ? (
        <>
          <Stats
            messagesCount={formatNumber(stats.messagesCount, {
              notation: "standard",
            })}
            invitesCount={formatNumber(stats.invitesCount, {
              notation: "standard",
            })}
            joinsCount={formatNumber(stats.joinsCount, {
              notation: "standard",
            })}
            topChatHour={formatHour(stats.topChatHour)}
          />
          <TopUsedBots bots={topBots || []} />
          <TopChannels guildID={guild.guild_id} channels={topChannels || []} />
          <DailySentMessages data={dailySentMessages || []} />
        </>
      ) : (
        <NoDataAvailable />
      )}
    </>
  );
}
