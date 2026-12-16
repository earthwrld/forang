import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

// 抽屉/dialog(Sheet/Dialog)of onInteractOutside closedetermine辅助。
//
// 背景:抽屉insideof Radix 弹layer(Select belowpull、DropdownMenu、Popover etc)session portal to抽屉
// ofoutside。open着弹layerwhenpoint遮罩/抽屉outside想collapseit,thisonesecondary pointerdown sessionby Select and Sheet twocount
// DismissableLayer samewhenprocess;Select firstcloseandis discrete event、React sessionsync flush,atis
// roundto Sheet ofprocessdevicewhen弹layerof data-state 早already翻become closed —— in"whenbelow"inspecttest弹layeriselseopen
// day然notcanrely(realtestalreadyverify)。
//
// correctconfirmdoway:Radix of pointerdown 监听in冒泡ranksegment;我们in capture ranksegment(早atit)firstto
// "this刻haveno弹layeropen着"recordbelowcome,onInteractOutside againreadthiscountrecordvaluecomedecidesetiselseputrowclose。
function isRadixOverlayOpenNow(): boolean {
  if (typeof document === "undefined") return false;
  return !!document.querySelector(
    [
      "[data-slot='select-trigger'][data-state='open']",
      "[data-slot='select-content'][data-state='open']",
      "[role='listbox'][data-state='open']",
      "[data-radix-popper-content-wrapper]",
      "[aria-expanded='true'][data-state='open']",
    ].join(","),
  );
}

let overlayOpenAtLastPointerDown = false;
if (typeof document !== "undefined") {
  document.addEventListener(
    "pointerdown",
    () => {
      overlayOpenAtLastPointerDown = isRadixOverlayOpenNow();
    },
    true, // capture:抢in Radix 冒泡ranksegmentof pointerdown processdeviceoffrontrecord
  );
}

// radixOverlayWasOpenAtPointerDown return"mostnearonesecondary pointerdown happenwheniselsehave Radix 弹layer
// open着"。抽屉/dialogaccording tothis:open着弹layerwhenpoint遮罩 → onlyreceive弹layer、notcloseitself。
export function radixOverlayWasOpenAtPointerDown(): boolean {
  return overlayOpenAtLastPointerDown;
}

// copyText totextthiswriteenter剪贴board,returniselsesuccess。
// 背景:navigator.clipboard onlyinsafefullabovebelowtext(HTTPS / localhost)canuse;passpassed IP + HTTP
// accesswhenitis undefined,thiswhenlowerlevelto execCommand("copy")。
export async function copyText(text: string): Promise<boolean> {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // continuegolowerlevelsolution
    }
  }
  try {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.style.position = "fixed";
    textarea.style.left = "-9999px";
    textarea.style.top = "0";
    document.body.appendChild(textarea);
    textarea.focus();
    textarea.select();
    const ok = document.execCommand("copy");
    document.body.removeChild(textarea);
    return ok;
  } catch {
    return false;
  }
}

export const getInitials = (str: string): string => {
  if (typeof str !== "string" || !str.trim()) return "?";

  return (
    str
      .trim()
      .split(/\s+/)
      .filter(Boolean)
      .map((word) => word[0])
      .join("")
      .toUpperCase() || "?"
  );
};

export function formatCurrency(
  amount: number,
  opts?: {
    currency?: string;
    locale?: string;
    minimumFractionDigits?: number;
    maximumFractionDigits?: number;
    noDecimals?: boolean;
  },
) {
  const { currency = "USD", locale = "en-US", minimumFractionDigits, maximumFractionDigits, noDecimals } = opts ?? {};

  const formatOptions: Intl.NumberFormatOptions = {
    style: "currency",
    currency,
    minimumFractionDigits: noDecimals ? 0 : minimumFractionDigits,
    maximumFractionDigits: noDecimals ? 0 : maximumFractionDigits,
  };

  return new Intl.NumberFormat(locale, formatOptions).format(amount);
}
