# changelog

thisitem目of重要变更recordin此filein，格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)。

## [Unreleased]

## [0.5.70] - 2026-12-01

### platform（11-26 ~ 12-01 fixedbatch，thisfrontmistakemark v0.3.25-29）

- **intercept**：
  - onlyreadpredict筛——echo/curl GET/dig/cat etc 80% no副dousecommand免 AI judge（whitenamesingle+黑namesingle+bash -c/$() 递returndetermine+workdirectoryinsidewriteenterputrow）；
  - portprobe（echo > /dev/tcp）/temporaryfile/arithmetic/variable赋valuenotagainneedmanualapproval；
  - scopereturnbelongbycommandpracticalhostprecisechecklibrary（matched/unknown），unknown≠越boundary，onlyreadprobeputrow；
  - judgeconnectentertaskauthorizationscope（scope injection），修correct"authorizationtestbyjudgebecomeattack"ofsystemabilitymistakejudge；
  - emptycommand/emptyparameterdirect短route。
- **findings**：
  - reportbodydeclarationofstrictheavyleveldo notbackwrite severity field（sealface/columntable/retestthreeplaceonecause）；
  - reportsealface/assetcolumntable剥除platforminsidedepartmentinjectionchunk（attachitempath+worker pointintroduce）。
- **c2-classic**：暗色do战main题（NukeRat 风frame）：暗色variable+topdepartmentmenuitem+processtable USER/CPU column+main题switch；fixed Windows below build:static of NEXT_EXPORT compatible。
- **工journey**：gofmt 1.26 systemoneformat。

## [0.5.65] - 2026-11-12

### Webshell

- **zip/unzip offailedbackshowchangebecomecanselfselfexplain**：dofaceboardwhenpointwrongonesecondarythenlookoutputcome了 —— sourcepathfillbecomedirectorygosolvepackage，PHP onlybackonesentence `cannot open zip`，looknotoutputis「pathnotiscompresspackage」stillis「no zip extension」stillis「notpermission」。appearinbackshowcarrypathandthreetypecancanreason；emptypackage/notis zip of情况alsofrom `OK 0` changebecomeclarifyoferror，notagainletpersonmistakebyissolvepackagesuccess（Java payloadand PHP carriersync）。

## [0.5.64] - 2026-11-12

### Webshell

- **PHP carrierof zip/unzip and Java forcomplete**（dofaceboardwhenrealtestoutputcomeof差异）：
  - hitpackagechangeuse `SELF_FIRST` 迭generationandtoeachdirectory `addEmptyDir`，emptydirectorysolvepackageafternotagain消lose；entry nametoreverse斜杠switchbecome `/`，Windows targethitofpackagein Linux abovesolveoutputcomewill notisonecountexceedlongfilename。
  - solvepackagefromwholepackage `extractTo` changebecomeone by oneitemcheckaftersingleitemsolvecompress：`../`、absolutelyforpath、carrydrive letterofentryonelawdiscardandinbackshowtaildepartmentcountcount（`OK 12 (skippassed 1 countexceptionentry)`），and Java payloadofrowisandbackshowformatonecause。wholepackagesolvecompressnotway拦越boundaryentry，andcompresspackagecancanfromtargetmachineabovearbitrarybitset。
- faceboard、interface、Java payloadthreeplaceof zip/unzip semantic至thissystemone（directory递return / emptydirectorykeep / Zip Slip discard / `OK <n>` backshow）。

## [0.5.63] - 2026-11-12

### Webshell

- **controlplatformnew「compresssolvecompress」faceboard**：sourcepath + targetpathtwobar，hitpackage/solvepackageeachonecountbutton，targetkeepemptywhenby惯examplepushguide（`/var/www/html` → `/var/www/html.zip`，`/tmp/site.zip` → `/tmp/site`，nocompressaftersuffixthento `<name>_out`，avoidsolvetooriginalpackagepathabove）。hitpackage/solvepackageallintargetmachineabovecomplete，nottostationpointfilepullbackthisgroundinconvert。
- faceboardfor PHP and Java carriersamewhenopen：PHP go `ZipArchive`，Java gopayloadhereof `java.util.zip` implement，interfaceandbackshowonecause（hitpackageback `OK <bytecount>`、solvepackageback `OK <entrycount>`，skippassedof越boundaryentryattachintaildepartment）。
- 沿use 0.5.62 ofpayloadsiderowis：directory递return、emptydirectorykeep、`../` andabsolutelyforpathentryinsolvepackagewhendiscard。

## [0.5.62] - 2026-11-12

### Webshell

- **Java carrierrepairabove zip/unzip**（至this Java carrierandscriptthiscarrierofplugincapabilityfaceforcomplete）：
  - hitpackageuse `java.util.zip.ZipOutputStream` streamingwritedisk，directory递return、**emptydirectoryalsosessionfalloneitem entry**（elsethensolvepackageafterdirectorydirect消lose，stationpointrestorewhen少onelayer）；entry namesystemone `each otherforpath + '/'`，sameonecountpackagein Linux/Windows abovesolveoutputcomestructureonecause；singlecountfileby锁/no permissiononlyskippassedandcountcount，notbecauseisonecountlogfilegive upwholepackage。
  - solvepackageuse `ZipInputStream`，each entry rule范transformaftermuststillfallintargetdirectoryinside，**`../` andabsolutelyforpathwritewayonelawdiscard**（Zip Slip）。compresspackagecancanfromtargetmachineaboveanysource，payloadcannotallocatemergeit往solvecompressdirectoryoutsidefacewritefile。
  - backshow沿usescriptthiscarrieragreement：success `OK <bytecount>` / `OK <solveoutputentrycount>`，failed `ERROR:` openhead；skippassedentrycountattachintaildepartment，let「package损坏」and「permission denied」canareadivideopen。
- `webshell_plugin` repair `zip`/`unzip` and `src_path`/`dst_path` parameter，andinthisgroundfirstcheckparametercompletefull（targetendonlysessionbackonesentence「executionfailed」，looknotoutputis漏了whichcount）。
- Java carrierofrejecttext案remove「compressstillisscriptthiscarrier专belong」——thissentencealreadythroughexpired了。

## [0.5.61] - 2026-11-12

### Webshell

- **Java payloadrepaircompletescriptthiscarrier剩belowofthreeitem**（至this Java carrieronly差 zip/unzip）：
  - `servlet_list`：use Servlet 3.0 of `getServletRegistrations/getFilterRegistrations` enumerationregisterand映射，smoothcarrytooutput `contextPath`/`serverInfo`/`javax|jakarta` and ServletContext belongabilitynameof**type**（onlytotypenotto toString —— belongabilityhereusuallyhaveconnection池forimage，toString cancanis半pagenoclosetextthis）。not碰allowdeviceinsidedepartmentclass，Tomcat/Jetty/Undertow onesetcodepassuse。
  - `jar_load`：upload jar totargetmachineand `URLClassLoader` load，backreportpath、class count、packagehereof JDBC driver。loaddevicehangin **ServletContext belongability** aboveandnotisstaticfield——payloadclasseachrequestallsessionbyheavynew `defineClass`，staticfieldlivenottobelowonesecondaryrequest。
  - `screenshot`：`java.awt.Robot` 截屏back `IMG:<PNG base64>`；headless environmentfirstjudge `isHeadless` toonesentence「iswhatnotcanuse」，avoidbywhenbecomepayload坏了。
- **db support `jar_path`（classpath outsideofdriver）**：target classpath nodriverwhen，use `jar_path` point totargetmachineaboveofdriver jar（逗number/dividenumberdivide隔cantomultiple，driverpackageusuallydependency slf4j ofclass）。thishere**mustbypass `DriverManager`**：`registerDriver` sessionby「calloneclassloaddevicecancannotlookseedriverclass」check，cross loader onelawreject；changebecomegetto `Driver` realexampledirect `connect()`。driverinitialtransformfailedwhento**mostafteronecountexceptionreason**carryback（`NoClassDefFoundError: org/slf4j/LoggerFactory` thisclassinformationjustistruecorrectcanoperationofthreadsearch）。

#### passedjourneyin修dropofthreecount坑

- **reflectioncallnotcanseeimplementclass**：`JarFile$JarFileEntry` ispackageinside私haveclass，use `safeCall(e,"getName")` sessionbecauseaccesscheckreturn null，tableappearis「13MB of jar onecount class allcountnotoutputcome」。changebecomedirectconvert `JarEntry`（classherecandirectwritetypethendo notreflection）。
- **`setAccessible` in JDK 9+ cancanby拒**（`InaccessibleObjectException`）：originalcomesessiondirectinbreakwholeitemreloadchain，appearinpackagein try hereexittransformisbydefaultcanseeabilitycontinue试，andforeheadoutsideconnect住 `IllegalAccessException` go试belowonecountreload —— allowdeviceimplementclassnotcanseewhen，samenamewayway往往incanseefatherclassabovealsodeclaration了。
- **multiplepackageload**：singlecount URLClassLoader needsamewhenhangmainpackageanddependencypackage，elsethendriverclassofstaticchunkin `forName` whenthen `NoClassDefFoundError`。

### Agent

- `webshell_plugin` repair `servlet_list`/`jar_load`/`screenshot` and `jar_path` parameter；Java carrierrejecttext案andcapabilityboundarysync（only剩compressisscriptthiscarrier专belong）。
- playbook segment [B']：Java carrierlackdriverwhen「first jar_load / point toalreadyhave jar，again db_exec carry jar_path，dependencypackageonestartto」，andinstruction `servlet_list` ofuse途（passedfilterdevicechain、暴露ofmanageendpoint、insideexisthorseiselsetrueofregisterabove）。

#### morecorrect 0.5.60 ofoneplace说way：Undertow andnotsupportrunperiodregister Filter

0.5.60 writeofis「`servletcontext` pathto Undertow / WebLogic / GlassFish use」。realtest（Undertow 2.3.18 + jakarta，mostsmallcarrierrunin 18083）：

- `ServletContextImpl.addFilter` first `ensureNotInitialized()`，alreadyinitialtransformofabovebelowtextdirect抛 `UT010041: The servlet context has already been initialized, you can only call this method from a ServletContainerInitializer or a ServletContextListener`；
- i.e.usebypassit，`ServletPathMatches` ofmatchdatainfirstsecondaryrequestafterthenbufferexist（`initData()` onlyis `getData()`，noheavybuildenterport），Filter chainindeployperiodthenset死了。

sothisitempathonlyin「abovebelowtextstillnotinitialtransform」whenjustcancantake effect，forrunningoftargetbasethisinvalid。each othershouldtunewhole：

- `memshell_probe` fornon Tomcat/Jetty allowdevicerepair `note`，directinstructionthisallowdevicerejectrunperiodregister、thisitempathbig概率failed，探toof context stillcanuseatinformationcollect；
- injection/卸载failedinformation剥torootbecause（`rootCause`），notagainonlyshow `InvocationTargetException` —— abovefacethatsentence UT010041 justiscanoperationofinformation。

### verify（192.168.17.150）

- Servlet enumeration：Tomcat 10.1.61（`api=jakarta`，2 servlet/1 filter，映射correctconfirm）、Jetty 11.0.24（jakarta）、Jetty 9.4.58（`api=javax`）threeplaceequalcorrectconfirm。
- Servlet enumerationotherin Undertow 2.3.18（thismachinemostsmallcarrier，jakarta）verify：`servlets=[default, t]` 映射correctconfirm，`attributes` canreadto `jakarta.servlet.context.tempdir`。
- insideexisthorsein Undertow abovesuch asrealfailed（UT010041），notagainfakeinstallbecome「pathall试passed了」。
- Jar + driverstraightconnect：to 12.9MB of sqlite-jdbc and 68KB of slf4j throughplatform API uploadto Jetty 11 target（b64 after 17.2MB reporttextpasspassed）→ `jar_load` backreport 124 count class、driver `org.sqlite.JDBC` → `db_exec` carrytwocount jar pathbuildtable/插enter（affected=1）/checkinquire（`{"id":"1","name":"forang"}`），driveridentify `org.sqlite.JDBC@/tmp/forang-sqlite.jar,/tmp/forang-slf4j.jar`。
- 截屏：Tomcat/Jetty equalback headless instruction（符mergepredictperiod）。
- backreturn：exec/proc/net/db_probe、insideexisthorseinjection→trigger `uid=0`→list→卸载→restore 404 fullpass；`go test ./webshell/ ./agent/` full绿。

## [0.5.60] - 2026-11-12

### Webshell

- **insideexisthorsecrossallowdevice**：thisfrontonlycanhang Tomcat（harddependency `StandardContext` and `org.apache.tomcat.util.descriptor.web.*`）。appearbyallowdevice挑path、failedsmoothsecondarylowerlevel，returnherecarry `via=` instructionpracticalgoofiswhichitem：
  - `tomcat-context`：`FilterDef` + `FilterMap` + `filterConfigs` threeplaceregister（originalpath，rowisnotchange）；
  - `jetty-handler`：`ServletHandler` of `_filters` columntable + `FilterMapping`；alreadystartof Jetty sessionreject `addFilter*`，thiswhendirectchangecolumntableandmanual `start()` letallowdeviceto `init(FilterConfig)` runcomplete。classnameby `org.eclipse.jetty.servlet.*` → `ee10/ee9/ee8` smoothsequenceprobe，coverage Jetty 9.4–12；
  - `servletcontext`：Servlet 3.0 of `addFilter` + `addMappingForUrlPatterns`，Undertow / WebLogic / GlassFish thisclassallowdeviceonlyrecognizethisitemroute。
- **allowdeviceprobe（`memshell_probe`）**：outputallowdevicetypeclass、Servlet API（javax/jakarta）、canattemptofinjectionpathandcurrent filter count；`memshell_list` alsocarry `container`/`via`，便atjudgment「injectionsuccessbutnottake effect」ispathissuestillisrealexampletransformissue。
- **卸载semantic修correct**：allowdevicenorunwhen卸载interfacewhen（Servlet 3.0 onlyincreasenotdelete），such asrealback「needheavystartallowdeviceorchangeuse专havepath」，notagainfalseinstallsuccess；samename filter thiscomethennot existinwhenback「not found（cancanalready卸载）」，notagainreportfailed。
- `memshell_probe` 纳enter Java carrierwhitenamesingle（thisfrontonlyhave UI/scriptthiscarriercantune）。

### Agent

- newcodetailchunk **WebShell afterpenetration playbook**（segment [B']，`webshellPlaybookBlock`）：worker ofpromptwordbodyfrom `agent_prompts`（firstsecondarybroadcasttypeafterbyuseredit），changecodehereofdefaultbodytocannotalreadydeployrealexample；thissegmentputincodehererandomtwoentermakeappend，upgradeleveli.e.take effect。content：nonmustneednot驻keep、`webshell_gen` → `webshell_exec` → `webshell_plugin` ofchainroute、Java carrierplugincanuseabilityandlackdriverwhenofprocess、privilege escalationfaceonlyread、insideexisthorsemustcarrydoorprohibitandverifyafter卸载。
- `pentest` and `web` predictsetsyncrepair「getto shell ofafter」ofwayway论segmentfall（`webshell_privesc` onlyread、insideexisthorsecarrydoorprohibitand卸载纪law）。
- `webshell_plugin` tooldescriptionrepairinsideexisthorseofallowdevicesupportscope。

#### fixedofissue（Jetty truemachineabovejust暴露offiveplace）

- **Jetty toallowdeviceclassfor webapp hide**：`Class.forName("org.eclipse.jetty.servlet.FilterHolder")` in JSP hereinevitable `ClassNotFoundException`（`WebAppClassLoader` 屏蔽了 `org.eclipse.jetty.*`）。changeuse「lodgemainforimageselfselfofclassloaddevice」load（`hostClass`）。
- **createof FilterHolder not `start()` nottake effect**：holder placeatnotinitialtransformstatuswhen Jetty sessioninbuildchainwhenskippassed，tableappearis「injectionreturnsuccess、`memshell_list` alsocolumnoutput了，butrequestrootthisnotthroughpassedit」。injectionafterrepair `start()`。
- **Jetty 9.4 and 10/11 ofinsidedepartmentexist储shapestatenotsame**：9.4 is `FilterHolder[]` / `FilterMapping[]` countgroup，10/11 is `List`。by `List` strongconvertin 9.4 abovesession「columntablelooknotto、卸载findnotto」，appearbytwotypeshapestatereadwrite（`jettyList` / `storeJettyList`），andrepair `invalidateChainsCache()` let 9.4 losedropoldchainbufferexist。
- **reflectioncall `chain.doFilter` mustfirst `setAccessible(true)`**：Jetty of `ServletHandler$ChainEnd` ispackage私haveclass，waywayalthoughis public，butfrompayloadofclassloaddevicelooknotcanaccess，session `IllegalAccessException`——and Proxy 又sessiontoit裹become `UndeclaredThrowableException`，finaleach「notcarrydoorprohibit」ofrequestall 500，pageabovelooknottoanyhaveuseinformation。
- **exception透pass**：chaintypecall抛outputofexceptionoriginalcomeby「reflection + Proxy」twolayerpackageinstall，business 500 ofrealreasonloselose。appearsolveopen `InvocationTargetException`，receiveinspectexceptionpackagebecome `RuntimeException` 抛output。
- **Servlet 3.0 `addFilter` inalreadystartof Jetty abovenotcanuse**（`Context.checkDynamic` direct抛 `IllegalStateException`），so Jetty onlycango `jetty-handler`；thispathkeepisthatitallowdevice（Undertow/WebLogic）andnotstartabovebelowtextoffallback。

## [0.5.59] - 2026-11-12

> 0.5.0–0.5.58 ofintime迭generationnotone by oneitemrecord，this节summarythismachine webshell modulebecome型afterofcompletecapabilityface。
> thismoduleisfor哥斯pull（Godzilla）twoopenversioncapabilityof**formarkheavywrite**，notcopythatsource code：thatsetis GPL/authorizationnotbrightof
> Java Swing singlebody，direct搬codesession污染thisitemeyeof AGPL-3.0 dividesend。

### Webshell

#### newoffeature

- **Java dynamicpayload（jsp/jspx carrier）**：payloadsource coderandomtwoentermakeinsideembed，firstsecondarycallwhenintargetenduse `javac --release 8` appeareditbecomebytecode（mainversion 52），through wire protocolbelowsendafterbycarrier `defineClass` + reflectioncall，targetendnotfallanyfile。compileartifactby「source codesummary + javac mainversion」bufferexist。targetendonlyneed JRE 8+，notdependencyscriptthisengine，forprohibituse `Runtime.exec` ofoutsideonecutscriptthisexecutionofenvironmentstillcanuse。
- **insideexisthorse（Tomcat Filter，javax/jakarta doublecompatible）**：no need Nashorn（JDK 15 alreadyremove），changeuse `java.lang.reflect.Proxy` isallowdeviceitselfof Filter interfacegenerateimplement，reflectionsetbit `StandardContext` afterregister filterDef/filterMap/filterConfig threeplace；doorprohibitgocustomrequesthead，notcarrydoorprohibitoftrafficas isputrow。supportinjection、column举、卸载，卸载afterroutebyrestoreoriginal状。
- **privilege escalationfaceanalysis**：onlyread采collect + structuretransformdetermine，Linux 12 item / Windows 8 item（SUID、sudo configuration、docker groupand docker.sock、canwriteservicepath、plantask、insidecoreversion、Windows tokenpermissionand AlwaysInstallElevated etc），output risk dividelevelthreadsearchandoriginalevidence。**notbuilt-inany exp**：ththreeway exp authorizationstatusnotbrightsession污染dividesendauthorization，andfallgroundi.e.bycheck杀；platform负责judgmentcangowhichitemroute，exploitby Agent decideset。
- **Java payloadplugin：process / network / database**：scriptthiscarrierthatthreecountpluginrelytargetendexplaindevicerunsource code，Java carrieronlyhavebytecode，thereforeinpayloadhereuse JDK selfcarry API etcpriceheavywrite——processread `/proc`（Windows go `tasklist`，notdependencytargetinstallnotinstall `ps`）、connectionread `/proc/net/tcp`（notdependency `netstat`）、intranetscanusenon阻塞 `SocketChannel` + `Selector`（notforeheadoutsidestartthread，alsoavoidinsidedepartmentclassmultipleproduce class）、databasego JDBC straightconnectandbackstructuretransformresult。backshowstructureandscriptthispluginstrictsameconstruct，frontendfaceboardonesetpassuse。
- **responsebodyfakeinstallchain**：targetendbackpackagecanpackagebecome PNG（tEXt 元datachunk）、PDF（`/Thumb` FlateDecode flow）、GIF（LZW 光栅）；customerendnotexplicitconfigurationwhenbyfilesignatureautomaticidentify。secrettextnotagain塞 IDAT 像素tail——thatsessionby Go image像solvecodedeviceby `too much pixel data` reject。
- **Agent toolrepaircomplete**：new `webshell_privesc`（privilege escalationfaceanalysis）and `webshell_plugin`（database/intranetscan/process/insideexisthorsepluginpassway），thisfrontthistwoclasscapabilityonlyhave UI and HTTP API enterport，Agent unable toselfmaincall。auditmodebelowtwooneand `webshell_exec` oneandprohibituse。

#### fixedofissue

- **fixed Java payloadone旦containinsidedepartmentclassthenwholeitemchainrouteinvalid**：`javac` sessionis匿name/insidedepartmentclassforeheadoutsideproduceoutput `Payload$1.class`，andcarrieronly `defineClass` mainclass，targetendtableappearis「connectabove了buteachoperationallreport `NoClassDefFoundError`」。appearchangeisno needinsidedepartmentclass，andincompileperioduse `extraJavaClasses()` directintercept——宁cancompilefailed，alsonotneedsilentgenerateonecountrunnotseemofpayload。
- **fixedcarrierwrite死 `javax.servlet.ServletInputStream` guidecause Tomcat 10 compilefailed**：requestbodychangedeclarationis `java.io.InputStream`，twocountlifenameemptytimeallcancompile。
- **fixedinsideexisthorse卸载残keep**：Tomcat 10 of `filterMaps` fieldstructureand 8/9 notsame，byfieldnamechangewritesession漏。appearchangego `StandardContext` publicopenwayway + countgroupheavybuild。
- **fixedhandwrite GIF LZW incodewide 9→10 boundarysolvecodewrongbit**：changeuse `compress/lzw` of LSB changebody。
- **fixedscriptthiscarrierand Java carrieroffileoperationbackshowformat漂move**：`list` mustis JSON countgroup（name/size/is_dir/mtime）、`read` mustis base64、thatremainingis `OK`，frontendbythissetagreementparse，漂movei.e.「directoryparsefailed」。
- **fixedcontrolplatformsessiontopbarrepeatrendertwocount「commandexecution」button**。

#### alreadyknowlimit

- insideexisthorseeyefrontonlycoverage Tomcat（WebLogic/Jetty/WebSphere ofallowdevice API eachbecomeoneset，needdividedo notimplement）。
- Java carrierofdatabaseplugindependencytarget classpath abovealreadyhave JDBC driver（scriptthiscarriercantodriverhitenter payload，bytecodedonotto）；lackdriverwhenclarifyerrorandpromptchangeuse `jar_load` orcommandrowcustomerend。
- compress、Servlet enumeration、Jar load、远journey屏幕screenshotstillisscriptthiscarrier专belong。

## [0.3.15] - 2026-10-07

### intercept

#### newoffeature

- **newbuilt-in拦截rulethen「delete类interfacepath」**：此frontbuilt-inof HTTP break性rulethenonly认 DELETE **方way**，and多countshoulduseofdeleteinterfaceuse GET/POST 就能trigger，`curl 'http://t/api/user/delete?id=1'` thisclasscallsessionrealdeletedroptargetdata。appearrepaironeitem `deny` rulethencoverage `/delete /del /remove /unlink /erase /destroy`（movewordaftermustfollowdivide隔符，`/delivery`、`/details`、`/delta` will notmistake拦）。alreadyhaverealexampleupgradelevelafteralsosessiongetto，canin「system → commandintercept」herestopuseordelete。
- **modelfallbackapprovalof token 消耗cansinglealoneview**：approvalcallthisfrontnostandaloneofcountvolumereturnbelong，花了multiple少onlycanrely猜。appearinitsinglealonecountvolume，「system → commandintercept」of「modelfallbackapproval」openclosebelowwaynewusevolumecard——callsecondarycount、input、output、bufferexistreadwritefiveitem累countsystemcount，addone张near 30 dayeach日消耗of迷you柱image。

### vulnerabilitypush

#### newoffeature

- **vulnerabilitydiscoverysupportpushto IM**：new「system → passknowpush」page，cantoscandiscoverypushto**DingTalk、Feishu、enterprise微信、passuse Webhook、Telegram、邮item**sixtypechannel。sameonetypecanallocatearbitrarymultiplerealexample，eachrealexamplestandalonesetstartstop、limitflowandpassedfilterrulethen。
- **pushwhenmachinedividereal-timeandsummarytwotypemode**：real-timemodehiti.e.one by oneitemsend；summarymodebyfullscopecycle（default 30 minute）mergeandbecomeoneitemmessage，openheadtooutputnewcountvolumeandleveldo notdistribute。想do「highdangerreal-time、thatremainingsummary」thenbuildtwocountchanneldividedo notconfiguration。
- **passedfilterrulethensupportfourcount维degree**：mostlowstrictheavyleveldo not、specifytask / assetscope、vulnerabilitytypeclosekeywordpackagecontainandexclude（excludeexcellentfirst）、iselsereceiveplacesetstatuschange（defaultclose）。messagecarry「viewdetails」button，targetaddressbyfullscope「backchainaddress」configuration，keepemptythennotcarrybutton。
- **deliveryhistoryandmanualheavysend**：columnoutputeachdeliveryofstatus、attemptsecondarycount、failedreasonandplacebelongchannel，canbychannelandstatusfilter；faileditemcanonekeyheavysend（heavysendsessionclearzeroretrycountcount）。
- **channelcredentialcovercodebackshow**：Webhook address、add签key、Bot Token、SMTP passwordetconlybackshowcarrytailnumberpromptofcovercodevalue；submitwhenas isbackpasstableshow「notmodify」，clearinputframethendeletethisfield。

#### fixedofissue

> this节isfeaturebeginningversioncompleteafteroneroundsafefullauditofconclusion，eachallfirstrepeatappear、again修、againrepairbackreturntest。

- **fixedcovercodecanby「changetargetaddress、keepcredential」bypass（strictheavy）**：configurationmergeandfor「notmentionandofkey」onelawkeeplibraryinoriginalvalue，atisonlychangeaddress、forcredentialavoidandnot谈，thencanletserviceendtolibraryhereoftruecredentialsendtoarbitraryaddress，andcompletefullsilent。appearrulesettargetaddressone旦change，eachcredentialfieldallmustexplicittablestate——tonewvalue，orexplicitkeepemptytableshownotagainneedneed。
- **fixed markdown 系channelfornotcan信contentzeroconvertmeaning**：vulnerabilitytitleandsummaryfrommodeloutput、asset URL fromscan results，constructbuildoftitlesessioninDingTalk / enterprise微信 / Feishuhererenderbecomecanclickoutsidechain，imagelanguagewaythensessioninrenderwhenbycustomerendpullgetandleak阅readone IP。appearsystemonedosinglerowtransform + markdown 元characterconvertmeaning，andconvertmeaninghappenineachchannelofrenderoutputportandnontotaluseoftitlefunctioncount。
- **fixeddeliveryaddressof SSRF face**：thisfront环back、intranetand云元dataaddressonelawcandelivery，andfailedresponsebodyfront 200 bytesessionenter `last_error` andbydeliveryhistorybackshow，constructbecomeoneitem半盲readoriginallanguage。appearchangein**拨numberranksegment**set防，coverage DNS heavybind，andrejectcrosshostheavytargeted；环backandchainroutethisgroundaddressneedexplicitsettings `ARTEX_NOTIFY_ALLOW_LOCAL=1`，RFC1918 私netstillputrow（intranetselfbuild SMTP in继很usuallysee）。
- **fixedpushcredential经errorinformation外泄**：钉钉of `access_token`、企业微信of `key`、Telegram of bot token allin URL here，anddeliveryfailedwhencomplete URL session流入 `last_error`、delivery历史、serviceendlogandfrontend提示four处。现统one脱敏，onlykeep `scheme://host` and底layerreason。
- **fixedsummarymessagebytruncateafterwholebatchmarkalreadysendreachguidecauseofsilentloselose**：by截dropofvulnerabilitysincenotinmessagehere、alsonotinfailedcolumntablehere，deliveryhistoryyetshowsuccess。appearchangeisby**wholeitem**hitpackage，onlymarkinstallenterthisitemofthatsome，thatremainingbackqueuecolumnetcbelowoneitemcontinuesendandnot消耗retrysecondarycount，messageheaddepartmentalsowritebrightstillhavemultiple少itemwillinbelowoneitemcontinue。
- **fixedmostlowleveldo notthresholdhitwrongcharactersessionletpassedfilterdevicesilentinvalid**：`min_severity` writebecome `hgih` thisclass笔mistakewhenunknownleveldo notsequencecountis 0，determineexittransformbecome恒true，userbyisonlyreceivehighdanger、practicalallvulnerabilityallby灌enter群here。appearatwriteenterpathcheckgetvalueandcolumnoutputoptionalvalue。
- **fixed `rate_per_min = 0`（notlimitflow）notcanreach**：writelibrarythisonelayertoexplicit 0 悄悄changebecome了defaultvalue，operationonebyisputopen了limitflow、practicalstillby卡着。defaultvaluechangetointerfacelayerinfielddefaultwhenfill。
- **fixedsummarychannelcompletefullbypasstoken桶**：`rate_per_min` for digest modethisfrontnoanydouse。appearinleadgetitemcountsamewhenreceivethisroundforeheaddegreeandinsideexistaboveboundarytwocountconstraint。
- **fixedfailedplacesetbywholebatchmostbigattemptsecondarycountjudgment，let老deliveryconnect坐newdelivery**：onecountalreadyretrytwosecondaryof老deliverysessiontosamebatchherefullnewofdeliveryonestart拖enter failed，newvulnerabilityonesecondaryretryallnotuseabovethenpermanentloselose。appearchangeisone by oneitemdecideset。
- **fixedsummarybatchinsnapshotunable toparseofdeliverybysilentmarksuccess**：thisclassentrysessionbyrenderranksegmentskippassed，yetrandomwholebatchonestartcalculatedosuccess。appearinexplicitjudgefailedandtooutputreason。
- **fixedsinglechanneleachrounddeliveryitemcountcancanexceedoutput租约whenlong**：multiplerealexampledeploybelow，租约expiredofrowsessionbyheavynewleadgo、repeatsendanddoubleportion递increaseattemptsecondarycount。appearby「租约 / singlesecondarytimeout」倒pusheachroundlimit，andhaveasserttothisseveralusuallyvolumeofclose系钉死。
- **fixed Telegram truncatecancancutbreak HTML realbody**：truncateonlyavoidopen了半截label，notavoidopen `&amp` thisclassrealbody残片，andparsedevicecancantherefore拒receive**wholeitem**message。appearintwooneallbackavoid。
- **fixed邮itemchanneltotemporaryability SMTP failedjudgebecomepermanentfailed**：灰namesingle `450` thisclass 4xx istemporaryreject、thisthis稍afterretry，thisfrontonelawjudge死，enable灰namesingleofservicedevicesessionleteachpushallinfirstsecondaryattemptafterfailed。appearbyshouldanswercodefirstbitareadivide，4xx canretry、5xx permanentfailed。
- **fixedsubmitneststructurewhensessiontrueoftocovercodecharacterfacevolumewriteenterlibrary**：像 `webhook.headers` thistypeforimagefieldonlycanoverallcovercodeoroverallsubmit，tocovercodesentinel塞enterforimageinsidedepartmentsessionbywhenrealvalueexistbelowcome、guidecause鉴权silentinvalid。appearinthistypesubmitbyexplicitreject。

#### setcountinstruction

- **writevulnerabilityoftransactiononlydoonesecondary盲 INSERT**：`notification_events` andvulnerabilityinsameonetransactioninsidewriteenter，submiti.e.保prooftwooneoriginalsubonecause。thisitem INSERT 刻meaningnotreadchanneltable、notrunuserofpassedfilterrulethen，andby `SAVEPOINT` package住——elsethenoneitemallocatewrongofpassedfilteritemitemthencanin止transaction，lethighdangervulnerabilityexistnotenterlibrary。
- **deliveryuse租约leadgetandnonlongtransaction**：`FOR UPDATE SKIP LOCKED` leadgetaftertorowsetis `sending` andto `next_attempt_at` pushtonotcomedois租约，deliveryperiodtimenotholdhavedatabase锁；process崩溃keepbelowofrowsessionin租约toperiodafterbyheavynewleadget，self愈andwill notnolimitretry。
- **limitflownot消耗retrypredictcalculate**：firstbytoken桶calculateoutputthisroundforeheaddegree，againbythiscountcountvolumegoleadget。smoothsequencereversepassedcomesessionletbylimitflow挡belowofdeliverywhitecountonesecondaryattemptsecondarycount，threesecondarypredictcalculatebypureetcwait耗光afterfallenterfailed。

### testbasicfacility

#### fixedofissue

- **fixedcompany ICP returnbelonguseexampleofcleansmoothsequenceguidecauseofassetpermanent残keep**：`defer d.Close()` infunctioncountreturnwhenfirstexecution、`t.Cleanup` inthatafter，atiscleanlanguagesentenceallfallinalreadycloseofconnectionabove，error又bydiscard，testassetandcompanypermanent残keepinlibraryhere，stillsessionletotherbyassetcountcountassertofuseexample莫namefailed。appearchangeiscloseconnectionalsogo `t.Cleanup` andregisterinfront，samewhenletcleanfailedshowshape。

### traffic

#### newoffeature

- **trafficcolumntablesupportcontentsearch、path / statuscode / lengthfilterandcolumnarrangesequence**：filterrowsupportby**responsecontent**（gofulltextsearchintroduce）、**path**、**statuscode**（precisevalueor `2xx` thisclassdivide桶）、**responselengthscope**passedfilter，tableheadcanbywhentime、statuscode、responselengtharrangesequence，arrangesequence偏好recordinthisground。newtwocountsearchintroduce，alreadyhaverealexampleupgradelevelafterautomatictake effect；Agent toolof query 契约notchangemove。
- **trafficcolumntablenew「clearall」**：onesecondarydeletealltrafficrecord（ignorecurrentfilter），andcleansearchintroducealreadynotagainrecordofhistory host directory，clearaftersmoothcarrydoonesecondaryfullvolumecompressrealandpromptpracticalrelease了multiple少emptytime。alreadybindtovulnerabilityoftrafficevidenceexistinstandaloneofevidencelibraryin，notreceiveaffect。

#### fixedofissue

- **fixeddeletetrafficafter磁diskemptytimenotbyrelease**：searchintroducelibrarybuildlibrarywhennoenable `auto_vacuum`，file永notreceive缩；fulltextsearchintroduce又is `contentless_delete`，`DELETE` onlywrite tombstone andnotbackreceiveoriginal postings——deletetrafficreverseandletsearchintroducechangebig（realtestcatch 6MB body → searchintroduce 16MB，delete光afterstillis 16MB）。appearincreatesearchintroducelibraryenable `auto_vacuum=incremental`，eachsecondarydeleteafterinafterplatformdividechunkexecutionfulltextsearchintroducemergeandandincreasevolumebackreceive，graduallytoemptytimestilltosystem（sameonescenariobackfallto 104KB）；backreceiveinchunktimereleasewrite锁，not阻塞trafficrecordmake。

> upgradelevelinstruction：`auto_vacuum` onlycaninbuildlibrarywhensetset，therefore**alreadyhaverealexampleofsearchintroducelibrarystillisoldmode**，increasevolumebackreceiveinthataboveisemptyoperation（startwhensessionprintonerowprompt）。thisclasslibraryupgradelevelafter tombstone ofincreaselongalreadythrough止住，andalreadyoccupyuseofbody积use「clearall」backreceiveonesecondaryi.e.can——thatonestepsessiontolibraryconvertbecomeincreasevolumebackreceivemode，thisafter日usuallydeleteselfrowtake effect。

### LLM

#### fixedofissue

- **fixedcustomsessionheadin「onesecondaryability LLM call」pathabovenottake effect**：targetdecompose（th 0 round）and冷nodecompressallisnothang transcript store ofonesecondaryabilitycall，context aboveno session id，netclosesidethereforereadnottothishead——for opencode zen thisclasslackheaddirect 400 ofendpoint，tableappearis「th 0 roundfailed、aftercontinue planner roundsecondaryyetcompletefullcorrectusually」。appearisthistwoitempathexplicithangabovebyexplorationstablesetof session id，smoothcarrylet token usevolumecancorrectconfirmreturnbecausetoforshouldexploration（thisfrontcompletefullrecordnotto）。

### tool

#### fixedofissue

- **fixed MCP andcustomtoolofoutputtruncatenottake effect，bigresultwholesegment灌爆abovebelowtext**：MCP toolofreturnthisfrontcompletefullnotthroughtruncate，HTTP classcustomtoolthenbecausepassenteremptyoftoolabovebelowtext，onestraightusewrite死of 6000 characterandnonsessionconfigurationoflimit。appeartwoitempathsystemonego `actool.Capture`：bysession `MaxOutputChars`（default 30000）truncate，allocate了 `ToolOutputDir` whentofullvolumeoutput溢writeto磁disk、messagehereonlykeepopenheadfragmentandfilepointer。
- **upgradelevel norma to v0.4.3**：harness layersystemoneexecution `CaptureOnce`，anytool（contain今afternewof）allwill notagainbecauseis漏connecttruncateand溢爆abovebelowtext。

### deploy

#### fixedofissue

- **fixed反向代理部署below活动流连notabove**：SSE address此frontnoitem件拼成 `${hostname}:8787`，反代to 443 of部署herepagefrom `https://domain/` load、SSE yetbypoint tonotforpublicnetopenof 8787 port，tableappearislivemoveflowreverserepeatheavyconnect。appearby `NODE_ENV` areadivide：generateproducedefaultsamesource，only `next dev` keep `:8787` bybypass Next.js for SSE ofbuffer；`NEXT_PUBLIC_SSE_BASE` coverageportkeep。README supplement了reverseproxydeployinstruction。

### discovery

#### fixedofissue

- **fixed「byasset」viewimageassetcolumntable溢outputafterno滚moveitem**：outsidelayercardonlyto了 `max-height` andnoconfirmhighdegree，滚moveviewportofhundreddividecomparehighdegreeparsenotoutputcome，atisassetmultiplewhencolumntableeither撑破card、eitherbytruncateandunable to滚move。appeartohighdegreelimitdirectfalltoassettreeofnative滚moveallowdeviceabove，randomwindowhighdegreeself适should。

### database

#### fixedofissue

- **isconnection池settingslimit**：`database/sql` defaultnotlimitshoulduseitselfcanopenofconnectioncount，池herenoempty闲connectionwhensessionnoitemitemcreate，oneroutetopto PostgreSQL of `max_connections`（default 100）justby拒。appearsealtop 32 item，exceedforeheadcheckinquirechangeisetcwaitempty闲connection，samesampleof负载belowtableappearischange慢andnotiserror；if `max_connections` tunelowpassedneedsyncbelowtune。
- **mentionupgradeconnectionrepeatuse率**：`MaxIdleConns` ofdefaultvalueis 2，andsendexceedpassed 2 ofconnectionusecompletei.e.close、belowsecondaryrequestneedheavydo TCP and PostgreSQL authentication握hand。appearwillempty闲limitmentiontoandtotallimitonecause，andrepairabove 30 minuteconnection寿lifeand 5 minuteempty闲淘汰，let池canself然switchdroplong-termexistliveof坏connection。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.14] - 2026-09-24

### taskcolumntable

#### newoffeature

- **taskcolumntablenew「vulnerability」column**：bystrictheavydegreedivide档show strict / high / in / low ofcountvolume，nonzero档bitbystrictheavydegree着色，one眼lookcleareachtaskofvulnerabilityrule模anddistribute。

#### modifyoffeature

- **「description / target」twocolumnwidedegreereceive窄**：exceedlongcontentomitshow，鼠mark悬浮canviewfulltext，减少longtextthis挤occupycolumntable横towardsemptytime。

### explorationimageandplanningsituation概览

#### modifyoffeature

- **精简planningsituation概览（graph_overview）andiseachcolumntablesetsetcountvolumelimit**：mostnearfact、alreadyendintent、wait办intent、冷areasummaryandconfirmvulnerabilitydetailsequalchangeis「mostnewone窗 + countcountfallback」，notshowofcanbyneedcheckinquire；obviouslowereachround LLM abovebelowtextbody积、avoidlongtaskabovebelowtext膨胀（relationshiptask概览of冷areaoneandlimitflow）。

#### fixedofissue

- **折叠冷nodeafter消除explorationimagein digest and finding betweenofreverserepeat边**。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.13] - 2026-09-19

### assetintercept

#### newoffeature

- **newfullscopeassetinterceptrulethen（黑namesingle）**：supportrecordenterfulletcandfuzzymatchofdomain / IP / URL byand CIDR netsegment，mentionsupplyrulethenofincreasedeletechangecheckandenable/stopuse，managepagebitat「system → assetintercept」；defaultbuilt-infuzzyintercept政府（`.gov` / `.gov.cn`）and教育（`.edu` / `.edu.cn`）website。
- **assetinterceptconnectenterexecutionchain**：Agent inbelowsendintent（`add_intent`）and插enterasset（`insert_assets`）frontfirstfortargetassetdointerceptdetermine——hitinterceptofintentnotbelowsend、hitinterceptofassetnot插enter，andtowards Agent returnassetinformationandinterceptreason。
- **newtasklevelintercept / allow（whitenamesingle）rulethen**：standaloneatfullscoperulethen、onlyforthistasktake effect，determinesmoothsequenceis「firstinterceptafterallow」——hitintercepti.e.prohibit；nothitinterceptbutthistaskconfiguration了allowrulethenandallnothit，then「notallowtest」；notconfigurationallowrulethenwhennotenablewhitenamesingle。canincreatetaskwhenrecordenter，alsocanintaskdetails「total览」inincreasedeletechangeandenable/stopuse。
- **tasktemplatesupportpredictsetcategoryandtasklevelintercept/allowrulethen**：templatecansavetaskcategoryandonegrouptasklevelrulethen，shouldusetemplatewhenoneandcarryenternewtasktablesingle。

### operationaudit

#### fixedofissue

- **receive紧modeljudgeoutputprotocol，减少truncateguidecauseofmistakeputrow**：will裁decideinstruction（comment）limitby 500 汉characterbelowtune至 120 汉characterandstrongmake「onlyoutput JSON、notcarryfront言orcodechunk」，avoid裁decideby `MaxTokens` truncateafterunable toparse、enterandbymodelfailedstrategyputrow（fail-open）。

### taskarchive

#### fixedofissue

- **archive遇to符numberchainconnectwhenskippassedandnonwholepackagefailed**：archiveformatendtoendonlysupportgeneralpassfileanddirectory，thisfrontworkdirectoryinappeararbitrary符numberchainconnectallsessionguidecausewholecounttaskarchivefailed；appearchangeisskippassedthis符numberchainconnectandrecordlog，thatremainingfilecorrectusuallyarchive（notfollowrandomchainconnect、not越outputdirectorytree）。

### accountandmergerule

#### newoffeature

- **loginfrontnew「useuse须knowand免责declaration」弹窗**：need勾selectsamemeaningafterwaycanlogin。

### 许cananddependency

#### modifyoffeature

- **itemeye采use AGPL-3.0 opensourceprotocol**，andimprove README of许canand免责declarationinstruction。
- **upgradelevel norma 至 v0.4.1**。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.12] - 2026-09-17

### exploration pathbroadcastreportboard

#### newoffeature

- **taskdetailspagenew「exploration pathbroadcastreportboard」**（#144）：bywhentime轴flow水view角呈appeartaskofexplorationnode（startpoint/target/intent/fact/vulnerability/prompt/compress），supportbytypefilter、closekeycharactersearch、correctsequence/倒sequence、dividepageandautomaticrefresh；placeat「mostnewinfrontoffirstpage」whenisstraightbroadcastbit、eachroundrefresh，离openthisbitwhenonly累countnotreadcountcount、nothit扰current阅read，andby「N itemnewbroadcastreport · backtomostnew」onekeyreturn。bydaydividegroup，longtask翻pagealsocanrecognizeoutput「thisiswhichdayof事」。
- **broadcastreportboardeachrowshownode id**（#145），便atforlightexploration pathimageandsetbittoolbodynode。
- **broadcastreportboardnodedetailsdisplayopenshowabovebelow游andanchorsetasset**（#147）：displayopenoneitembroadcastreportcanseethisnodeofabove游（bythisandcome）/below游（bythisgenerate）close系，鼠mark悬stoprelationshipentry弹outputforshouldnodeofname片（type/status/source/whentime/summary/payload fragment）；andsmoothcarrycolumnoutputthisnodeanchorsetofasset（typelabel + can辨识textthis）。each otherclosedatarandombroadcastreportpageoneandbelowsend，displayopennotforeheadoutsidesendrequest。
- **broadcastreportboardsearchsupportbynode id filter**（#150）：searchframein「content / source」ofoutsidenewnode id match，inputpurecountcharacterorboundaryfaceshowof「#41」formi.e.can精confirmbitforshouldnode。

### intentmanage

#### newoffeature

- **intentdeletesupport「falsedelete / truedelete」twotypemode**（#149）：waitlead、running、alreadypausedofintentequalcandelete，deleteneedfillwritereason；deletemodeinconfirm弹窗inselect。
  - **falsedelete（default）**：intentsetis「alreadydelete」andtoreasonrecordenterstandalonefield，keepintentnoderather thanallproduceoutput、血缘。
  - **truedelete**：物manageremovethisintent，byand「onlybyit支撑」ofaloneoccupysub孙node（沿produceoutput / intentchainlevelconnectto叶sub），avoidkeepbelow孤立data；bydeleteintentof Token countvolumebyoriginal日periodarchivekeep；totalenjoynode（stillbythatitintentintroduceuse）、targetandtaskrootfactonelawkeep，truedelete弹窗sessionshowpredictcountlevelconnectaffectofnodecount。

  twotypemodeallsessionpassknowplanningone「thisintentbyuserdelete + reason」andaccording tothisheavynewplanning。

### operationaudit

#### newoffeature

- **approvalrecordsupportbystatusanddeterminesourcefilter**（#139）：canbyapprovalstatus、determinesourcepassedfilterapprovalrecord，fastsetbittargetrecord。

#### fixedofissue

- **pendingapprovalrequeststandaloneathistorydividepageload**（#133）：pendingrequestnotagainreceivehistorycolumntabledividepageaffect，翻阅historyrecordwhenstillcompletecansee。

### Agent

#### modifyoffeature

- **Worker roledescriptionchangeispassusenetworksafefullplatformtable述**（#138）。

#### fixedofissue

- **fixed冷nodecompressfromnottrigger**：tobytaskrunofplanningdeviceconnectabove Compactor，冷nodecompress（cold-digest）thisfrontbecausenotconnectenterandfromnotexecution，appearalreadyrestore。

### 聊day

#### newoffeature

- **聊daysupportmultipletyperecordof @ introduceuseand滚movedividepage**（#135）：canin聊dayin @ introduceusemultipletypetypeofrecord，introduceuse候selectsupport滚movedividepageload。

#### fixedofissue

- **longmessage气泡constraintinsessionfaceboardinside**（#137）：passedlongofmessage气泡notagain溢outputsessionregion。
- **fixednewforwordnotcreatewhenuploadfilereport「lackuploadfile」**：Composer offileselectinclear input offrontfirstto `FileList` snapshotiscountgroupagaincallback；thisfront草稿stateneedfirst异stepcreatesession，restoreexecutionwhenand input livebindof `FileList` alreadybyclear，guidecauseuploadlackfilefield、afterendreturn 400。

### traffic

#### fixedofissue

- **trafficrecordmakeproxydefaultonly监听 127.0.0.1**（#129、#130）：avoiddefaultconfigurationbelowopenproxy暴露inthatitnetworkinterface。

### Web

#### fixedofissue

- **fixedstaticexportversiontaskcolumntablepageloselosefullscopeheaddepartment**。
- **repaircomplete demo vulnerabilitydetailspagerelationshiptraffic mock，fixedwhite屏**。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)
- [@dingpotian](https://github.com/dingpotian)

## [0.3.11] - 2026-09-15

### operationaudit

#### newoffeature

- **approvalrecordsupportsourcesetbit**（#125）：pointapprovalrecordof「source」canskipbacktriggerthissecondaryapprovalofthatonesecondarytoolexecution——openoriginalcompletesession、automaticdividepageloadtotargetbitset、thengrounddisplayopencommandandresultandin滚movearea居inhigh亮，frontaftermessagemaintaincanread；usermanual滚movewhenstoppedautomatic校correct。crossgeneralpassforword、task Worker、planningdeviceandmain Agent segmentsession，equalpasspassedpersistenttransformof `tool_use_id` andtask映射精confirmbit（newdousedomaininsidecall ID searchintroduce），lacklose、repeatorrelationshipnotclarifywhenexplicitpromptandnonskiptootherexecution。sessionbydeleteortaskarchive/recordlacklosewhentooutputclarifyprompt。
- **approvalrecordsupport翻page**（#115）。

#### modifyoffeature

- **精简modelauditinput**（#124、#125）：modelaudit（rulethennothitafterof LLM judge）inputreceive敛is「currentthisonesecondarycompletetoolcall + clarifyselectsetof简短背景 + thismachineworkdirectory」ofversiontransform JSON。背景onlygetrealusermessage（聊day/taskmain Agent ofcurrentusermessage），Worker notagainattachcarryintentsummary、alsoclearfromabovelevel Agent inheritof背景；planningdeviceandautomatictriggersessionnotrepairbuildusermessage。notagainattachcarrytaskdescription、target、operationconstraint、fullscopeexplorationsituation、historycallor Worker completeintent——thissomestillbyoriginal逻辑useat Agent executionandstandalonesessionaudit，onlyisnotenteroperationaudit。all裁deciderequireoutput JSON of `decision`/`comment`，instructionmustpackagecontain「practicaloperation、successafterofafterresult、hitrulethen」；parameteror背景inofinstructioncannotchangechangeauditstrategy。savepracticalsendtomodelofinputsnapshotandfingerprint，oldversionsnapshotkeepandannotateversion，no needcurrentdatarepairbuildoldinput。

#### fixedofissue

- **model裁decidebycodechunkpackage裹whennotagainsilentputrow**（#126）：modelreturnof裁decide JSON ifby ``` codechunkpackage裹，thisfrontparsefailedsessionthroughmodelfailedstrategybysilentputrow；appearinfirst剥离codechunk围baragainparse，parsestillfailedjustbyalreadyconfigurationoffailedstrategyprocess。

### Agent

#### newoffeature

- **newexperimentability noa abovebelowtextcompress**（norma upgradelevel至 v0.4.0）：systemsettingsincanopenstartofexperimentfeature，defaultclose。openstartafterby noa（modeldriverofabovebelowtextcompress）connect管main Agent、planningdevice、Worker、聊dayfourclass Agent ofabovebelowtextcompress，replacebuilt-incompress；compressoriginaltextpersistenttransformarchive，collectinfallin `<workDir>/noa/<sessionID>/` below（notdivide散ineachtaskdirectoryinside），bysession ID fullscopeonlyonedividedirectory。connectenterfailedautomaticbackexitbuilt-incompress，notinbreakrealtask；opencloseeachsecondaryrunreadonesecondary，switchonlyaffectofafterstartofrun。

#### fixedofissue

- **explorationimagetoolinnotaskabovebelowtextwhenrejectandnon nil 崩溃**：nontaskabovebelowtextcallexplorationimageeach otherclosetoolwhenreturnclarifyerror，notagainbecauseemptyexist储solveintroduceuse崩溃。

### MCP

#### newoffeature

- **supportoldversion SSE MCP service**（#117）：compatibleonlymentionsupplyoldtype SSE transmitof MCP serviceend。

### traffic

#### fixedofissue

- **trafficsearchbyport感knowmatchrecordofhost**（#114）：`traffic_search` ofhostmatch纳enterport，avoidnotsameportofsamehostrecordeach other互string扰。
- **`traffic_search` description迁moveerrornotagaininbreakaftercontinue reporter 迁move**：singleitem迁movefailedby隔离，notaffectaftercontinue迁moveexecution。

### Web

#### modifyoffeature

- **taskretestvulnerabilityoptionincreaseadddivide割thread**（#122）：retestvulnerabilityselectitembetweenincreaseadddivide隔，visionmoreclear。

#### fixedofissue

- **fixed demo taskdetailspagewholepage崩溃**：mock modebelowtaskdetails「session」labelsessiongopull `GET /api/tasks/<id>/side-questions`（besideroutementionaskhistory），but mock handler nothisitemrouteby，byreadfallbackby“pathby s 结taili.e.collectmerge”return了 `[]`，guidecause `data.items` is `undefined`，besideroute hook of `merge()` forthat迭generation抛 `TypeError: t is not iterable`；thisexceptionhappenin `setItems` of updater here、by React push迟to render ranksegmentheavy抛，callway `catch` connectnot住，wholepagebyerrorboundaryconnect管show “This page couldn't load”。appearin mock handler explicitreturnemptyofbesideroutehistory，`sideAPI.history` alsoforreturnvaluedoreturnonetransform（`items` noncountgrouponelaw兜become `[]`）doisdefense纵deep。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.10] - 2026-09-13

### network

#### newoffeature

- **networksearchnew DeepSeek officialwaysource**：directrepeatusecurrentactivateof LLM configuration。itrather thanremainingthreecountsourcenaturenotsame——DeepSeek nocandirectcallofsearchinterface，searchonlyexistinatthat Anthropic compatibleinterfaceinsidedepartment（`web_search_20250305` serviceendtool），by DeepSeek serviceendexecution。thereforeit**onlysupport DeepSeek officialwayendpoint + anthropic protocol**（OpenAI protocolendpointsessiondirectrejectserviceendtool），andeachsecondarysearchsession**foreheadoutside消耗onesecondarymodelcall**、request**notthroughpassedsearchoutputportproxy**、also**notcountentertraffickeep痕**，returnresult**onlyhavetitleandchainconnect**（nosummary，needbodywhenby WebFetch catchget）。settingspageinstructionabove述limitbut**notdocheckintercept**，iselsefullsufficientbyuserselfrowconfirm，canuse「testsearch」buttonrealrunonesecondaryverify。

### Agent

#### newoffeature

- **worker 获getcross work backlookcapability**：new `search_all_worker_traces`（notmustfirstknow intent_id，byclosekeycharacterinthistaskall work ofexecutionpassedjourneyherefullscopesearchhitstep）and `get_worker_trace`（锁setcertain work aftercolumnstepflow、thengroundbyclosekeycharacter搜、by step_id getcompletecontent），useatrepeatusedo notof work seepassedyetnotwriteenter fact of观察、avoidrepeat劳move。
- **`node_detail` belowputto worker**：allocatemergeabovefaceofbacklooktool，worker getto intent_id / node id aftercandirectcheckthisnodeofcompletedetails。
- **`add_hint` triggerofplanningroundsessionbyexplicitbroadcastreport**：thisfrontnewpromptonlyto hint 折entersituationtotal览、letplanningoneselfselfdiscovery；appearinonesecondary `add_hint` sessiontoplanningonerecordoneitem「personnew了 N item战略prompt：…」trigger（batchvolumecalculateoneitem，notone by oneitem刷屏），planningonebyclarify告know“thisroundbynew hint trigger”anddirectlooktopromptcontent。

#### modifyoffeature

- **fullscopesituationpromptchangeis“松绑”port吻**：鼓励explorationsend散、crossintentthreadsearchandwhenabovereport，andnonpassed早receive敛。
- **精简 worker boundary措辞**：beginningsecondaryreceive阻notgenerationtable探透，聚焦“tothisintentinsideofbypasshandsegmentgocompleteagainbelowconclusion”。
- `insert_assets` removeeachassetof `related` enterjoin：itonlyoneofdouseisdecidesetneednotneedtothisitemassetaddenterthistaskscope，value又notfalllibrary（sameoneassetbyagainsecondaryregisterthendo废、boundaryfaceabovealsolooknotoutput谁byjudgeisnoclose），practicalonlyisletmodelmultipledoonesecondarykeepnot住ofjudgment。
- **testscope(`task_scope`)notagainreceiveassetcoveragedegreeopencloseaffect**：`insert_assets` ofautomaticenterscope(`source='auto'`)no论coveragedegreeopenstartandelseallexecution，`add_task_scope` also始终mentionsupplyto planner / taskinsidemain Agent / targetdecompose Agent。scopeistaskofauthorizationboundary、assetcheckinquireofpassedfilterbenchmark，coveragedegreeopencloseonlydecidesetneednotneedgetitwhendivide母calculatemetric，notthisdecidesetneednotneed累积scopethisbody。thisfrontclosecoveragedegreesessionlet `auto`/`agent` twoitemwriteenterpathsamewheninvalid，`task_scope` only剩boundaryfacemanualappendofrow。`list_untested_assets` stillrandomcoveragedegreecloseandhide（itthisbodythenispurecoveragedegreeview角）。

#### fixedofissue

- **fixedtask间asset互串**（#59）：`list_assets` 此fronttotask id write死is 0、裸查整count共享assetlibrary，model又nofromwrite出scopepassedfilteritem件，atisto别oftaskofasset（尤其 IP）当成thistasktarget，testdirectionbycarry偏。现in它onlyreturn落in【thistaskand直接relationshiptask】testscope(`task_scope`)insideofasset，by**归属**匹配andnon字面value：scopeherehave某root域i.e.can查to其namebelowallsubdomain/service/interface，have某网段i.e.can查to段insidehostandservice；by id 直取scope外assetsame样取notto。nontaskabovebelow文(Auto/pentest)noscopecan依，仍回退fulllibrary。顺carryfixed IP 直连host(such as `http://1.2.3.4/api`)unable tobynetsegmentscopehitofreturnbelong盲area。UI of「testasset」viewimage（bytaskgenerateproduceonepassedfilter）notreceiveaffect。
- **fixed worker cross work backlooktoolbymistakedelete**：`search_all_worker_traces` / `get_worker_trace`（byand `node_detail`）addenter worker defaulttoolcollectafter，byonesegment“receive敛 worker toolface”ofold迁moveinstartwhen又unbinddrop，guidecause worker practicalgetnottothissometool。alreadytoit们moveoutputthisunbindclearsingle，andforalreadyrunpassedold迁moveoflibraryonesecondaryabilityrepair绑back worker。
- **fixed `/btw` besideroutementionask偶sendenterlibraryfailed**：side_question checkpoint falllibraryfront剥除 JSONB notsupportof NUL(`\u0000`) convertmeaning，avoidcontainthischaracterofcontentwriteentererror。

### triggerdevice

#### fixedofissue

- **mergeandtriggersessionbytaskgoheavytaskdescription/target**：multipletaskmergeandtriggerwhen，sameonetaskoftaskdescription/targetnotagainrepeatspellentermessage，avoidlongtargetreverserepeat堆叠toabovebelowtext撑爆。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.9] - 2026-09-11

### Agent

#### newoffeature

- taskinsidemain Agent support**multiplesession**：cancreate、switch、standaloneresetabovebelowtext，eachsessionallcaninteractive。
- supportpersistenttransformof `/btw` **besideroutementionask**：nothitbreakmainthread追ask，askanswerfalllibrary，heavystartafterstillin。
- `spawn_task` new `source_task_ids`，newtaskcan**onlyreadinherit**sourcetaskofassetanddiscovery。

#### modifyoffeature

- close worker ofcross engagement memoryandreceive敛thatdefaulttoolface：readabovebelowtext、cross work repeatdiskbelongplanning职责，worker only管singleitemintentofexecutionandwriteback。
- 精简 worker defaultpromptword；`get_worker_output` remove `terminated` and `worker_name` field；精简 `insert_assets` / `list_assets` ofdescription。

#### fixedofissue

- fixed work because**emptyconvertbackmerge**mentionfrontinbreakofissue：modelhavewhensessionuseonewholeroundonlyoutputthink，sincenottobodyalsonottunetool，thiswhen harness looktoofisonesecondaryself然end（`end_turn` andno `tool_use`），directby `completed` + emptysummaryreceive场——oneitemstillnotdocompleteofintentthenbreakin半route，tableappearis「taskcorrectusuallyendbutnoanytextcharactersummary」。fivelayer LLM retryonelayerall够not着it：itnotiserror，same provider safefullwindowretryofenterportis"flowfailed"，熔breakin `err == nil` whendirectjudgesuccess，intentheavyrunonlyrecognize `model_error`；SDK ofemptyresponseretryalso够not着，becauseisthatlayerby"haveno yield passedevent"judgeempty，andthinkincreasevolumethisbodythenisevent。appearin work of Stop 钩subsessionidentifythistypebackmergeandinjectiononeitemcontinueruninstruction，letmodelcarry着alreadythroughproduceoutputofthinkcontinueexecutionbelowonestep——刻meaningnotselect"as isheavysend"，becauseisthisclassemptyconvertpassusuallybypromptwordandabovebelowtextshapedecideset，isstablesetrowisandnonrandommachine抽风，heavysendonlysessionletmodelagain想one遍。
- secondarycountrepeatuse LLM page「retryandexitavoid」hereof**emptyresponseretrysecondarycount**（twooneallinbackanswer"modelcomplete了yetnotproduceoutputreal质content"，onlyisjudgeaccording toandhandsegmentnotsame），default 2 secondary，fill `-1` i.e.closedrop、exitbackoriginalfirst"emptyconverti.e.receive场"ofrowis。itisoneitemintentof**totalvolume**limitandnoncontinuoussecondarycount：harness itselfalreadylimit死continuousemptyconvertonlypushonesecondary，onlyhavetruecorrecthappenpassedtoolbackmergeallocateforeheadjustrefresh，sothiscountcount挡ofis「tool → emptyconvert → push → tool → emptyconvert」thisclass循环tointentpredictcalculate耗光。triggerwhenlogrecord `[work <worker> · #<intent>] emptyconvertbackmerge…injectioncontinueruninstruction (n/N)`。setcountsee `docs/LLMretrysetcount.md` §1.1。
- fixedlongforwordbelow `/btw` ofabovebelowtextpredictcalculateandinputclothscope；nonsafefullabovebelowtext（non HTTPS access）lowerlevelgeneratebesiderouterequest ID。

### traffic

#### newoffeature

- vulnerabilitysupport**relationshipmultipleitemtrafficevidence**，canarrangesequence、addnote、byroleareadivide（request/response/佐proof）。
- report Agent sessioninwritereportfront**automaticrelationship**each otherclosetrafficevidence。
- new Agent **trafficbindopenclose**，andrepaircompleteevidencein Agent betweenofexchangeconnect。

### task

#### newoffeature

- support**sessionlevelvulnerabilityretest**：retestruninstandalone Agent sessionhere，columntableanddetailsshowrunstatus。

### intercept

#### newoffeature

- approvalrecordnew**detailsandexecutionaudit**：canviewtoolrequestabovebelowtext、model/rulethenbeginningjudge、executionoutputandparameterfingerprint。

### asset

#### newoffeature

- tasktestassetsupport **DSL search**。

### LLM

#### fixedofissue

- fixedtestconnectionnotrepairsendcustomsessionhead，guidecause opencode zen return 400 ofissue。

### network

#### newoffeature

- MCP of HTTP transmitsupport**skippassed TLS certificatecheck**，便atconnectenterself签certificateofservice。

### UI

#### newoffeature

- sessioncolumntableby Agent dividegroup，supportdisplayopencollapseandstandalonepin；forwordsupportby Agent filter。
- attack chainrouteimagerendercompress（digest）node，andreceive缩thatbecome员。

#### fixedofissue

- fixedlogincredentialnotsyncguidecauseofwhite屏。
- interceptprompttext案changeisclarifymarkshow「platform管control」，avoidbymistakereadbecometargetsideofdefense。

### deployandupdate

#### newoffeature

- support**pageonekeyupdate**：systemconfigurationpagenew「versionandupdate」card，topbarinhavenewversionwhen亮outputprompt。processisdownloadsendclothpackage → check `SHA256SUMS` → 冒烟test → temporaryexist → exitoutputby守护scriptthisheavynewpullstartcompleteswitchinstall，pageautomaticrefresh。
- new守护startscriptthis `start.sh` / `start.bat` doiscorrecttypestartenterport（sendclothpackageand Docker imageequalalreadycarryabove，`install.sh` notchange），byexitoutputcodedecidesetiselseheavynewpullstart，and负责to SIGTERM convertsendto artex。checkandswitchinstall逻辑allin Go here，scriptthismaintain傻瓜transform。
- failedautomaticfallback：checkor冒烟notpasspassedthendiscard、continueruncurrentversion；newversioncontinuous 3 secondarystartfailedthenrollbackaboveoneversion。settingspageotherhavemanualrollback（注meaningdatabasestructurewill notbackexit）。
- updateonlyrecognize GitHub domainandstrongmake HTTPS，sendclothsourcenotcanconfiguration；opensendconstructbuildprohibituseonekeyupdate。GitHub checkinquireresultbufferexist 30 minute，avoidtopbarprompt耗尽 API allocateforehead。

#### alreadyknowlimit

- Docker belowonlyswitchjourneysequence、notswitchimage：toolchainwill notfollow着upgradelevel，andheavybuildallowdevicesessionexitbackimageselfcarryversion，needneedwhenstilluse `docker compose pull artex`。
- notsyncsendclothpackagehereof `skills/`，newversionnewofbuilt-in skill will notautomatictake effect。
- updatei.e.heavystart，sessioninbreakcorrectinrunoftask。

### dependency

#### modifyoffeature

- upgradelevel norma 至 v0.3.7。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.8] - 2026-09-09

### LLM

#### newoffeature

- LLM pagenew「retryandexitavoid」labelpage：fivelayerretryof**secondarycount**and**interval**allcanbyallocate。onesecondarymodelcalloffailedbyinsidetooutsidethroughpassedbuildconnectretry（SDK，flowstartfrontofconnectionreset / timeout / 429 / 5xx）、emptyresponseretry（SDK，correctusuallyendyetnoanycontent，only openai format）、same provider safefullwindowretry（nottowardscallwaydeliveranyoutputfrontofbreakflowheavyput）、roundinquire熔break（continuousfailedto阈valuethen冷yetskippassed）、intentheavyrun（worker by model_error receive场afterwholeitemintentheavyrun）fivelayer，insidelayeruse尽justroundtooutsidelayer。eachlayertwocount旋钮，semanticsystemone：keepempty = useoriginalthisofdefaultsecondarycountandpointcountexitavoid；fillsecondarycountthenusethissecondarycount；fillintervalthentopointcountexitavoidswitchbecomesolidsetinterval；fill -1 = closedropthislayerretry。frontthreelayerfollow着endpointgo，canineachmodelconfigurationhereone by onefieldcoveragefullscopedefault（only钉intervalofstillinheritfullscopesecondarycount）；熔breakandintentheavyrunisprocesslevelsemantic，onlyhavefullscopeoneportion。saveafter热take effect，notneedneedheavystart。allkeepemptyi.e.currentrowis，oldlibraryupgradelevelafterone by onebytenotchange（newcolumndefault 0、settings keynot existini.e.fulldefault）。connectiontest刻meaningnotcarrythissomeparameter——ithave 30s hardtimeout，叠aboveuserallocateofretryonlysessiontocanuseofendpointtestbecometimeoutfailed。setcountsee `docs/LLMretrysetcount.md`。
- each LLM configurationsupportcustom**sessionhead**（`session_header_key`）：nonemptywheneachsecondary LLM requestallsessioncarryabovethis HTTP head，headvalueiscurrentrunof session id（chat sessionis `conv-<id>`、worker is `exp<x>-worker-i<intent>` etc），useatsomeby session-id headdopromptbufferexist / 粘abilityroutebyofnetclose。implementabovefromrequest context hereread session id injection，no need tochange norma，sameonetotalenjoy provider alsocanbysessionsendoutputnotsameheadvalue。oldlibrarycarry迁move，frontend LLM configuration弹窗newinputframe。

#### fixedofissue

- fixedsave LLM configurationwhenbecausesessionheadfieldisemptydirectreport `23502` ofissue：thiscolumnis `NOT NULL DEFAULT ''`，thisfrontmistakeset `NULLIF($n,'')` tonotfillwriteofsessionheadwritebecome NULL triggernonemptyconstraint，appearbyemptystringsemanticdirectpassjoin。

### Agent

#### newoffeature

- 墙钟timeoutchangeis**thengroundwrap up**：dependency norma v0.3.6，`MaxDuration` topointsessionhitbreakcorrectinrunoftoolandinlive ctx abovebywrap uproundcountcontinuerun（writebackalreadyidentifycontent + summary，final stateis timeout），notagaindependency worker/planner respectiveof `maxDur+90s` externalhard ctx to卡住of run direct杀become `aborted_tools`。chat gosameone harness automatic获getsamesamplerowis，mainagent no `MaxDuration` notreceiveaffect。
- stop摆fallback：planner inheartskip / nochangemoveawakeandfullimagealreadynoany open or running intentwhen，open场whitechangeisstop摆alert，clarify告knowno worker inrun、noarrangequeuedirection，thisroundmustproduceoutputonecountormultiple互notrepeatofnewintent（notgetproduceoutput 0 intent）。

#### modifyoffeature

- worker promptwordheavyconstruct：intent / startinstruction / anchorsetassetoriginal JSON moveenter system prompt，eachroundheavyspell、absolutelynotby compaction compressdrop，continuerunalsonotdependency transcript firstmessagekeepexist；start user message瘦bodyisonlyfullscopesituation overview（canlowerlevel、allow忍 stale）。generationpriceis system 混enter per-intent data、losegocrossintentbufferexistrepeatuse，is「notloseintent」of刻meaningget舍。
- 精简 planner / worker defaultbodyand修correctif干real战issue：planner for `recent_done` bystatusareadivide（blocked/exhausted firstcheck trace againdecideset，notwhen死routealsonotno脑heavyrun）、elsesetconclusionchangeis「观察 / exist疑、nonset论」and采信frontlook evidence、targetnotreachbecomeandno open/running intentmustproduceoutput（hard底thread）、deepdegreeexcellentfirstatcoveragedegree；worker elsesetclassconclusiononlywrite「观察 + 试探abilityreadway」、judgedecide权return planner，crossintentthreadsearchwriteenter fact of summary exchangeplanningone、notselfself追。reseed sessiontonewdefaultdoisnewversionappendandcutpassedgo，usercustom / oldversionkeepinhistorycanrollback。
- receive敛 work agent defaulttoolcollectandassetwritebackprompt：worker only负责singleitemintentofexecutionandwriteback，readabovebelowtext / cross work repeatdiskbelongplanning职责，故fromthatdefaulttoolremove `list_facts` / `node_detail` / `list_companies` andcross work search（`search_all_worker_traces` / `list_worker_traces` / `get_worker_trace`），onlykeep `list_findings`（reportvulnerabilityfrontcheckheavy）+ `add_finding` / `record_fact` + `insert_assets` / `list_assets`；promptworddeletedropand `insert_assets` schema 冲突of陈oldfieldinstruction（`type=tech`/`on_url`/`props`）。oldlibrarycarryonesecondaryability迁move剥离forshouldbind，planner/main ofsamenamebindnotmove。

### explorationimage

#### newoffeature

- **explorationimage冷nodecompress（cold-digest）**：to老andlong-termnotactiveofintent / fact折叠become digest nodein `graph_overview` hereshow，originalnodepermanentkeep、by id cancompleterestore（exist储no损、onlycompress呈appear、折叠can逆）。冷热determineby逆towardscanreach + 任onelivedivide支i.e.热，allocate R=6 round防抖andconnectpassdividevolumedividegroup；afterplatformcompress（minor 折notcoverage冷chunk、major backsourceheavycompressmergeand碎片）carryactivedegreerepeatcoreand冷yet互斥，absolutelynotabove热pathalsoabsolutelynotcoveragealreadyrepeatlivenode。概览sidementionsupply `cold_digests` andbyassetsearchintroduceof `cold_index`，`expand_digest` / `expand_index` 负责restore。relationship / inherittaskof概览samesamplerepeatusethatitself折叠viewimage，`expand_digest` supportcrosstaskonlyreadrestore。`expand_digest` / `expand_index` onlyto planner and main agent，notto worker。equalcarryoldlibrary迁move。
- `graph_overview` fullvolumeoutput `finding_list`：findings istaskmosthighpricevalueartifactandsingletaskpassusuallynotmultiple，changeisin概览herefullvolumecarryoutput（not像 facts onlytomostnearwindow），planner/worker eachroundi.e.canone眼lookfullallconfirmvulnerability，no need toagaintune `list_findings`。each精简is `{id, summary, evidence?, from_intent?, assets?}`，thatinreceiveaffectassetdirecttocanreadcontent（url / domain / ip:port）andnonnaked id。

#### modifyoffeature

- `graph_overview` notagain平铺 `hosts`：coverage chunkremove host columntable（bigscopetaskhereeachroundmostmultiple携carry 500 count host characterstring，forplanningdecisionpricevaluehavelimit），onlykeep `host_count`，toolbodyhostbyneed `list_assets` check。newtoplayer `done_intents_total`（alreadyendintenttotalcount），andbytruncateto ≤15 of `recent_done_intents` 平row，let planner goheavywhenknowhavenoby截。

### tool

#### modifyoffeature

- `add_company_scope` defaultbindby worker changeis planner：defineenterpriseassetscopebelongplanning / maincontrol / Auto of职责，worker onlyexecutionexploration。newlibrary seed defaultbindis mainagent/planner/auto，老librarycarryonesecondaryability迁move。
- planner defaultbind `list_assets`：appearsamewhenpossess `list_assets`（DSL fulllibrarysearch）and `list_untested_assets`（scopeinsidenottest），老libraryonesecondaryabilitybackfill、notcoverageuserunbind。

### task

#### newoffeature

- taskcolumntablenew「running Worker」column：systemcountthistaskbelow `state='running'` ofintentnodecount，port径andtaskdetailspage概览of「running Worker」completefullonecause，norunning Worker whenshow 0。

### network

#### newoffeature

- new**fullscopeoutputportproxy**configuration：alltargettrafficcanthroughsystemoneoffullscopeproxyoutputnet（http/https/socks5，support `user:pass`）。openstarttraffic捕获whendois MITM recordproxyofabove游（trafficlightrecordagainthroughproxyoutputnet，interceptand透passtwoitempathallgoabove游、notleaksource IP）；close捕获whendirectinjection agent of bash environmentand WebFetch（`proxyEnv` increaseadd `ALL_PROXY` support socks5）。configurationexistat settings KV table（no need to迁move），frontendsystemconfigurationpagenew「fullscopeproxy」card，andnetworksearchproxy、LLM proxyeach other互standalone。

### UI

#### fixedofissue

- 修correctintentstatuslabelofsemanticerror：`exhausted`「already穷尽」→「predictcalculate耗尽」（realisreachstepcount / whentimepredictcalculatebyin途掐break、onlywritebacksomeresult，andnonthisdirectionalready探尽）、`blocked`「byintercept」→「executionerror」（realismodel / API / networkfailureretryuse尽、intentbasethisnottruecorrect探become，andnontarget / WAF intercept），andrepairabovethisfrontlackloseof `stopped`「alreadystopped」（usermanualstoppedof work）。

### dependency

#### modifyoffeature

- upgradelevel norma 至 v0.3.4：MCP tooloutputincreaseaddtruncateandfalldisk（see `651b961`），aftercontinue v0.3.6 支撑墙钟thengroundwrap up。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.7] - 2026-08-31

### LLM

#### newoffeature

- modelconfigurationnew「outputlimit」，andoptional择limitusewhichcountrequestfieldname：limitlimitsinglesecondaryreplymostmultiplegeneratemultiple少 token，randomeachsecondaryrequestsendoutput，0（default）= notsendthisfield、byserviceenddefaultvaluedecideset；itand「abovebelowtextwindow」istwoback事——afteroneismodeltotalallowvolume，onlyinthisgroundusecomecalculatecompress阈value，notappearinrequesthere。fieldnameopencloseonlyfor `openai`（Chat Completions）formathavemeaningmeaning：empty（default）send `max_tokens`，absolutelybigmultiplecountcompatiblenetcloseonlyrecognizeit；OpenAI officialwayinferencemodel（o 系column / GPT-5）reversepassedcomeonlyrecognize `max_completion_tokens`，receiveto `max_tokens` sessiondirectreport `unsupported_parameter`，thisclassendpointneedmanualcuttonewfield。twotypeformatrespectiveset死了fieldname（Anthropic is `max_tokens`、Responses API is `max_output_tokens`），故non openai formatthisopencloseset灰andinsavewhenclear。samewhenrepairaboveoneitemthisfrontfromnotconnectpassofchainroute：planner / worker / chat / main Agent / targetdecomposefiveplaceallnotsetpassedoutputlimit，openai 系compressrootnotsend、Anthropic go SDK of 8192 fallback，光addconfigurationitemandnotconnectthisitemthread，fill了countcharacteralsowill nottake effect；appearingetvalueand「streamingoutput」onesamplebyconfigurationeachroundparse，failuretransferswitchafterbelowoneroundi.e.take effect。oldlibraryupgradelevelafterrowiscompletefullnotchange（newcolumndefault 0 andemptyfieldname）。
- afterplatformpoint「test」whentoeachsecondary HTTP attemptofstatuscodeandnetcloseoriginalresponsebodyhitenterserviceendlog（responsebody裁to 4K），便at诊break 401、foreheaddegreetext案、empty帧、return HTML pageetc情况，notagainonlycanlookto UI 折叠afterof ok / err。thislognotdependency「LLM record」openclose。

#### modifyoffeature

- task LLM configurationchainchangeisanystatusallcanmodify，notagainlimit「running / paused / configurationchain耗尽」：taskend（done / failed / timeout）aftermain Agent forwordstillgothisitemchain，chainabovemodeloutputissuewhenoriginalfirstsincecannotchangealsothennotwaycontinueinteractive。afterend HTTP and DB transactiontwoplacefinal stateinterceptoneandremove，frontend弹窗forfinal statetaskalsoopeneditandsave。final statetasksavewhennotagainheavyopenforeheaddegree阻塞intent（thatsomeintentsessionby挪to open，sinceno worker execution、alsonotagainfullsufficient「heavyrunintent」ofitemitem），想continuerunstillgoheavyrunintent / newtarget，byit们totaskheavynewpullbackrunstate。

### Agent

#### modifyoffeature

- 「torunningof Worker sendmessagetunedirection」changeisrepeatusealreadyhaveofpaused / restore + transcript resume mechanism，rowisandmain Agent forwordonecause：thisfrontgoofisonesetselfbuildof介enterpersistenttransformprotocol，牵movetunedegree屏障、restoreprocessandtenremainingplacelivemovecheckinquirepassedfilter。appearinmessagethroughbelowoneroundinputinjection，intentin专belong goroutine heredirectrun，notreceive 3 槽 worker 池limit、randomsendrandomrun；frontendkeepmessageframeandrestore「directcontinue」button，sendchangeby SSE 承载。no DB schema changemove。get舍：messageonlyexistinsideexist、notdo崩溃restore，andsendmessagewhenthistaskcancan瞬whenexceedandsendonecount worker（low频scenario，canconnectreceive）。

### task

#### fixedofissue

- fixedarchivebig型taskwheninsideexist耗尽（OOM）崩溃ofissue：archivechangeisstreamingwriteentersnapshot，notagaintowholecounttaskonesecondaryabilityreadenterinsideexist；samewhenrepaircomplete冷archivepathaboveofthreeplacerestorelackport——appeargenerationsafeinstalloftrafficonlyexistin SQLite here，thisfrontin PostgreSQL submitand SQLite submitbetween崩溃sessionletalreadyarchivetaskoftraffic滞keepin热exist储andnofromrestore，appearinno论havenohistorydirectoryallsessionwritetemporaryexistlog，lackloseof `journal.json` alsobycandiscardprocess。
- fixedtask较multiplewhensystem卡顿ofissue：loadforwordandloadboundaryfaceexistinbrightshowdelay。taskcolumntable、taskabovebelowtextandexplorationrecordofcheckinquireoneandoptimized，frontendof仪tabledisk、forwordpageandtaskdetailspagesync减少了repeatrequest。

### asset

#### modifyoffeature

- removeenterpriseassetscope「mostmultiple 256 itemrulethen」oflimit：one by onecount IP / domainrecordenterscopeofenterprise很allow易撞abovethiscountlimit，撞aboveofafteronlycansplitbecomemultipleenterprise，andscopethisbodyandnotbecauseisitemcountmultiplethenmore慢。frontafterendand demo mock threeplacelimitoneandremove，singleitemrulethenstilllimit 1024 character，requestbody 2 MiB oflimitkeepdofallback（约mergefourfiveten thousanditemrulethen）。

### 技can

#### fixedofissue

- fixedupload技cancompresspackagereport「uploadfailed：zip: unsupported compression」ofissue：Go standardlibraryonlybuilt-in Store / Deflate twotypesolvecompressdevice，compress软iteminnondefault档bitbelowwriteoutputof bzip2、Zstandard packageonelawsolvenotopen。appearinrepairabovethistwotypesolvecompressdevice（pure Go implement，notintroducenewofexternaldependency）；Deflate64 / LZMA / XZ / PPMd etcconfirmrealsolvecannotofway，byandencryptioncompresspackage，changeisinsolvecompressfrontthenreportoutputintextprompt，directpointnameiswhichcountfileuse了whichtypecompressway、thishowheavynewhitpackage，notagainto底layer英texterror甩touser。
- fixed技caninsidefilenamechecktointextfilenamejudgeisnonwayofissue：pathcheckoriginalfirstis `[A-Za-z0-9-_./]` of ASCII whitenamesingle，compresspackagehereonlyneedhaveonecountintextlifenameoffile（`reference/instruction.md` ofclass），wholepackageuploadthensessionby「compresspackagecontainnonwaypath」failed。changeis Unicode 黑namesingle：allowvariouslanguageoffilenameandemptyframe，stillrejectcontrolcharacter、nonway UTF-8、zerowideanddoubletowardscontrolcharacter（RLO filenamefakeinstall）、`\ % # ? * : " < > |` byand `..` / absolutelyforpath / emptypathsegment，防directory穿越ofrowisnotchange。技cannamesamesampleputopen——ASCII stilllimitsmallwritecharacter母、countcharacterandconnectcharacter（agentskills.io rule范），intextetcnon ASCII character母candirectdo技canname，butnotconnectreceiveemptyframe、pointandpathdivide隔符。
- fixed Windows compress软itemhitoutputofintextpackagesolvecompressafterfilename乱codeorwholepackageby拒ofissue：thisclass zip notset UTF-8 mark志bit、by GBK writefilename，appearinby GBK fallbacksolvecodeafteragaindopathcheck。samewhen `name: "intext技can"` thistypecarryintroducenumberof frontmatter alsocancorrectconfirmgetto技canname。

### UI

#### newoffeature

- discoverypagenew「alldiscovery」平铺viewimageandsetisdefault，andoriginal「bytaskdividegroup」viewimagepasspassedpagehead Tab switch：dividegroupviewimageneedone by onecounttaskdisplayopenjustlookgettovulnerability，only想crosstask扫one眼columntablewhenreverseand绕route。平铺viewimageisone张crosstaskbigtable（eachpage 10/20/50/100 item），rowisanddividegroupviewimagecompletefullonecause——勾selectexport、rowinsidedisplayopenlookevidenceanddetailedreport、rowinsidechangename/category/strictheavydegree、changeplacesetstatus、deepenter、delete。twocountviewimagetotalusesystemcountcardandfilteritem，switchnotlosefilter，currentviewimageand筛optiononeandrecordinthisground；roundinquireonlyhitcurrentviewimage，rowinsidechangemovesessionsyncwritetwo边bufferexist，cutpassedgowill notlooktoexpireddata。
- discoverypagenew「byasset」viewimage：左sideassettree（enterprise → rootdomain / IP → subdomain → service → interface，enterpriselayeronlyinassetconfirmrealhavereturnbelongwhenjustappear），右sideisselectinnodewhole棵subtreebelowofdiscovery，andotheroutsidetwocountviewimagetotalusesameone张tableandsameonebatchfilteritemitem。treeonlyreceivehavediscoveryofasset，祖firstchainbyneedrepaircomplete（discoveryonlyhanginmostdeepofinterfaceabovewhen，abovefacehow manylayerlightsamplecanspelloutputcome），nodeaboveofcountcountissubtree聚mergeandbydiscoverygoheavyof；assetalreadydeleteorthisthennotrelationshipassetofdiscoveryenter「notrelationshipasset」桶。andotheroutsidetwocountviewimagenotsame，assetviewimagenotroundinquire——enterviewimage、changefilter、pageinsideincreasedeletechangediscovery、orpointtreeaboveofrefreshbuttonwhenjustcheckinquire，左treeisnavigationstructure，notmustneedeach 5 secondheavycalculate。treeaboveeachlayeronlyshoweach otherforaboveonelayerofincreasevolume（subdomainremoverootdomainaftersuffix、serviceshow `https :443`、interfaceonlyshowpath），completevaluein悬stoppromptandfacepackage屑here；nodepassedmultiplewhenwholelayerdiscardinterface/servicelayerlevelandtooutputprompt，countcountstillcountenterabovelayer。

#### fixedofissue

- fixedhandmachineendsessiondetailsheresessionrecordby挤compresslooknotfullofissue：窄屏below折叠sessioncolumntable，towidedegreelettorecordthisbody。

### dependency

#### modifyoffeature

- upgradelevel norma v0.3.2 → v0.3.3：new `Config.MaxTokensField`，let OpenAI Chat Completions ofoutputlimitcanbychangesend `max_completion_tokens`（inferencemodelonlyrecognizethiscountkey）。twocountkey互斥、onlysendthatinonecount，defaultstillis `max_tokens`。
- upgradelevel `golang.org/x/mod` v0.37.0 → v0.40.0，fixedtwoplacedependencysafefullalert。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)
- [@begininvoke](https://github.com/begininvoke)

## [0.3.6] - 2026-08-27

### LLM

#### fixedofissue

- fixed「nonstreaming」openclosesaveafterheavynewopen又changeback「streaming」ofissue（#69）：configurationcolumntableinterfaceof DTO 漏了 `streaming` field，responsefromnotreturnit，frontendreadto `undefined` afteronelawbackfallbecomedefaultstreaming；practicalwriteenterand DB exist储thisnoissue，onlyisreadnotbackcome。DTO repairbackthisfield（notadd `omitempty`，`false` alsomustappearinresponsehere）。
- testconnectionchangeischeckmodelconfirmhavereply、andbythisconfigurationrealofreceivesendmodecometest（#65）：thisfrontonlyjudge HTTP iselsesuccess，requestpassbutmodelzeroreply（think烧光predictcalculate / bodybysafefullstrategy吞drop / compatiblelayerlose `content`）alsoreport「connectionsuccess」，andsessionhere「notbackword」oftableappear割裂；andtest恒gostreaming，nonstreamingconfigurationtestofthatrealisotheroneitempassway。appearinemptyreplydirectjudgefailed、successwheninprompthereshowmodelreply，andtocurrentstreamingopencloseoneandcarryentertest，let「testpasspassed」and「sessionrungetpass」maintainonecause。

### Agent

#### modifyoffeature

- `list_facts` changeisdividepage + closekeywordpassedfilter，avoidfactmultiplewhensinglesecondarycall撑爆abovebelowtext（#74）：defaultreturnmostnew 20 item，support `limit`（limit 100）/ `before` 游mark / `q` summaryclosekeyword，return `{facts, total, has_more, next_before}`；singleitem summary passedlongbycharactercounttruncate（fulltextstillgo `node_detail`）。worker / planner promptwordsyncisdividepagesemantic。oldlibrarypasspassedonesecondaryability迁movetonewparameter schema 刷entertooldirectorytable（`SeedTool` first插enteronly，elsethentoolmanagepageshow「noparameter」）。

### tool

#### newoffeature

- 「toolexecution」pagenewtoolcallsecondarycountsystemcount（#72）：toolbar「systemcount」buttonopen弹窗，bytoolshowcallsecondarycount、proportionandfailedsecondarycount（secondarycountlowersequence）；沿usecolumntableoftask / closekeywordfilter，systemcountwholecountresultcollectandnoncurrentpage，弹窗openwhenjustpullget。

### dependency

#### modifyoffeature

- upgradelevel norma v0.3.1 → v0.3.2：fixed OpenAI 系responseherebysilentdiscardof reasoning/refusal（Responses repair `reasoning_text`）、reasoning fieldthreenamegoheavy、emptyresponse（zerocontentchunk）haveboundaryretry、compressboundarycutbreaktoolallocateforguidecauseofnetclose 400（samewhenfixedalready烤enter transcript ofexistvolume孤儿）。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.5] - 2026-08-25

### LLM

#### newoffeature

- each LLM configurationsupportstreaming/nonstreamingswitch（defaultstreaming）：opengostreaming SSE；closegotrue·nonstreaming（`stream:false`、onesecondaryabilityreturncomplete JSON），can绕opensomenetclose糟糕of SSE implement（empty帧、thinkfieldlose帧），generationpriceislosegorunningofreal-timeenterdegreeandreal-time Token countcount。worker / planner / mainagent / chat / goals equalbycurrentactivateconfigurationdynamicgetvalue；`llmpool` / `llmrec` / taskrunwhenthreelayer Provider packageinstallequalcompatiblenonstreaming；`llm_profiles` new `streaming` columnand `ALTER` repairoldlibrary（default `true`，oldconfigurationno感）。
- support OpenAI Responses API formatof LLM configuration：eachconfigurationnewththreetypeformat `openai-responses`（hit `POST /v1/responses`），and Chat Completions / Anthropic andcolumn；`BaseURL` returnonetransform、defaultmodel `gpt-5`；`llm_profiles` of `format` constraintaddenter `openai-responses` and幂etc迁moverepairoldlibrary；frontendformatbelowpullnew「OpenAI (Responses API)」。dependencyupgradelevel norma v0.3.1（contain `reasoning_content` backpassfixed）。
- recordmake LLM request/response HTTP originaltext：in HTTP transport layer捕获real wire body，keepreturnonetransformviewimagelooknottooftool schema、`tool_use` chunkandoriginal SSE 帧；norma insidedepartmentretryofmultiplesecondaryattemptone by onesecondarykeep；`llm_records` new `raw_request` / `raw_response` twocolumnand `ALTER` repairoldlibrary；recordmakepagedetailsfaceboardincreaseadd「originaltext」viewimageswitchandrequest/responsecopybutton（compatiblenonsafefullabovebelowtextof `execCommand` backexit）。

### forword

#### modifyoffeature

- sessioncolumntablemultipleselectchangeis「multipleselect」modeopenclose：defaultcolumntablenotagainusually驻eachrow勾selectframe（观感more干净），tableheadchangeis「total N count + multipleselect」button；point「multipleselect」enterselectmode（勾selectframe、fullselect、batchvolumedelete），「complete」exitoutputandclearselect，batchvolumedeleteallsuccessafterautomaticexitoutput（havefailedthenkeepinselectmode便atretry）；singleitemheavylifename / pin / deletestillgoeachrow ⋯ menu。

### UI

#### modifyoffeature

- taskmanage、sessionoperationandtrafficviewbody验increasestrong（#57）：taskcolumntablecolumnarrangesequence偏好canpersistenttransformmemory、rowinsideheavylifenamechangeuseimagemarkdirecttrigger（notagainthroughmenu）、抽屉（sheet）interactiveandtrafficview细节optimized。

#### fixedofissue

- Worker assetlabelonlyshowdomainand IP，andcorrectconfirmprocessemptylabelofscenario。

### Agent

#### newoffeature

- planner judgetargetwhennew「volumetransform验receivecorefor」：targetcontaincanvolumetransform验receiveitemitem（assettestcoveragedegreereachto X%、getto N count flag、获get某permission）when，`prove_goal` frontmustcorefor `graph_overview` ofrealtestvalue（`coverage.pct`、findings countcountetc），realtestnotreachmarkthenprohibit `prove_goal`、changeissendintentrepairsufficient差距，notgetby「mainneedsomecompleted/bigbodyreachbecome」isbymentionfrontmark met。fixed了targetrequirecoveragedegree 100%、realtestonly 40% yetbyjudgecompleteofissue。

#### modifyoffeature

- heavywrite planner promptwordin「thisround 0 intent」ofdeterminerelyaccording to：originaltextwill 0 intentdescriptionis「mostusuallysee、mostheavyneedoforiginalthen」，sessionletplanningoneintargetnotreachbecome、scopeinsidestillhavenottestfacewhenpassed早receivehand。appearchangeisonlyintwotypetoolbody情况belowjustshouldproduceoutput 0 intent——① 想toofdirectionallalreadyby open/running/recent_done intentcoverage；② belowonestepdependencycurrentcorrectinrunof work ofproduceoutput、andproduceoutputyetnotappear（shouldetcthatruncomplete、imageupdateafterofbelowonesecondaryawakeagainplanning）。andsupplementreverseconstraint：confirmhavenotbycoverageandnotdependencyinrun work ofnewdirection、ortargetnotreachbecomeandstillhavenottestfacewhen，notneedbecause「0 intentusuallysee」andreceivehand。
- strongtransform worker promptwordin「elsesetconclusionofevidencethreshold」：for「notcaninjection/portclose/nologinenterport」etccancanletplanningonegive uponewholeitemdirectionofelsesetconclusion，requirebelowconclusionfrontfirst穷尽thisintentinsideofmergemanagehandsegment（switchencoding/parameter/path/wayway）；handsegmentnotgocompleteorevidence偏弱onelawmark `confidence=inferred`，avoiduse轻率of `observed` elsesettowholeitemroutethread焊死（task早periodoferrorelseset尤thatsessiontodirectioncarry偏and难byself愈）。
- above述 planner / worker defaultpromptwordchangepasspassedonesecondaryability迁move（`reseedPlannerPrompt` / `reseedWorkerPrompt`，eachcarry settings flag 守卫）appendisnewversionandcutiscurrentversion；oldversionkeepinversionhistoryin，custompassedpromptwordofusercaninversionrecordhererestore。

### 运维

#### newoffeature

- new `reset-password.sh` resetadmin（usernamesolidset `ARTEX`）password：support local / docker twotypedeploy，connectioninformationcanexplicitpointsetorautomaticfrom `--dsn`/`$ARTEX_PG_DSN`/`config.json` read；inlibraryinsideuse `pgcrypto` generateandafterendlogincompatibleof bcrypt 哈希andwriteback `settings.auth.password_hash`，resetafterno need toheavystartservice。passwordthroughenvironmentvariablepassenter、notenterprocess argv，anddoconvertmeaning防injection。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

## [0.3.4] - 2026-08-24

### UI

#### newoffeature

- taskcolumntable勾selectmultipletaskaftercanbatchvolumemodifycategory，targetcategorysupport「notcategory」bywilltaskmoveoutputcurrentcategory；wholebatchwriteenterinonecounttransactioninsidecomplete，faileditemonlysessionis勾selectafteralreadybydeleteoftask。

#### modifyoffeature

- createtaskof「taskcategory」bybelowpullselectchangeiscansearchinputframe：inputi.e.passedfilteralreadyhavecategory，libraryherenoofnameback车（orpointbelowpullhereof「create」）i.e.whencreateandselectin，selectinitembycanremoveof tag show；stilllimitsinglecountcategory。

### forword

#### fixedofissue

- fixedsessionalreadyselectset LLM configuration、butfullscopenoactivateconfigurationwhen，sendmessageby「LLM notconfiguration，unable toforword」interceptofissue。sendfrontofcheckoriginalthisonlylookfullscopeactivateconfiguration，andpracticalexecutionsessionexcellentfirstusesessionplaceselectconfiguration，twoplaceparse逻辑notonecause；appearsystemoneissameoneset（session/Agent bindexcellentfirst，fullscopefallback）。
- unable toforwordwhenofpromptbystatus细divide：completefullnoconfigurationprompt「appendconfiguration」，haveconfigurationbutnotactivateprompt「activateoristhissessionpointsetonecountconfiguration」，notagainonelawshow「notconfiguration」，便atsetbit。

### Agent

#### newoffeature

- targetalreadyallreachbecomeoftask，main Agent through `add_intent` belowsendofintentcanby Worker directleadgetexecution、runcompletei.e.止：thiswhen Planner notagainrun（taskno open targeti.e.notenterplanning），avoidthatheavyjudgetargetreachbecomeandcancel刚belowsendofintent；frontier 抽干aftertaskbacktocompleted。main Agent belowsendintentfrontsessionrelyaccording tointentcontentreverseaskuseriselsewillthatregisteriscorrecttypetarget，registerthentaskrestoreusuallyruleselfmainplanning。

#### modifyoffeature

- `get_worker_trace` / `get_task_worker_trace` of `step_ids` exceedpassedonesecondarylimit（5 count）whennotagaindirecterror，changeisreturnfront 5 stepofcompletecontent，andinresultinpasspassed `returned_step_ids` / `omitted_step_ids` / `notice` 告knowthissecondaryget了whichsome、stillhavewhichsomenotget，andprompt「ifalreadyenoughthenno need toagainget」。passenterofrepeatandnonway id sessionfirstgoheavy、剔除afteragaincountcount。

#### fixedofissue

- taskcolumntablechangeisbytask id lowersequence（mostnewcreateinmostfront），replaceswitchoriginalfirstofbycreatewhentimearrangesequence。sameonewhen刻createofmultipletaskwhentime戳each othersame、arrangesequencenotstableset，allocatemergeeach 10 secondroundinquireandinsideexist map ofrandommachine遍历，sessionguidecauseit们incolumntablehere频繁互switchbitset。

### asset

#### fixedofissue

- fixedenterprisereturnbelongheavycalculatebysinglerow脏datahithang：`assets.ip` exist了hostname（Agent orasset API writeenter）when，`a.ip::inet` session抛 `22P02`，guidecausenew/modifyenterpriseassetscopeanddeleteenterpriseallfailedandrollback。changeusesafefullconvertswitch `try_inet()`，nonwayvalueskippassedandnotisinbreakwholeitemlanguagesentence。
- unable toparseof `ip` notagainsilentskippassed：enterprisescopesaveaftersessionclarifyprompthavemultiple少itemassetof `ip` notismergeway IP（containtoolbody id andgetvalue），mention醒thissomeassetwill notby IP/CIDR rulethenreturnbelong；sameoneinformationalsowriteenterserviceendlog，coveragenofrontendresponseofpath（deleteenterprise、scopesentry sync、Agent writeenter）。
- tasktestscopeof IP/CIDR matchsyncchangeuse `try_inet()`，replaceswitchoriginalfirstonlycheckcharactercollectofcorrectthen守卫（`abc.def` thisclassfull hex character母ofhostnamethisfrontstillsession漏passedandtriggersamesampleoferror）。

#### modifyoffeature

- `ip`、`service`、`endpoint` assetof `ip` fieldnotagainconnectreceivehostname：`insert_assets` andasset API sessionone by oneitemreturncarry `index` oferror，anddirecttooutputchangecorrectwayway（changeuse `type=subdomain` fill `domain`，orfirstparse A/AAAA record），Agent canaccording tothisselfrow修correctafterheavy插。samebatchinofotherassetnotreceiveaffect，lightusuallyenterlibrary。

### 贡献one

- [@neouks](https://github.com/neouks)

## [0.3.3] - 2026-08-23

### Worker

#### newoffeature

- runningof Worker supportsingleitempaused、restoreandcancel；pausedkeepintent、factandvulnerability，cancelsessioninexecutionexitoutputaftertransactionabilitycleancurrentintentandthatdirectartifact。
- increaseadd `paused` intentstatus、execution栅barandtoolname终止reason，防止paused、cancelortaskdeleteafterappear迟to黑boardwriteenter。
- increaseaddoptionaltaskandsendlimit；create、restore、vulnerabilitydeepenterandqueuecolumnrepairbitsystemonepasspassedpersistenttransform FIFO 准enterpath。

#### modifyoffeature

- Worker singlesecondaryrun墙钟defaultwhenlongby 600 secondtunewholeis 1200 second；timeouttaskrepeatliveafterinbelowonesecondaryrealexecutionwhenheavynewcountwhen。
- Worker、Planner andmain Agent ofrealexecutionstatussystemonedrivertaskstatus徽mark，fixed Worker runwhenstillshow“empty闲”ofissue。
- Worker sessionkeepsingleitemcontrolandcurrentsession Token summary，modelnamemovemovetocurrentsessiontitle右sideshow。

#### deleteoffeature

- delete Worker multipleselect、fullselectandbatchvolumepaused/continueboundaryface，samewhenremove Worker batchvolumecontrol API and Mock 契约。
- delete Worker columntablerowinof Token 徽markand Tooltip，底layercomplete Token 账thisandtask聚mergeinterfacecontinuekeep。

### LLM

#### newoffeature

- tasksupporthavesequence LLM configurationchain；clarifyidentifysupplyshould商foreheaddegreenotsufficientwhenautomaticswitchbelowoneconfiguration，andpersistenttransformcurrentconfiguration、耗尽statusanderrorsummary。
- runningandpausedtasksupporteditcompleteconfigurationchain、tunewholesmoothsequenceandmanualswitchcurrentconfiguration，frombelowonesecondary LLM calltake effect。
- automaticswitch、manualswitchandfullchain耗尽writeenterstructuretransformsystemlivemove，andpasspassedtasklivemoveflow弹outputcangoheavymention醒。
- increaseaddtaskrolemodelparseinterface，systemoneparse Main Agent、Planner and Worker belowonesecondarycalluseuseofconfigurationandmodel。
- increaseaddoptionaloffullscope LLM Pool，supportconfigurationcallsmoothsequence、pointsetmodelfailedfallback、健康status、冷yetrestoreandmanualreset。
- increaseadd始终openstartof LLM usevolume账this，bytask、session、modelandconfiguration聚mergeinput、outputandbufferexist Token。

#### modifyoffeature

- targetdecompose、Planner、Worker andmain Agent totalenjoytasklevel LLM runtime（parseexcellentfirstlevelseebelow）。
- failuretransferonlyresponseclarifyofforeheaddegree、remainingforeheador账singleerror；generalpasslimitflow、鉴权、network、serviceendandabovebelowtexterrorwill noterrorswitch。
- LLM configurationpagechangeisconfigurationcardcolumntableand右side抽屉edit，andmentionsupply Pool roundinquiresmoothsequence、excellentfirstlevel、excludeitem、健康statusandrestoreoperation。
- configurationchain耗尽informationsupport窄屏switchrow；currentmodelbysessioncolumntableimagemarkchangeiscurrentsessiontitlebesideoftextcharacterlabelandcomplete Tooltip。
- taskinsideeachroleparse LLM ofsmoothsequencetunewholeis「Agent bind → taskconfigurationchain → fullscope」：explicitbindmodelofrole始终runinthismodelabove，notbindrolejustfalltotaskchain，taskchainisemptywhenagainfalltofullscope。
- 出站代理keepemptyi.e.直连，not再回退 `HTTP_PROXY`/`HTTPS_PROXY` environmentvariable（显式 `ARTEX_LLM_PROXY` not受影响）；代理inputsupportcarry账号passwordof `socks5://user:pass@host:port`。

#### fixedofissue

- submitfront（yetnotproduceoutputanyoutput）of瞬whenstreamingfailedinsameone provider abovesafefullexitavoidretry，obvious减少「onlyrun了onetwocounttooltheninbreak、nosummary、final state `model_error`」of情况；foreheaddegree耗尽、abovebelowtextpassedlongand 4xx confirmabilityerrornotretry，stilldividedo notexchangebyfailuretransferandcompressrestoreprocess。

#### deleteoffeature

- deletesessioncolumntableinof LLM imagemarktypeidentify，avoidand Worker statusimagemark混淆。

### UI

#### newoffeature

- tasksupportfullscopecategoryofcreate、heavylifename、deleteandfilter；createtaskcandirectselectcategory。
- increaseaddfullscopetasktemplate CRUD and右sidemanage抽屉；createtaskcanloadpredictsetdescriptionandtarget，alsocanwillcurrentcontentotherexististemplate。
- createtasksupportrelationshipmultiplesourcetaskandmultipleenterpriseassetscope；enterprisescopepasspassedsinglecountmultiplerowtextthisframeautomaticidentifydomain、URL、IP、CIDR、ICP andenterpriseclosekeyword。
- tasktestassetsupportreal-timenewanddelete，recordmanual、enterprise、inheritor Agent discoveryetcsource；Worker sessiontitlebesideshowcurrenttestassetandsourcesummary。
- discoverypagebytaskdividegroupandmentionsupplygroupinsidestandalonedividepage，supportisvulnerabilityfillwritedescriptionandcreatehighexcellentfirstleveldeepenterintent。
- forwordsupportheavylifename、pin、cancelpinanddelete；taskcolumntablesupportcurrentpagebatchvolumepausedandcontinue。
- trafficdetailsandtoolexecutiondetailschangeis右side抽屉；HTTP reporttextrepaircomplete `Host` andhigh亮requestrow、statuscode、Header、JSON andmarklanguagebody。
- taskcolumntableoperationcolumnnew「details」and「paused/continue」button；sessionsendkeybitcaninsystemsettingsinconfiguration（`Enter` / `Cmd+Enter` etc），Web searchareanewproxyinputframe。
- sessiontitle右side徽markchangeisshow LLM configurationname，model ID move至 hover Tooltip；taskcansettingsoptionalname，taskcolumntablenewnamecolumnandsearch（emptythenbackexittodescription）。
- 技canpageincreaseadduseusesecondarycount、mostnearuseusewhentimeandlacklosedependencysystemcount，便atsetbitnottake effectornotsafeinstallof技can。

#### modifyoffeature

- tasktitlechangeiscan聚焦detailschainconnect；taskasset、enterpriseasset、discoverytaskgroupandgroupinsidevulnerabilityuseuseserviceendrealdividepage、stablesetarrangesequenceandprecisetotalcount。
- newenterprisechangeuse右side抽屉，scoperecordentersystemoneismultiplerowtextthisandmentionsupplyreal-timeidentify、checkandtypepreview。
- main Agent inputframesupportautomaticincreaselong、`Enter` send、`Shift+Enter` switchrow，andavoidintextinputwaygroupmergestatemistakesend。
- Agent preview、taskreportandeach otherclosedetailssystemoneuseusetotalenjoy Markdown render；deleteconfirm、longerrorandmovemoveend抽屉widedegreesystemonefixed。
- tasktemplateselectframebytemplatenameshowandsearch、bytemplate ID submit；restoresystemoriginalcharacterbody尺寸，shoulduseversionsystemoneshowis `0.3.3`。
- tasktotalandcurrentsession Token onlyhigh亮input、bufferexistreadandoutputcountvalue；sendbuttonuseusemore简洁ofabove箭headimagemark。
- tasktotal览oftestscopeshowenterprisenameandnon ID。

#### fixedofissue

- containpointnumberofgeneralpasstextthisnotagainbymistakejudgeis ICP 备案number。
- fixedvariabledirectoryinandfullscoperunwhenvariable（such as `{{.Now}}`）撞name，guidecause Agent editdevicevariablecolumntablerenderoutputrepeat key ofissue。

#### deleteoffeature

- deletetaskcardstandalone“enter”button，systemoneclicktasktitleenterdetails。
- delete仪tabledisk“createtask”button、newenterpriseof Logo URL inputitem，byanddiscoverypagetopdepartmentandtaskdividegroupinofvulnerabilitycountvolume Badge。
- 撤销fullscopecharacterbodyincreasebig 10% ofstyle，anddeletesessioncolumntableinof Worker selectframe、modelimagemarkandrowlevel Token systemcount。

### Agent

#### newoffeature

- newtaskcandirectrelationshipmultiplealreadyhavetask，real-timeonlyreadinheritdirectsourcetaskoftarget、fact、vulnerability、completedintent、assetscopeand黑boardabovebelowtext。
- 黑boardreadtoolsupportbyneedcheckinquiresourcetasknode、fact、vulnerabilityandexecution轨迹；inheritnodecarrysourcemarkandallwritetoolrejectmodify。
- enterprisescopetoolsupportdomain、URL、IP、CIDR、ICP andenterpriseclosekeyword；closekeywordonlydois Agent scopeprompt，notjoinandassetautomaticreturnbelong。
- vulnerabilitydeepenteroperationsessioninoriginaltaskcreatecarryassetanchorpointand `derived_from` 边ofhighexcellentfirstlevelmanual Worker intent。
- total览new「targetmanage」card，supportmanualview、new、modifyanddeletetarget；newormodifysessionpassknow Planner andrepeatlivetask，deleteharddeletetargetnode（levelconnectdelete边andanchorpoint）butnotrepeatlive。
- main Agent default获get `steer_work` tool，canforrunningof Worker real-timeinjection纠偏instructionandnothitbreak、notloseloseenterdisplay（stillcheckintentreturnbelongthistask）。

#### modifyoffeature

- sourcetaskintentnotenternewtask frontier，newtaskcontinueuseusestandalone exploration、executionqueuecolumn、workdirectoryandforwordhistory。
- deleterunningofintentnotagain销毁data：changeisstopto `stopped`、requirefillwritedeletereason、toreasondoisfacthangtothisintentandwriteenter payload，planningoneby `cancelled` trigger感know（keepintentcontentandreason）。
- main Agent forwordchangeisserviceendlivemoveflowdriver，sendfailedcanrestoreinput；opensessionwhenautomatic贴底andindetails懒loadaftermaintainmostafterreplycansee。
- taskpausedsession终止current Main Agent、Planner and Worker call，butnot阻止pausedperiodtimeusermainmoveinitiatenewofmain Agent editarrangesession。
- cancel、closeandstreaminginbreaksystemonekeepreal终止reason、alreadygeneratecontent、runroundcount、耗when、Token andnotreturntoolcall。

#### deleteoffeature

- deletemain Agent customerend乐观messagebackshow，avoidpaused、failedorandsendlivemovebelowappearrepeatmessageandcrosssessionstringflow。

### constraint

#### newoffeature

- targetdecomposeranksegmentfirst抽getoperationconstraint（allow/deny）againsplittarget，main Agent runwhencansupplement；constraintbymosthighexcellentfirstlevelinjection Planner and Worker systemprompt，go偏aftermultiplesampleabilityand拓faceexplorationexplicit服fromconstraint。
- total览new「constraintmanage」cardandincreasedeletechangeinterface；constraintinjectionscopecanby Planner / Worker dividedo notopenclose（defaultallopen，eachroundread、i.e.whentake effect）。newtable `task_constraints` useuse `CREATE TABLE IF NOT EXISTS`，oldlibraryautomaticrepairbuild。

### intercept

#### newoffeature

- commandinterceptincorrectthen/characterstringrulethenofoutsidenewmodelfallbackapproval：oneitemrulethenallnothitwhenbymodeldo `ALLOW`/`ASK`/`DENY` semanticdetermine，failedbackexitmovedoandapprovaltimeoutmovedocanconfiguration；interceptpagesplitdivide「interceptrulethen / modelconfiguration」twocount Tab，modeldetermineresultannotate `[model]` frontsuffixandmanageby。

#### fixedofissue

- hardeningjudgeoutputparse，avoidcorrectconfirmof `DENY` determinebymistakewhendoputrow。

### traffic

#### modifyoffeature

- trafficrecordmakechangeiswholeitem exchange fall SQLite（bigbody溢outputtoby hash goheavyof blob 桶），textthisbodybuild trigram fulltextsearchintroduce，supportarbitrarysubstringandintextsearch；deleteexittransformissingleitem SQL transaction，fromcounthourlowerto毫secondlevelandperiodtimenotagainstop摆recordmake。newbig body streamingdownloadand `traffic_search` fulltextparameter；oldfiletreedata免迁move，stillcanread、can搜、candelete。

### taskandasset

#### newoffeature

- createtasknew「assetcoveragedegreefeature」openclose（defaultopen）：closeafternotcalculateandshowcoveragedegree、situationimageonlyshowasset、notautomatic累积 `task_scope`，each otherclosetoolfrom Planner / main Agent 剔除；enterpriserelationshipnotreceivethisopencloseaffect。
- `insert_assets` eachassetnew `related` mark（default `true`）：onlyinopenstartcoveragedegreewhentake effect，`false` onlyentertotalenjoyassetlibrary、notcountenterthistaskcoveragedegree（such assmoothcarrydiscoveryofbesidestationornocloseasset）。
- enterprisescopeandtasktestassetsystemonesupportdomain、URL、IP、CIDR、ICP andclosekeywordtextthisidentify；domain/IP cancreateorrepeatusefullscopeasset，CIDR/ICP/closekeywordkeepistaskscopeabovebelowtext。

### constructbuild

- `build.sh --release` supportonesecondaryconstructbuild Linux amd64/arm64、macOS amd64/arm64 and Windows amd64，andgeneratecarry `skills/`、configurationshowexampleand README of zip sendclothpackage。
- useuse Go linker removedebuginformationandgenerate zip sendclothpackage；UPX changeisexplicitoptional，avoidthatselfsolvecompress ELF insome Linux environmentstartwhenhappensegmenterror。
- Release Workflow for Linux amd64 twoentermakeexecutionstart冒烟test，andrandomsendclothpackagementionsupply `SHA256SUMS`。

### 贡献one

- [@neouks](https://github.com/neouks)

## [0.3.2] - 2026-08-20

### Added

- createtasksupportrelationshipmultiplealreadyhavetask，real-time、onlyreadinheritdirectsourcetaskoffact、vulnerability、completedintent、assetscopeand黑boardabovebelowtext；newtaskstilluseusestandaloneofexecutionqueuecolumn、workdirectoryandsessionhistory。
- tasksupporthavesequence LLM configurationchain。clarifyidentifytosupplyshould商foreheaddegreenotsufficientwhenautomaticswitchtobelowoneconfiguration，andpersistenttransformcurrentconfiguration、耗尽statusandstructuretransformauditlivemove。
- runningandpausedtasksupportedit LLM configurationchain、tunewholesmoothsequenceandmanualswitchcurrentconfiguration；automaticswitch、manualswitchandfullchain耗尽sessionintaskdetailspageprompt。
- runningof Worker supportpaused、restoreandcancel。pausedkeep黑boarddata，cancelsessionin Worker stoppedwriteenteraftertransactionabilitycleanthisintentandthatdirectproduceoutputoffact、vulnerabilityandexecutionrecord。
- deletetaskoptional择samewhencleanrelationshipasset、traffic、vulnerabilityandtaskfallgroundfile，andincreaseadddelete屏障、andsendprotectandcanauditofdeletesystemcount。
- increaseaddoptionaloftaskandsendlimit；reachtolimitofnewtaskby FIFO arrangequeue，andinrun槽bitreleaseafterautomaticstart。
- increaseaddtaskassetdividepage、companyassetdividepage、taskcategorysystemcountanddividepageintent Mock 契约。
- increaseadd `build.sh` singletwoentermakeconstructbuildscriptthis，supportstaticfrontendexport、资sourceembedded、crossplatformtargetandconstructbuildversioninjection。

### Changed

- tasklevelexplicit LLM configurationchainandappearhavefullscope LLM Pool andexist；explicitchaincontinue采usestrictofforeheaddegreefailuretransfersemantic，noexplicitchainwhen沿use Agent bindandfullscopeconfigurationrulethen。
- main Agent inputframesupportautomaticincreaselongofmultiplerowinput，`Enter` send、`Shift+Enter` switchrow，andavoidintextinputwaygroupmergestatemistakesend。
- Planner、Worker andmain Agent totalenjoytasklevel LLM runtime；taskchainuseuse候selectmodelinmostsmallabovebelowtextwindowdoissafefullcompress阈value。
- taskdetailspagebyreal LLM callstatusshowrun、empty闲andpausedstatus；sourcetaskoffact、vulnerability、intent、assetintroduceuseandimage谱nodesystemonemarksourceandmaintainonlyread。
- Agent preview、taskreportandeach otherclosedetailsviewimagesystemoneuseusetotalenjoy Markdown rendercomponent。
- LLM modelconfiguration采usecardand抽屉interactive，modelcolumntablein抽屉insidesupportstandalone滚move。
- taskpausednotagaininterceptmain Agent forword：main Agent editarrangesessionstandaloneattaskpaused，pausedinstillcancontinuesendnewmessage（pausedonly终止currententerrowinofthatoneround）。
- Worker singlesecondary run of墙钟defaultwhenlongby 600 secondtunewholeis 1200 second。

### Fixed

- removemain Agent controlplatformof乐观backshow，changeispureserviceenddatarender，fixedpausedorsendfailedetcscenariobelowmessagewrong乱、stringenterothersessioncontentofissue。
- openmain Agent sessiondefault滚moveto底andcompleteshowmostafteroneitemreply：mostafteroneitemreplyofcompletecontent懒loaddisplayopenafterautomatic贴底，notagainbytopoutput屏幕。
- fixedpausedtaskaftermain Agent sessionstillcontinuerun，byandeditarrange Agent pausedtaskwhennotsyncstoppedmain Agent ofissue。
- fixedtaskcomplete、Planner、Worker ormain Agent practicalrunwhen，taskstatus徽markandoperationbuttonstatusnotsyncofissue。
- fixed Worker cancel、taskdeleteandandsendwriteenterbetweencancangenerate迟to黑boardwriteenteror残keepfileofissue。
- fixed Markdown previewinvalid、deleteconfirmlongtextthis溢output、movemoveendwidedegreeandsometaskdetailsbuttonnotforcompleteofissue。
- isall Agent cancelpathincreaseaddtoolname终止reason，livemovedetailscanshowcancelway、final state、runroundcount、耗when、Token useusevolumeandnotreturnoftoolcall。
- fixedafterendclosewhenfather context cancan抢firstcoveragetoolname `shutdown` reasonof竞state，byandintextlivemovesummarybybytetruncateguidecause乱codeofissue。
- fixedcarrysomestreamingoutputofcanceleventloselosereal终止reasonofissue，samewhenkeepcancelfrontalreadygenerateofcontent。

### 贡献one

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

[Unreleased]: https://github.com/Autumn-27/ARTEX/compare/v0.3.10...HEAD
[0.3.10]: https://github.com/Autumn-27/ARTEX/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/Autumn-27/ARTEX/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/Autumn-27/ARTEX/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/Autumn-27/ARTEX/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/Autumn-27/ARTEX/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/Autumn-27/ARTEX/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/Autumn-27/ARTEX/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/Autumn-27/ARTEX/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/Autumn-27/ARTEX/compare/v0.3.1...v0.3.2
