Note: this documentation was generated automatically from the tasks.py code using an AI. Although we are confident in the reliability of the data displayed here, errors may occur.


Here's the requested documentation in markdown format, providing a description for each table and its columns in the SQLite database:

---

**activity table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| event_name              | The name of the event recorded (e.g., 'message_sent', 'guild_joined').                      |
| day                     | The date of the event in 'YYYY-MM-DD' format (e.g., '2023-10-01').                          |
| hour                    | The hour of the event recorded in 24-hour format (0-23).                                     |
| occurrence_count        | The number of times the event occurred at that specific timestamp.                           |
| associated_channel_id   | The ID of the channel associated with the event, if applicable.                              |
| associated_guild_id     | The ID of the guild (server) associated with the event, if applicable.                      |
| associated_user_id      | The ID of the user associated with the event, if applicable.                                  |
| extra_field_1          | Additional field for custom data associated with the event (e.g., application ID).          |
| extra_field_2          | Additional field for custom data associated with the event (e.g., emoji name).              |

---

**dm_channels_data table**

Before '0.4.0', a group DM listing two recipients was also written here, as a DM with the other member under the group's name.

| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| channel_id              | The unique identifier for the direct message channel.                                         |
| dm_user_id              | The ID of the user in the direct message channel.                                            |
| user_name               | The name of the user associated with the channel.                                            |
| display_name            | The display name of the user associated with the channel.                                    |
| user_avatar_url         | The URL of the user's avatar image.                                                           |
| total_message_count     | The total number of messages sent in the direct message channel.                              |
| total_voice_channel_duration | The total duration (in minutes) the user spent in voice channels, if applicable.          |
| sentiment_score         | The sentiment score associated with the messages sent in the channel.                        |

---

**guild_channels_data table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| channel_id              | The unique identifier for the guild channel.                                                |
| guild_id                | The ID of the guild (server) that the channel belongs to.                                    |
| channel_name            | The name of the channel.                                                                     |
| total_message_count     | The total number of messages sent in the guild channel.                                      |
| total_voice_channel_duration | The total duration (in minutes) spent in the voice channel, if applicable.               |
| from_activity           | 1 for a channel the export has no folder for, most likely deleted: its messages are counted from the activity's `send_message` events, which replies don't fire, and its `channel_name` is `deleted-channel`. 0 otherwise. Absent from databases before '0.5.0'. |

---

**guilds table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| guild_id                | The unique identifier for the guild (server).                                              |
| guild_name              | The name of the guild.                                                                         |
| total_message_count     | The total number of messages sent across all channels in the guild.                          |
| member_count            | The guild's member count in its latest `channel_opened` event (Discord's `guild_size_total`), NULL when none carries one. Absent from databases before '0.3.0'. |
| from_activity           | 1 for a guild missing from the servers index, one the owner left or that was deleted, known only from the `send_message` events of its channels the export lacks: its `guild_name` is `Unknown server`. 0 otherwise. Absent from databases before '0.5.0'. |

---

**payments table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| payment_id              | The unique identifier for the payment record.                                               |
| payment_date            | The date the payment was made in 'YYYY-MM-DD' format (e.g., '2023-10-01').                  |
| payment_amount          | The amount of money involved in the payment transaction.                                     |
| payment_currency        | The currency used for the payment (e.g., 'USD', 'EUR').                                     |
| payment_description     | A description of the payment.                                                                 |

---

**voice_sessions table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| channel_id              | The ID of the channel linked to the voice session.                                          |
| guild_id                | The ID of the guild (server) associated with the voice session.                              |
| duration_mins           | The total duration of the voice session in minutes.                                           |
| started_date            | The date and time when the voice session started.                                           |
| ended_date              | The date and time when the voice session ended.                                             |

---

**sessions table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| duration_mins           | The total duration of the session in minutes.                                               |
| started_date            | The date and time when the session started.                                                |
| ended_date              | The date and time when the session ended.                                                  |
| device_os               | The operating system of the device used for the session (e.g., 'Windows', 'iOS').          |

---

**package_data table**
| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| package_id              | The unique identifier for the package.                                                       |
| package_version         | The version of the database's format: '0.2.0' and later count 'channel_opened' in `activity` for the channels of `guild_channels_data`, '0.3.0' and later have `guilds.member_count`, '0.4.0' and later have `group_dm_channels_data` and `group_dm_members`, '0.5.1' and later have `has_account`, '0.1.0' has none of these. |
| package_owner_id        | The ID of the user who owns the package.                                                    |
| package_owner_name      | The username of the package owner, empty for an export without "Account".                    |
| package_owner_display_name | The display name of the package owner.                                                    |
| package_owner_avatar_url | The URL of the package owner's avatar image.                                                |
| package_is_partial      | Indicates if the package is partial (1 for true, 0 for false).                               |
| activity_stream         | The activity stream read: 'analytics', 'reporting' (a reduced stream, which lacks a dozen event types), or NULL when the package has none. Absent from databases processed before it existed. |
| has_account             | 0 for an export without "Account": the owner's id then comes from the Activities profile or the DMs, and the owner's name and avatar, friends' names and avatars, and payments are unknown. 1 otherwise. Absent from databases before '0.5.1', which all had it. |

---

**group_dm_channels_data table**

One row per group DM, a channel typed `GROUP_DM` (or 3) in the export. Absent from databases before '0.4.0'.

| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| channel_id              | The unique identifier for the group DM channel.                                              |
| channel_name            | The group's name in its `channel.json`, NULL when nobody named it. The messages index gives every unnamed group the same placeholder, so it isn't used. |
| member_count            | The number of recipients other than the package owner, deleted accounts included.            |
| total_message_count     | The total number of messages sent in the group DM.                                           |

---

**group_dm_members table**

One row per member of a group DM with a user ID, the package owner left out. Exports write every deleted account as the same "Deleted User", so those only count in `member_count`. Absent from databases before '0.4.0'.

| Column                   | Description                                                                                   |
|-------------------------|-----------------------------------------------------------------------------------------------|
| channel_id              | The ID of the group DM channel.                                                              |
| user_id                 | The ID of the member.                                                                        |
| user_name               | A friend's username, else the name of the package owner's direct message with them, else NULL. |
| display_name            | A friend's display name, NULL for anyone else.                                               |
| user_avatar_url         | The URL of a friend's avatar image, NULL for anyone else.                                    |

---

This documentation serves to clarify the structure and purpose of each table and its respective attributes within the SQLite database, enhancing understanding for developers who will work with this data.