"use client";

import { useEffect, useRef, useState } from "react";

import { useRouter } from "next/navigation";

import { AlertTriangle, ShieldCheck } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { auth } from "@/lib/auth";

export default function LoginPage() {
  const router = useRouter();
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [checking, setChecking] = useState(true);
  const [agreed, setAgreed] = useState(false);
  const [termsOpen, setTermsOpen] = useState(false);
  const [readToEnd, setReadToEnd] = useState(false);
  const termsBodyRef = useRef<HTMLDivElement>(null);

  // 滚movetoitem款底department（containno need to滚movei.e.cancompleteshowof情况）waycanclick「samemeaning」。
  function handleTermsScroll() {
    const el = termsBodyRef.current;
    if (!el) return;
    if (el.scrollTop + el.clientHeight >= el.scrollHeight - 8) setReadToEnd(true);
  }

  useEffect(() => {
    if (!termsOpen) return;
    // openwhenreset，andprocesscontentthisthennotsufficientone屏、unable totrigger滚moveofscenario。
    setReadToEnd(false);
    const el = termsBodyRef.current;
    if (el && el.scrollHeight <= el.clientHeight + 8) setReadToEnd(true);
  }, [termsOpen]);

  useEffect(() => {
    // alreadylogindirectentermainboundaryface（staticexportbelowno middleware generation劳thislayerskipconvert）。
    const token = auth.getToken();
    if (token) {
      // localStorage cancanstillhavecredentialbut cookie alreadyloselose。firstsync，againinitiatefullnewrequest，
      // avoidserviceend守卫orroutebybufferexisttoskipconvertsendbackstillplaceat checking statusofloginpage。
      auth.setToken(token);
      window.location.replace("/function/tasks");
      return;
    }
    api
      .authStatus()
      .then(({ initialized }) => {
        if (!initialized) router.replace("/setup");
      })
      .catch(() => setError("unable toconnectiontoafterendservice"))
      .finally(() => setChecking(false));
  }, [router]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!agreed) {
      setError("pleasefirst阅readandsamemeaning《useuse须know》");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const { token } = await api.login("FORANG", password);
      auth.setToken(token);
      window.location.replace("/function/tasks");
    } catch (err) {
      // authorization承诺闸door（sentinel consent semantic）：notconfirmcurrenttext案哈希 → showtext案，
      // 勾selectconfirmand POST /api/auth/consent afterautomaticretrylogin。
      const msg = (err as Error).message || "";
      if (msg.includes("consent_required")) {
        try {
          const c = await fetch("/api/auth/consent").then((r) => r.json());
          const ok = window.confirm(
            `firstsecondaryuseuseneedconfirm《authorization承诺》（changeversionafterneedheavynewconfirm）：\n\n${(c.text || "").slice(0, 600)}\n\nclick「confirm」generationtableyoualready阅readand承诺遵守。`,
          );
          if (!ok) {
            setError("needconfirm《authorization承诺》afterjustcanlogin");
            return;
          }
          await fetch("/api/auth/consent", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ acknowledged: true }),
          });
          const { token } = await api.login("FORANG", password);
          auth.setToken(token);
          window.location.replace("/function/tasks");
          return;
        } catch {
          setError("authorization承诺confirmfailed，pleaseretry");
          return;
        }
      }
      setError("usernameorpassworderror");
    } finally {
      setLoading(false);
    }
  }

  if (checking) {
    return (
      <div role="status" className="flex min-h-dvh items-center justify-center text-muted-foreground">
        correctincheckloginstatus…
      </div>
    );
  }

  return (
    <div className="flex h-dvh">
      {/* Left panel */}
      <div className="hidden flex-col items-center justify-center bg-primary p-12 text-center lg:flex lg:w-1/3">
        <div className="flex flex-col items-center gap-6">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src="/logo.svg" alt="FORANG" width={72} height={72} className="rounded-xl shadow-lg" />
          <div>
            <h1 className="text-4xl font-bold tracking-tight text-primary-foreground">FORANG</h1>
            <p className="mt-2 text-sm text-primary-foreground/60">selfmainpenetration testingcontrolplatform</p>
          </div>
        </div>
      </div>

      {/* Right panel */}
      <div className="flex w-full items-center justify-center bg-background p-8 lg:w-2/3">
        <div className="w-full max-w-md space-y-10 py-24 lg:py-32">
          <div className="space-y-4 text-center">
            <h2 className="text-2xl font-medium tracking-tight">login</h2>
            <p className="mx-auto max-w-xl text-muted-foreground">欢迎backcome，pleaseinputpasswordbycontinueuseuse FORANG</p>
          </div>
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="space-y-1.5">
              <Label htmlFor="username">username</Label>
              <Input id="username" value="FORANG" readOnly className="bg-muted text-muted-foreground" />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="password">password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="pleaseinputpassword"
                autoFocus
                autoComplete="current-password"
              />
            </div>
            <div className="flex items-start gap-2">
              <Checkbox
                id="agree-terms"
                checked={agreed}
                onCheckedChange={(v) => setAgreed(v === true)}
                className="mt-0.5"
              />
              <Label htmlFor="agree-terms" className="text-sm font-normal leading-relaxed text-muted-foreground">
                我already阅readandsamemeaning
                <button
                  type="button"
                  onClick={() => setTermsOpen(true)}
                  className="mx-0.5 font-medium text-primary underline-offset-4 hover:underline"
                >
                  《useuse须know》
                </button>
              </Label>
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
            <Button type="submit" className="w-full" disabled={loading || !password || !agreed}>
              {loading ? "loginin..." : "login"}
            </Button>
          </form>
        </div>
      </div>

      <Dialog open={termsOpen} onOpenChange={setTermsOpen}>
        <DialogContent className="gap-0 p-0 sm:max-w-2xl">
          <DialogHeader className="flex-row items-center gap-3 border-b px-6 py-4">
            <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <ShieldCheck className="size-5" />
            </div>
            <div className="space-y-0.5">
              <DialogTitle className="text-base">FORANG useuse须knowand免责declaration</DialogTitle>
              <p className="text-xs text-muted-foreground">
                version v1.0 · take effect日period 2026-09-18 · pleaseinloginfrontcomplete阅readbybelowallitem款
              </p>
            </div>
          </DialogHeader>

          <div
            ref={termsBodyRef}
            onScroll={handleTermsScroll}
            className="max-h-[60vh] space-y-5 overflow-y-auto px-6 py-5 text-sm leading-relaxed text-muted-foreground"
          >
            <p className="rounded-lg border bg-muted/40 p-3 text-foreground/80">
              this《useuse须knowand免责declaration》（bybelow简称"thisdeclaration"）is您and FORANG
              itemeyedooneand贡献onebetweenthenuseusethis软itemplacereachbecomeofagreement。please您inuseusefront审慎阅read、充divideunderstandeachitem款content，specialisby粗bodyor色chunkannotateof免责、责任limitandprohibitabilityitem款。
              <span className="font-medium text-foreground">
                {" "}
                one旦您download、safeinstall、accessorbyanywayuseusethis软item，i.e.viewis您already阅read、understandandsamemeaningconnectreceivethisdeclarationofallconstraint。
              </span>
            </p>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  1
                </span>
                firstitem · defineandopensource许can
              </h4>
              <p className="pl-7">
                this软item（FORANG）isone款baseat GNU Affero General Public License
                v3.0（AGPL-3.0）sendclothofopensourcejourneysequence。您canrelyaccording tothisprotocolselfbyuseuse、copy、modifyanddividesendthis软item；butany衍generatedo品（includepasspassednetworktowardsththreewaymentionsupplyofinthreadservice）equal须samesampleby
                AGPL-3.0 protocolopensourceandtowardsuseuseonepublicopenforshouldofcompletesourcecode。AGPL-3.0 completeitem款byrandomattachof LICENSE fileis准。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  2
                </span>
                seconditem · authorizationuseusescope
              </h4>
              <p className="pl-7">
                this软itemonlysupplycountperson学习、code研究、safefull技术originalmanage探讨，byandin您selfrow搭buildofthisground隔离environmentinenterrow技术verifyofuse，适useat学习、学术研究、code审阅etcnonattackability、nonbreakabilityuse途。除thisitemclarify许canof情shapeoutside，您notgetwillthis软itemuseatanyothereyeof。
              </p>
            </section>

            <section className="space-y-2">
              <h4 className="flex items-center gap-2 font-medium text-destructive">
                <span className="flex size-5 items-center justify-center rounded-md bg-destructive/10 text-xs font-semibold text-destructive">
                  3
                </span>
                <AlertTriangle className="size-4" />
                ththreeitem · prohibitrowis
              </h4>
              <ul className="ml-7 list-decimal space-y-1.5 rounded-lg border border-destructive/20 bg-destructive/5 p-3 pl-8 text-foreground/80 marker:text-destructive/70">
                <li>
                  strictprohibitforanywebsite、threadaboveservice、他personorththreewayallofconnectnetsysteminitiatescan、probe、exploitorattack（no论iselsealready获getauthorization、iselseis您selfhaveasset）；
                </li>
                <li>strictprohibitwillthis软itemuseatanypracticalofpenetration testing、attack and defenseadversarial、红蓝演练orgenerateproduceenvironment；</li>
                <li>strictprohibitwillthis软itemuseatnonwayenter侵、data窃get、勒search、rejectservice（DoS/DDoS）oranybreakability、犯罪abilitylivemove；</li>
                <li>strictprohibitremove、篡changeorruleavoidthis软itemandthatoutputinofanycopyright、许canorsafefullpromptinformation；</li>
                <li>strictprohibitfrom事any违reverse您placein国家orgroundareawaylaw、wayruleand监管rulesetofrowis。</li>
              </ul>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  4
                </span>
                thfouritem · knowledgeproduce权
              </h4>
              <p className="pl-7">
                this软itemof著do权andeach othercloseknowledgeproduce权returnitemeyedooneand贡献oneall，andin AGPL-3.0
                protocolagreementofscopeinsidetowards您授予each othershould权利。除thisprotocolclarify授予of权利outside，thisdeclarationnotbybrightshowor默showway授予您anyother权利。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  5
                </span>
                thfiveitem · dataand隐私
              </h4>
              <p className="pl-7">
                this软itemiscanselfrowdeployofopensourcejourneysequence，doonenot运营anycollectintypeservice、alsowill notcollectorupload您ofuseusedata。您inuseusepassedjourneyingenerate、processorconnect触ofonecutdata，equalby您selfrow掌controland负责thatmergewayabilityandsafefullability；becausedataprocessnotwhenintroducesendofanyafterresultby您selfrow承担。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  6
                </span>
                thsixitem · mergeruleandwaylaw责任
              </h4>
              <p className="pl-7">
                您shouldselfrow遵守placein国家orgroundareaaboutnetworksafefull、datasafefullandcountpersoninformationprotect、calculatemachine犯罪etcwayfaceofallwaylawwayrule（inin国big陆includebutnotlimitat《networksafefullway》《datasafefullway》《countpersoninformationprotectway》andeach otherclose司wayexplain）。
                <span className="font-medium text-foreground">
                  {" "}
                  because您违reverseabove述waylawwayruleorthisdeclarationagreementandgenerateofonecutwaylaw责任andafterresult，equalby您thispersonstandalone承担，andthis软itemdooneand贡献onenoclose。
                </span>
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  7
                </span>
                thsevenitem · 免责declarationand责任limit
              </h4>
              <p className="pl-7">
                this软itemby"appear状（AS IS）"and"appearhave（AS
                AVAILABLE）"statusmentionsupply，notattachcarryanybrightshowor默showof担保，includebutnotlimitatfor适销ability、特setuse途适useability、准confirmabilityandnot侵权of担保。in适usewaylawallowofmostbigscopeinside，this软itemdooneand贡献onenotforbecauseuseuseorunable touseusethis软item（no论useusewayiselsegetwhen）andguidecauseofanydirect、indirect、偶然、特殊orafterresultability损lose承担责任，includebutnotlimitatdataloselose、system损坏、businessinbreak、利润损loseorwaylaw纠纷。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  8
                </span>
                theightitem · item款changeandfinalexplain
              </h4>
              <p className="pl-7">
                doonehave权rootaccording towaylawwayruleoritemeyesenddisplayneedneednotwhenupdatethisdeclaration，updateafterofversionwillrandomitemeyesendclothandselfpublicclothof日starttake effect；您continueuseusethis软itemi.e.viewisconnectreceive修订afterofitem款。inwaylawallowofscopeinside，thisdeclarationoffinalexplain权returnitemeyedooneall。ifthisdeclaration任oneitem款byrecognizesetisinvalid，notaffectthatremainingitem款of效力。
              </p>
            </section>
          </div>

          <DialogFooter className="mx-0 mb-0 flex-col items-stretch gap-2 rounded-b-xl px-6 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-xs text-muted-foreground">
              {readToEnd ? "您alreadybrowseallitem款" : "pleasewillitem款滚move至底departmentafteragainconfirm"}
            </p>
            <DialogClose asChild>
              <Button
                type="button"
                disabled={!readToEnd}
                onClick={() => {
                  setAgreed(true);
                  setError("");
                }}
              >
                我already阅readandsamemeaningallitem款
              </Button>
            </DialogClose>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
