"use client";

import ScrollArea from "~/components/ScrollArea";
import Section from "~/components/Section";
import AvatarCard from "~/components/data/AvatarCard";
import useTopChannelsData from "~/hooks/data/use-top-channels-data";
import { useTranslation } from "~/i18n/client";
import { firstCharFromUnicode } from "~/utils";
import { channelName, iconColor } from "~/utils/discord";

export default function TopChannels() {
  const { t } = useTranslation();
  const data = useTopChannelsData().getData({});

  return (
    <Section title={t("mostActiveChannels")} href="/top/channels">
      <ScrollArea orientation="horizontal">
        <div className="flex">
          {(data || []).map((channel) => {
            const id = `channel-${channel.channel_id}`;
            return (
              <AvatarCard
                id={id}
                key={channel.rank}
                name={"#" + channelName(channel, t)}
                messages={channel.message_count}
                rank={channel.rank}
                href={{
                  pathname: "/top/channels/details",
                  query: {
                    id: channel.channel_id,
                    redirect: `/overview#${id}`,
                  },
                }}
                image={
                  <div
                    className="relative flex aspect-square w-full items-center justify-center rounded-lg text-4xl font-bold text-gray-950 uppercase"
                    style={{
                      backgroundColor: iconColor(
                        channel.guild_id + channel.channel_id,
                      ),
                    }}
                  >
                    <div>{firstCharFromUnicode(channelName(channel, t))}</div>
                  </div>
                }
              />
            );
          })}
          <ScrollArea.Spacer />
        </div>
      </ScrollArea>
    </Section>
  );
}
