import { CapacitorConfig } from "@capacitor/cli";
import os, { NetworkInterfaceInfo } from "node:os";

function localIpAddress() {
  const interfaces = Object.values(os.networkInterfaces()).filter(
    (iface) => iface !== undefined,
  ) as NetworkInterfaceInfo[][];
  const aliases = interfaces
    .filter((iface) =>
      iface.some((alias) => alias.family === "IPv4" && !alias.internal),
    )
    .map((iface) => {
      iface = iface.filter(
        (alias) => alias.family === "IPv4" && !alias.internal,
      );
      return iface;
    })
    .flat();
  const ipAddress = aliases.find(
    (alias) => !alias.address.startsWith("172"),
  )?.address;

  if (!ipAddress) {
    throw new Error("No suitable network interface found.");
  }

  return ipAddress;
}

const isDev = process.env.NODE_ENV === "development" || false;
if (isDev) {
  console.log(localIpAddress());
}

export default {
  appId: "app.dumpus.app",
  appName: "Dumpus",
  ...(isDev
    ? {
        server: {
          url: `http://${localIpAddress()}:3000`,
          cleartext: true,
        },
      }
    : {
        webDir: "dist",
      }),
  ios: {
    // Without it, the web view is white in light mode until the page paints,
    // a flash between the launch screen and the app. The app's gray-950.
    backgroundColor: "#020617",
  },
  plugins: {
    // On Android, Capacitor 8 pads the WebView by the system bars when the
    // WebView is older than 140, while the app already lays itself out
    // behind them with the insets `capacitor-plugin-safe-area` reports.
    SystemBars: {
      insetsHandling: "disable",
    },
    // Android only: a white shape on a disc of the brand's colour.
    LocalNotifications: {
      smallIcon: "ic_stat_dumpus",
      iconColor: "#0ea5e9",
    },
  },
} satisfies CapacitorConfig;
