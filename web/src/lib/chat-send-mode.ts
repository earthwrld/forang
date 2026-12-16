"use client";

import * as React from "react";

import { getLocalStorageValue, setLocalStorageValue } from "@/lib/local-storage.client";

// sessioninputframeofsend/switchrowkeybit。purefrontend偏好：onlyfall localStorage，notenterlibrary、notrandomaccountsync，
// thereforeswitchbrowsedeviceneedneedheavyset。see issue #39——0.3.2 to Ctrl+Enter sendchangebecome了 Enter send，
// thisheretooldkeybitstillbackcomedoisoptionalitem。
export type ChatSendMode = "enter" | "ctrl-enter";

export const CHAT_SEND_MODE_KEY = "forang_chat_send_mode";
export const DEFAULT_CHAT_SEND_MODE: ChatSendMode = "enter";

export const CHAT_SEND_MODE_OPTIONS: { value: ChatSendMode; label: string }[] = [
  { value: "enter", label: "Enter send，Shift+Enter switchrow" },
  { value: "ctrl-enter", label: "Ctrl+Enter send，Enter switchrow" },
];

function parseMode(raw: string | null): ChatSendMode {
  return raw === "ctrl-enter" || raw === "enter" ? raw : DEFAULT_CHAT_SEND_MODE;
}

// sameonelabelpageinsideof订阅onecollectmerge。localStorage of storage eventonlyin「other」labelpagetrigger，
// thispageinsettingsherechangecompleteafterneedrely emit passknowsamepageofinputframe，elsethengetrefreshjusttake effect。
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  window.addEventListener("storage", listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", listener);
  };
}

// returnofischaracterstringcharacterfacevolume，Object.is byvaluecompare，will notlet useSyncExternalStore 陷enter循环。
function getSnapshot(): ChatSendMode {
  return parseMode(getLocalStorageValue(CHAT_SEND_MODE_KEY));
}

// serviceendno localStorage，firstrenderdefaultvalue，hydrate after getSnapshot again纠correct。
function getServerSnapshot(): ChatSendMode {
  return DEFAULT_CHAT_SEND_MODE;
}

export function useChatSendMode(): ChatSendMode {
  return React.useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}

export function setChatSendMode(mode: ChatSendMode) {
  setLocalStorageValue(CHAT_SEND_MODE_KEY, mode);
  for (const listener of listeners) listener();
}

// shouldSubmitOnKey judgmentonesecondarybykeyiselseshouldwhensend。
// isComposing / keyCode 229 isintextetcinputwaycorrectinselectcharacter，mustputrow，elsethenback车selectwordsessionmistakesend。
// enter modeonlyexclude Shift，and 0.3.2 ofrowisone by onecharactermaintainonecause——notchangesettingsofuserhand感notchange。
// ctrl-enter modesamewhenconnectreceive Ctrl and Cmd（macOS）。
export function shouldSubmitOnKey(e: React.KeyboardEvent, mode: ChatSendMode): boolean {
  if (e.key !== "Enter") return false;
  if (e.nativeEvent.isComposing || e.nativeEvent.keyCode === 229) return false;
  if (mode === "ctrl-enter") return e.ctrlKey || e.metaKey;
  return !e.shiftKey;
}
