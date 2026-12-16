# `/btw` verifyrecord

日period：2026-09-10。divide支：`codex/btw-side-question`。basethread：`8dae851b9b622f2ff2631f332fde9719d0b16fba`。

useusestandalone PostgreSQL testlibraryanddatadirectory；realmodelcredentialonlyinjectionstandalonetestenvironment，nowriteentercodeorthisrecord，alsonomodifyproductdefaultmodel。Go 1.26.3、norma v0.3.6、Next.js 16.2.9。

practicalmodelforword、returnforimage、工journeyassertand Qwen originalaudittextthissavein [validation-2026-09-10.json](validation-2026-09-10.json)，thatinno API credential。

## 工journeycheck

| scope | result | evidence |
| --- | --- | --- |
| structuretransformmessage、toolparameterdeep拷贝 | passpassed | `TestCheckpointDeepCopyAndBoundaries` |
| summary / compressrequestnotcoverage、completereplyandfinal statesendcloth、半segmentreplyexclude | passpassed | `TestCheckpointDeepCopyAndBoundaries`、`TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| practicalmodel池become员identity | passpassed | `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| toolallocatefor、20 groupbackput、predictcalculate裁剪andexceedlimiterror | passpassed | `TestBuildRequestCompactionToolPairingAndBudget` |
| mainbesiderouteandrow、doubletowardscancel隔离 | passpassed | 阻塞type Provider，`TestMainSideConcurrencyAndIndependentCancellation` |
| notoolexecution、streaming / nonstreaming、failedwhenalreadyhaveusevolume | passpassed | `TestServiceNoToolsAndUsageOnFailure` |
| real norma ChatAgent + thisground Read tool、main transcript / livemove隔离 | passpassed | `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`，streamingandnonstreamingsubuseexample |
| persistenttransform、dividepage、幂etc、heavystartkeepsomebackanswer | passpassed | `TestSideHistoryIdempotencyPagingAndRecovery` |
| clearand迟towriteenter竞争、father资sourcedelete、versioncompare | passpassed | `TestSideClearLateWritersAndDeletedParent` |
| MainAgent / Worker archiveandrestore，v1/v2/v3 | passpassed | `TestSideTaskArchiveVersions` |
| threetypefatherinterface、authentication、资sourcereturnbelong、Worker 逻辑delete | passpassed | `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`、`TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| 忙碌mainsessioncanbesideroute、standalone SSE heavyconnect / breakopen、cancel、clear | passpassed | `TestSideHTTPBusyIsolationClearAndReconnect` |
| eachfathersession 1 / fullscope 4 andsend | passpassed | twocount `TestSideHTTP…` useexample |
| submitfrontsnapshotfalllibrary、heavystartcontinueask、oldsessionnotcanfakebuildsnapshot | passpassed | `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| bufferexistinofconfigurationbydeleteormodelchangechangeafterrejectcontinue | passpassed | `TestSideRejectsDeletedOrChangedCachedProfile` |
| archivefrontcancelandetcwaitfinalbackanswerandusevolumefalllibrary | passpassed | `TestSideTaskDrainPersistsBeforeArchive` |
| streaming消费onementionfrontcancelwhenonlyrecordonesecondaryusevolumeandbesideroutereturnbelong | passpassed | `TestSideUsageRecordedOnceOnConsumerCancellation` |
| heavystartautomaticrestoreof Worker / deadline runabovebelowtextcontinuesendclothnewsnapshot | passpassed | `TestSideRestoredWorkerRuntimePublishesNewCheckpoint` |
| each otherclosepackage race check | passpassed | belowcolumncommand |
| TypeScript andgenerateproduceconstructbuild | passpassed | `npx tsc --noEmit`、`npm run build` |
| newfrontendmodule Biome | passpassed | `biome check`，3 countnewmodule |

insinglealoneofcandiscarddatabaseinconfiguration `ARTEX_PG_DSN` after，canbyrepeatappearautomationcheck（notneedpoint togenerateproducelibrary）：

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

fullvolume Go backreturnnotisfull绿：`server` packagehavetwocountsincehavetestintemporarydirectorycleanranksegmentfailed，equalreport `TempDir RemoveAll … directory not empty`：

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

fromabove述notmodifybasethreadexportsource codeafter，ineach othersame隔离environmentheavyrun `server` package，alsorepeatappearthistwocountcleanfailed。basethreadrunotherappear `TestCoreTaskLifecyclePG` oftargetnodecountvolumeassertfailed；finalmodifyafterof `server` backreturnnothisassertfailed。otherpackagepasspassed，thissecondarybesiderouteeach othercloseuseexampleand race checkpasspassed。nowillbasethreadissuemarkisthissecondary验receivepasspassed，alsonoishideissuemodifysincehaveassert。

Next.js constructbuildoutputalreadyhaveofmultiple lockfile / workspace root pushbreakwarning；constructbuildcompleteandallpagegeneratesuccess。

## browsedevicecheck

useuse Codex In-app Browser，connectionstandalonethisground Go serviceand Next.js opensendservicedevice。桌faceand 390 × 844 窄屏completebybelowmanualautomationoperation，checkscreenshotandbrowsedevicelog：

- generalpass聊dayrunperiodtimeinput `/btw`，maincontentandbesideroutesamewhenshow；桌facesidebarcorrectusually。
- continuous追ask；besideroutestoppedafterkeepalreadygeneratesome；mainprocesscontinue。
- closefaceboardwhenrequestcontinue，heavyopenafterrestorecompleteofbackanswer；refreshpageafterempty `/btw` restorehistory。
- 窄屏 Drawer ofinput、button、historyandcloseoperationcorrectusually，no横towards溢output。
- clearuseuseconfirm弹窗，clearafterhistory消lose，main transcript andsnapshotkeep。
- task MainAgent andtwocount Worker dividedo notmentionaskandswitch，Agent labelandhistorynotstringword。
- 阻塞typethisgroundmodel夹toolmaintain Worker run；from Worker maininputframesubmit `/btw`，stoppedbesiderouteafter Worker stillshowreal-timerunandselfselfofpausedbutton，besideroutesavesomebackanswer。
- browsedeviceerror / warninglogisempty。

cancontrol夹tooluseatpreciseverifyandsendwhensequence，notdependencyrealmodelofoutput速degree。debugperiodtimetwosecondary Worker runwhenchecknotshapebecomevalidandsendwindow（taskalreadyend / backanswermentionfrontend），修correct夹toolafterheavydoandpasspassed；notwillthissomeinitialoperationrecorddovalidpasspassed。

## realmodelforword

优先probe `grok-4.6`，OpenAI compatibleinterface `http://127.0.0.1:12580/tingly/openai`。probe HTTP 200，returnmodelname `grok-4.6` and `READY`，耗when 2.82 second。firstselectcanuse，thereforenoenable Tingly `glm` or智谱 `glm-5.3` 备usechain；thistwocount备useservicethissecondarynoverify。

| scenario | practicalresult |
| --- | --- |
| mainsessionrunperiodtimeinquireasset、target、mark | return `redhaze.top`、firstpagereadandsummarytarget、`BTW-REAL-0910`；besideroutecomplete，16.97 second |
| mainsessioncompletefirstpagereadafterinquiretoolrelyaccording to | correctconfirmintroduceuse WebFetch 200、curl skipconvert 301 → 302 → 200、pagetitle；7.24 second |
| besiderouterequire Bash createtestfile | rejectexecution，targetfilenotcreate；7.74 second |
| completeafterofbesideroutenotchangechangemainabovebelowtext | main transcript SHA-256 andmainlivemoverecordmaintainonecause；besideroutetoolexecutionsecondarycountis 0 |
| truecorrectstopped / heavystart Go serviceaftercontinueask | keepfirstfront 3 itembesideroutehistory，directfrompersistenttransformsnapshotbackanswerasset、markandtitle，notheavyrunmain Agent |
| newsessionuseuse Grok nonstreamingconfiguration | correctconfirmbackanswerassetand `ATOMIC-0910`；returnandsaveusevolume：input 11734、output 138、cache_read 11520 |

asset案例ofmainsession使use WebFetch and Bash/curl read公开首page，落地pageis `https://id.redhaze.top/home`，titleis“红幕科技 RedHaze Group · full球综mergegroupportal”。Bash toresponsetemporaryexistatthisgroundtestfile；nottowards远endexecutionwriteenter。thisfactand“besideroutenoexecutiontool”divideopencore验。

main transcript checkvalue：`e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`。

**usevolumelimit：** Tingly of Grok streamingresponsenoreturn usage。otherrowdirectsend `stream_options.include_usage=true` verify，HTTP 200、12 countdata帧、0 count usage 帧。thereforestreamingtestinof 0 tableshowendpointnomentionsupplyusevolume，cannotexplainisnocount费。nonstreamingusevolumebyand夹tooloffailed / cancelusevolumeallcorrectconfirmsave。

## Qwen audit

审查model `qwen-flash`，OpenAI compatibleinterface `https://dashscope.aliyuncs.com/compatible-mode/v1`，HTTP 200。mentionsupply了frontthreeitemrealbesiderouteforword、mainsessiontoolrelyaccording toand工journeyassert；return `verdict: accept`、`concerns: []`，recognizeisbackanswerandasset、mark、pagereadevidenceonecause，besideroutetoolreject符mergeconstraint。auditusevolume：prompt 6625、completion 312、total 6937。

thissecondary Qwen auditscopenotpackagecontainaftercomeappendofserviceheavystartandnonstreamingtest。Qwen for“nowriteenter”of概括passedwide：mainsession curl confirmrealcreate了thisgroundresponsetemporaryfile，abovetextalreadyclarifyrecord。andsend、zerotoolexecutionand transcript 隔离by工journeyassertjudgment，modelauditonly辅助assessanswer质volume。
