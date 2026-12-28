# terminu-go 開發者備忘

terminu-go 是 terminu design principle（tdp）的 Go 實作：給 app 呼叫的 lib，加上展示場 `examples/showcase`。遵循 terminu design
principle，目前對應 tdp v1.3.11。lib 只照 tdp 最新 tag 的文字做；規範沒寫或照做不好用的地方回報給 tdp，不在 lib 裡自己決定。

## 運作方式

lib 建在 bubbletea v1（v1.3.10）與 lipgloss v1（v1.1.0）上，跟家族的五個 app 一樣。

- **寬度**：所有量寬度的地方走同一個函式（tdp E5）：補空白、截斷、置中、並排、框線、疊 popup。Nerd Font 的 icon（PUA）照探測到的
  格數算，其他照 `x/ansi`。lip gloss 只拿來上色（`Foreground`、`Background`、`Bold` 套在量好寬度的字串上）；`Style` 的
  `Width`、`Padding`、`Border`、`Align`，`JoinHorizontal`／`JoinVertical`、`Place`，以及 bubbletea-overlay 都不用 —— 它們用自己的
  寬度，icon 一律算一格。
- **畫到終端機**：用 bubbletea v1 的 renderer。它把改變的列從第 0 欄整列重寫，終端機自己決定每個字落在哪一格，所以 icon 佔兩格
  也對得上（`proto/c1` 這個原型改用 v1 之後，在 icon 佔兩格與一格的 tmux 裡逐字比對過，框線都對齊、更新後不壞）。
  - 例外是 renderer 在列尾補的「清到行尾」：它用 `ansi.StringWidth`（icon 算一格）量每一列，比終端機寬短的列後面補 `ESC [ K`。
    icon 兩格時，含 icon 的列量起來一定比較短，整列寫滿之後還會送一次 `ESC [ K`，照 xterm 規矩的終端機（Ghostty 也是）會把最後一格
    （右框）擦掉；tmux 不會。lib 畫的每一列都剛好是終端機寬（L4），這個清除永遠是多餘的，所以 `App.Run` 交給 bubbletea 的輸出
    （`output.go` 的 `screenOutput`）把它拿掉。

- **App 是一個 bubbletea model**：app 登記畫面（`Screen`）、panel（`Panel`，內容是 `Body`：`List`、`Values`、`Pager` 或 app 自己的）、
  動作（`Action`：鍵、名稱、說明、範圍、要不要先問、做什麼）。Space menu、global operation popup、`?` 的 key reference、panel 下框的 hint、
  footer 都從這一份登記產生（`app.go`、`menu.go`、`note.go`）。
- **一個畫面怎麼畫出來**（`App.Frame`）：最上面一列（畫面 chip 列加分隔線，或 statusbar）、panel 區（每個 panel 畫好框再用 `Composite`
  放上去；失焦的 panel 內容淡化一次，串流除外）、footer。有 popup 時整個底下淡化一次，再由下往上疊每一層 popup（最上層以外都淡化），
  最後疊 toast：`a.toasts` 從舊到新，最新的下框在倒數第三列，舊的一個個往上疊（`placeToasts`），正在收的留著位置直到消失，
  其他的才往下補位。每一層都照開關動畫的那一格畫（`layer.drawFrame`；項目的附註從頭往下或往上展開，`layer.unfold`）。
  有項目附註的 focus panel，畫完 panel 之後把附註的頭疊在那一項下面（`drawNoteHead`），同時記下位置（`a.note`）給 `i` 用。
- **按鍵**（`handleKey`）：開到一半的 popup 不收鍵 → 離開流程裡的第二個 `Ctrl-C` → toast 先收 `Esc`，最舊的先（inspect toast 不收）→ `Ctrl-C` 進離開流程 → 最上層
  popup → focus 的 panel（輸入態、模式、一般）。`g` 開頭的兩鍵組合（`gg`、`go`）在 app 這一層接起來，body 收到的是 `gg`。
- **input**：每一種 input 都是一個 `Input`（`TextInput`、`Select`、`DatePicker`…），單獨打開用 `App.Open`（或 `App.Text` 這類捷徑）；
  表單的欄位用 `Edit` 在打開時做出它的 `Input`，表單打開它時傳一個 `written`，值寫回時表單記成「改過了」（離開前先問）。一般的
  finder、select、checkbox popup、file-picker 共用 `finder.go` 的骨架（打字列、筆數、分隔線、清單、預覽），各自只換標記、`Enter`
  與清單的來源。
- **上色**：自己寫 SGR（`Style.Render`，一律 24-bit），淡化（`Dim`）就是改寫每一列的 SGR。淡化往 `#0c0c13`（`dimTo`）靠，
  不是 Base：比 Base 暗的顏色也跟著變暗，膠囊串沒選中的段的 Mantle 被蓋住時就成了 Crust，不用另外寫特例。
- **占好幾列的項目的淡出**（panel.5）：每一格先畫成 lib 自己的記號 `48;7;R;G;B;i;n`（起點與第幾格，`fadeSGR`），不是終端機看得懂的 SGR。淡化（`Dim`）只把記號裡的起點變暗，整個畫面畫完（`Frame`、`List.Draw` 的最後）`finishFades` 才照公式換成每一格真正的背景，跟終端機底色（`termBg`，OSC 11）差 2 以內的換成 `49`。箭頭那幾格也帶記號（第幾格超過 `n`）：問得到底色時不塗；終端機沒回答 OSC 11（`termBgKnown` 是 false）時不淡出，每一格都是起點，箭頭那幾格也塗，整列到右邊框同一色（color.2、panel-200）。先算好顏色再淡化的話，尾巴會被淡化成比旁邊沒塗的格子還暗，留下一條帶子；淡化前又不知道上面會不會再疊 popup，所以留到最後才算。
  已知的限制：PTY 裡跑的家族 app 自己畫的淡出，到 lib 這邊只是一般的背景色，lib 分不出來；PTY 被 popup 蓋住時（F8）整個淡化一次，它的尾巴就會比旁邊沒塗的格子暗一點。裡面的 app 照 panel.5、外面照 F8，兩邊都照規範，接縫是兩個疊在一起才有的，不改 tdp（terminu 2026-11-22）。
- **膠囊串**（`drawChain`）：串裡每一格都寫明前景與背景（沒選中的段與接縫是串色配 Mantle），只有兩端外側不塗，所以終端機的底
  是什麼顏色都一樣（kbu 回報的）。`[N]` 與第一個 tab 由 `Panel.capsules` 併成一段，中間的空白一個 powerline 符號寬；`drawChain`
  遇到兩段相鄰都選中時也畫同樣的空白。
- **app 自己的 popup**（`apppopup.go`）：`App.Popup` 把 app 的 `PopupBody` 包成 popup 疊裡的一層，跟 lib 自己的 popup 一樣走
  `measure`、`draw`、`key`。app 給框裡的大小（`Size`）、內容（`Draw`，框線到框線的寬度）、按鍵（`Key`）、hint、key reference 的鍵；
  框、標題、層色、動畫、淡化，以及 app 沒收的 `Esc`、`?`、`q` 都是 lib 的。`ClosePopup` 用 body 找到那一層，跟 `closeView` 一樣連上面
  的一起關。body 可以多一個 `QuitNote() string`：離開流程開 confirm 時從下往上問每一個開著的 app popup，不是空的排在 Details 最後、標 Peach。

- **tdptest**（`tdptest/`）：在 Go 的測試裡跑一個 App，不開 bubbletea program，直接叫 `Init`、`Update`、`Frame`，順序照 program：
  `Init`、還不知道大小時畫一次、`WindowSizeMsg`。每個 `Update` 之後畫一次，量每一列（L4：列數、寬度、沒有 SGR 以外的控制字元）。
  - 命令：app 的命令各自在 goroutine 跑，送進去之前照開始的順序排好；這次輸入開始的命令最多等 `Driver.Wait`（200ms），沒回來的
    留到之後的輸入或 `WaitFor`。`tea.BatchMsg` 展開；`tea.Sequence` 的 message 型別沒有匯出，用 reflect 認（元素是 `tea.Cmd` 的
    slice），一個跑完才跑下一個；`tea.QuitMsg` 記下來，之後的輸入讓測試失敗。
  - 時間：`Start` 把 App 放上 driver 的時鐘（`internal/testhook.UseClock`）。lib 的計時器（`App.after`：開關動畫、loading icon、toast、
    splash、輸入框的暫停）與 `App.Tick` 在測試的時鐘上不等待，回一個 `testhook.Timer`，driver 收進自己的排程，`Advance`、`Step`、
    播完動畫時照時間順序觸發。loading icon 的那一格由畫的那一刻的時鐘決定（`spinAt`，`Frame` 開始時設）。
  - `Check`：每種尺寸、每種 icon 寬度都重新 `New` 一次（第一次啟動），沙盒在 `/tmp/tdp-*`；畫面、panel 用 `testhook.Screens` 列出，
    用 `ShowScreen`、`Focus` 切過去，popup 用按鍵開（`Space`、`Space G Enter`、`?`），用 `testhook.Layers` 數層數。

- **控制字元**（`text.go`）：app 給的字在畫的那一刻才處理，資料本身不動（清單照原字篩選、排序）。
  - 名字與短字走 `Escape`：每個控制字元換成紅色的名字，前面是 lib 自己的標記 `nameSGR`（Red 加一個不改變什麼的 `24`）。
    `Style.Render` 在裡面的 reset 之後補回外層的樣式；帶底色的樣式（cursor、膠囊）與 `onBlock` 認得這個標記，把名字畫成
    Red 底、Base 字。app 要上色的地方給 `Span`，lib 把每段的字 `Escape` 之後套上它的樣式。
  - 拿來讀的內容先過 `readingRows`（在 `\n` 處拆行、CRLF 的 `\r` 留在行尾給複製用、`lastState` 處理行裡的 `\r`），再照既有的
    viewer 畫法（`visibleText`、`redNames`：SGR 照留、其他畫名字）。viewer 的 `sync` 在 Lines 變了時重算，`Pager` 在
    `SetLines`、`Append` 時算。
- **App Log**（`applog.go`）：`App.Log` 加鎖，任何 goroutine 都能叫；`Toast`、`ErrorAbout`、`commitFailed`、表單動作的失敗都會
  記一筆。打開時把現在的內容放進一個 viewer，`Frame` 開始時（`syncLog`）把新的一筆補進去，原本在最下面就跟著最下面；它關掉
  之後新的錯誤、警告才算「沒看過」。footer 的說明直接帶顏色碼（`Fg(Red).Render(...)`），`Style.Render` 會在後面補回 Overlay0。
- **互動 terminal**：`Terminal.Interactive` 才能捲回去（`PgUp|PgDn`，`Terminal.back`，不是模式）、才有選取模式 `Viewing`（`Alt-v`
  寫死在 lib，不是 app 挑的）；捲回去時 `Alt-v` 以外的鍵先把 `back` 歸零（tdp terminal.5）；子程序在 alternate
  screen 時（`vt.altOn`）`PgUp` 給它；`AllKeys` 時只有出口鍵與 app 的 `Keys` 留在 app。
- **讀不了時**（`moveaside.go`）：confirm 多一個 `quit`，`Esc` 不取消而是記下 `exitErr`、回 `tea.Quit`；`Run` 在程式結束後
  回傳它，`main` 照它處理 `Run` 的錯誤那樣印到 stderr。一筆一個檔的資料用 `MoveAsideRecord`：同一個 confirm，只有問句的
  後半不同；改名失敗時再問的也是同一種問句。lib 只改名，不建新檔：第一次打開會建什麼只有 app 知道（tdp v0.9.2 的「像第一次
  打開一樣」），交給 `fresh`。
- **lib 自己送出自己的計時**（`own`、`sendTimers`）：開關動畫的 tick 同一時間只排一個（`a.anim`），toast 有自己的時間
  （`toastDone`）。這些計時原本只放在 App 方法回傳的 command 裡，app 只回傳兩個裡的一個（同一個 update 開兩個 toast）或全丟掉，
  `a.anim` 就永遠是 true、之後所有開關動畫都停（filu 踩到）。現在 lib 把它們記下來，在 `Update`、`Init`、tdptest 的 `Do`
  結束時自己也送一份；App 方法照樣回傳同一個 command（`ClosePopup` 還是用 nil 說「沒開著」），兩份共用一個 `sync.Once`，
  先跑的那份才排計時，另一份什麼都不給，動畫不會變兩倍快。tdptest 認得這種 command，照樣當場跑（`testhook.Once`）。
- **一行文字的欄**（`Column.Line`）：格子的字（含 `Styled` 每一段的字）先把 Tab 換成 `input_tab_width` 格空白再 `Escape`，
  其他控制字元照樣畫名字；app 給的 span 不改，換在複製的那份上。

`proto/c1` 是驗證 icon 佔兩格時、畫到終端機的列還對不對得上的拋棄式原型，不是 lib 的一部分；lib 寫好後刪掉（go.mod 裡的 lipgloss 只有它在用）。

## 設計決定

- **bubbletea v1，不是 v2**（`proto/c1` 驗出來，tdp 不用改就定案）：bubbletea v2 的 renderer 把 `View` 拆成自己的格子、只補改變的格子，lipgloss v2 的
  排版與 `Compositor`／`Canvas` 也是；兩者的寬度都換不了，icon 佔兩格時框線歪掉、更新後消失。要用 v2 就得自己重寫輸出層。
  user：v2 還不成熟，不為它打破既有狀態、重新造輪；等 v2 的 renderer 與排版能指定寬度函式（或正確處理 icon 佔兩格）時再升。
  輸出那一層盡量寫成換得掉的。
- **寬度與疊 popup 自己做**：理由見上面「運作方式」。
- **PTY 的終端模擬器自己寫**（`vt.go`）：PTY 裡的程式被告知 icon 佔幾格（`TERMINU__ICON_WIDTH`），照它排版；模擬器放字的寬度要跟 lib
  的 `Width` 一樣，畫出來的每一列才會剛好是框裡的寬度。`charmbracelet/x/vt` 的寬度寫死成 `ansi.GraphemeWidth`（icon 一格）、換不了，
  而且帶進 bubbletea v2 那一套（ultraviolet、x/ansi v0.11）；`hinshun/vt10x` 每個字都當一格，連中文都不對。開 PTY 用
  `creack/pty`（MIT，有 tag）。模擬器會回答家族 app 啟動時問的事（CPR、DA1、OSC 4 調色盤、OSC 11 底色：回答外面終端機的底色，裡面的 app 淡出才停在畫面真正的底色；外面沒回答時不回答，裡面的 app 也不淡出），在 PTY 裡跑另一個家族 app 也不用等探測逾時。
- **連上色也不用 lip gloss**：lip gloss v1 的顏色要先設全域的 color profile（`lipgloss.SetColorProfile`），lib 去改它會改到用 lib 的 app；
  `Style.Render` 碰到多列字串還會用自己的寬度補空白。lib 要的只有「這段字用這個顏色」，自己寫 SGR 就夠了，輸出也一定是 24-bit
  （淡化的前提）。app 內容的顏色要用 lip gloss 照用，淡化照樣改得到它的 SGR。
- **app 自己的 popup 進 lib 的疊**（2026-10-15，user）：kamonu 畫格子的 popup 原本插不進 lib 的疊，kamonu 只好不用 `App.Run`、
  自己包一層 program，照抄 Probe 與拿掉 `ESC [ K`，連疊在上面的 confirm、文字輸入、error popup、key reference 都自己畫。kamonu 原本
  把「lib 不放 app 自己的 popup」理解成 lib 不做格子這種元件；通用的入口可以做：內容與按鍵歸 app，框與 core key 歸 lib。
  在五個 app 改用 lib 之前把 API 定下來，現在改只動到 kamonu 與 ccdrawu。
  - `Draw` 拿框線到框線的寬度，左右的留白 app 自己留：layout/popup 規定整列 cursor 與表單的 focus 色塊蓋住留白，lib 先留好就做不到。
  - 離開的 confirm 多一句用 `QuitNote`，不讓 app 自己換 `App.Quit`：kamonu 的回饋，沒存的狀態在三處變、三處復原，漏一處主畫面的
    `Quit` 也會帶著那句；在離開流程開始時問 body，不用存狀態。`App.Quit` 是 nil 時有 note 照樣先問（`Quit <app>?`）：app 給了 note
    就是要使用者看到。
  - 表單送出成功只關表單自己（`closeOnly`），不是關最上層：kamonu 在 `NEW KAMON` 的 Submit 裡開 `DRAW`，關最上層會關掉剛開的
    `DRAW`、留下表單。層色也改成只數底下開著的層，`DRAW` 從第一格就是第 1 層色，不會等表單收完才跳色。在收的那層不算一層，規範原本沒寫，tdp v0.6.10 補進去了。
  - 打字列、模式、loading、下框的捲動位置先不做；要的時候用 optional method 加，`PopupBody` 不變。
- **icon 與 powerline 符號各量各的**（tdp E5）：兩種寬度各自照「app 的變數 → 家族的變數 → 隔著 ssh 帶過來的 → 探測」決定
  （`<APP>__ICON_WIDTH`／`TERMINU__ICON_WIDTH`／`LC_TERMINU_ICON_WIDTH`，powerline 符號同一套）；探測時印一個 file icon、
  一個 powerline 符號，各問一次游標位置。有整列 cursor 的地方，右邊的留白跟箭頭一樣寬（layout/popup、layout/panel）。
- **從 menu 跑的動作預設保留 menu**（tdp v0.8.0 的 T1）：lib 分不出動作是哪一種，只看它有沒有打開 popup —— 打開了就把 menu
  留在底下（T1 的預設），什麼都沒打開就關掉 menu（它的事做完了）；清掉 source 要 app 標 `Action.Clear`。confirm 只是門，接受之後
  照它後面的動作判。v0.1.13 以前預設是清掉，改用 lib 的 app 要替開 shell、換畫面、drill-down 的動作補 `Clear`。
- **檔案預覽在背景讀**（tdp v0.8.2）：finder 與 file-picker 的預覽、metadata 在畫的時候只登記要讀什麼（照路徑與框的大小），
  下一次 update 才用 tea.Cmd 在背景讀，讀到了存起來；讀的時候 loading icon 一直轉，frame 會一直來，登記的東西不會等到下一個按鍵。
  panel 的 `FilePreview` 還是畫的時候讀。
- **剪貼簿走終端機**（OSC 52）：viewer 預設的複製把字交給 `Clipboard`，跟著下一個畫面在同一次 write 送出（`screenOutput`），
  不會插在畫面的 escape 序列中間；不呼叫系統的剪貼簿程式，隔著 ssh 也複製得到本機。
- **viewer 的搜尋是 lib 的**（tdp v1.1.4 的 note.3）：app 用 `Viewer.Search` 給 input popup 的字，`/`、找、底線、`n|N`、找不到的
  toast、關掉時清掉都由 lib 做。tdp v1.1.4 以前規範沒寫搜尋怎麼問，lib 只畫 app 交來的命中；`Viewer.Hits`、`FindText` 留著，
  給自己找的 app 用。沒有 cursor 的 panel（`Pager`）還沒有搜尋，家族要用時再加。tdp v1.2.0 起每個 viewer 都有：沒給
  `Viewer.Search` 也有（標題 `Search`），只有 `Keys` 自己用了 `/`、`n` 或 `N` 的 viewer 沒有 lib 的 —— 那是 app 自己搜，lib 不蓋掉它的鍵。
  key reference 也有 `/`（`noteView.search`）：它的列每次量大小時重排（「每一列」那一節照寬度折行），命中的字跟著重找。
  從 Space menu 搜尋時 menu 要收起（tdp T1），lib 自己的搜尋都在 popup 上，碰不到 Space menu；panel 的搜尋是 app 的，
  `Done` 回 `App.CloseAll()`。
  搜尋的狀態（tdp v1.2.1 的 note.3，`/goroutine 2 of 5`）畫在下框，跟捲動位置一起由 `box` 排：viewer 與 key reference 的是 lib 的，
  照命中自己畫；panel 的搜尋是 app 的，lib 不知道找了什麼、在第幾筆，所以由 app 交 `Panel.SearchStatus`，lib 只管畫在哪、截、上色。
- **最低尺寸預設 60×32**（tdp L1；tdp v0.11.0 以前是 80×40）：用 lib 的 app 在比較小的終端機裡會只看到名稱、提示與怎麼離開；
  版面在更小的畫面也畫得下的 app 自己調低
  （`App.MinWidth`、`MinHeight`）。測試的 app 都調到 1×1，各自的測試照樣在小畫面上跑。

- **lib 執行的 operation 由 lib 記進 App Log**（tdp note.7，v0.11.0）：切換畫面是 lib 照登記產生、自己執行的，app 不知道，所以 lib
  自己記 `Switched to <畫面名>`（note.7 的例子）；app 用 `ShowScreen`、`Focus` 切過去的是 app 那個動作的結果，由 app 記。lib
  的 list 篩選（`/`）也是 lib 執行的，照 note.7 不記：篩選只是換看得到的範圍（tdp v0.11.1）。Diffing 模式（`DiffModeAction`）
  也照 note.7 不記，裡面跳的 toast 照樣記（tdp v0.11.2）；在 confirm、表單、input popup 上按 `Esc` 取消的動作沒做，lib
  不記，也不跑 `Do`、`Submit`、`Done`。清單上 `Enter`（或 menu 上那一列）進明細只是換 focus（K3），lib 不記（tdp v0.11.3）。
- **tdptest 走 lib 內部的 hook，不開公開 API**（2026-10-20，harness 的請求）：driver 要知道 popup 還在不在播、有幾層、有沒有 toast、
  剪貼簿裡等著什麼，也要把 App 放上測試的時鐘。這些放在 `internal/testhook`（只有這個 module 裡的套件 import 得到），terminu 在
  `init` 填進去（`clock.go`）；app 看得到的只有 `App.Tick`。
- **repo 的檢查搬到 harness**（tdp v1.2.0）：v1.1.x 的 `Check` 先在子測試 `repo` 裡照 tdp project 的範本查 app 的 repo（lib 帶著
  `tdptest/_project`）。tdp v1.2.0 把 project 與範本搬到 terminu-harness，查 repo 也跟著搬過去；tdptest 只管畫面。
- **測試的時鐘，不是真的時間**：真的跑 32ms 一格的動畫，掃一次展示場要幾分鐘，toast 何時消失也跟機器快慢有關；harness 也要能停在
  開場動畫中間（F2）、自己推時間。時鐘從真的時間起算、對齊 loading icon 的一整圈（720ms），app 用真的時間算出來的期限（PIN 的暫停）
  差不多對得上，loading icon 每次都從同一格開始。
- **lib 的計時器與 `tea.Batch`／`tea.Sequence` 做的命令在原地跑**：每個命令都開 goroutine 時，動畫的每一格都要喚醒一次 thread，掃展示場
  的時間大多花在這上面（`-race` 下一個尺寸 15 秒）。這幾種命令一定馬上回來，用 reflect 取函式的 code pointer 認出來（同一個 closure
  的 code pointer 都一樣），其他命令照舊開 goroutine。認不出來也只是變慢，不會錯。
- **`Check` 的沙盒在 `/tmp`，不在 `$TMPDIR`**：macOS 的 `$TMPDIR` 很長（`/var/folders/…`），畫面上印路徑的 confirm、toast 會因此換行或
  截斷，每台機器不一樣（harness 在 hostu 踩過）。app 自己的變數（`<APP>__…`）、家族的（`TERMINU__…`、`LC_TERMINU_…`）清掉，`HOME`、
  `XDG_*`、`USERPROFILE`、`LOCALAPPDATA`、`APPDATA` 指進沙盒，app 就用 E3 的預設位置、落在沙盒裡。

- **app 上色的字另外給 span，不從字串裡分辨**（tdp v0.9.0 #2、#5）：app 自己用 SGR 上色的字與外面帶進來的顏色碼，在字串裡
  長得一樣，lib 分不出來；名字與短字照規範一律不解讀，所以 app 要上色就另外給（`Row.Styled`、`Field.Styled`、
  `FormField.Styled`）。`App.Status` 改成回 `[]Span`、`ColorText` 改成 `ColorSpans`，是故意讓成員編譯不過：留著舊的型別，
  畫面上會默默多出紅色的 `\x1b`。`Row.Cells` 型別沒變（它本來就是字），成員要自己找出塞了顏色碼的格子。
- **lib 自己的名字標記用一個特定的 SGR**：要讓色塊上的名字變成 Red 底，畫到一半的字串裡得認得哪些是名字。用私有區的字元或
  另外的結構都要改動所有量寬度、截斷的地方；一個只有 lib 會寫出來的 SGR（多一個 `24`）走得過既有的每一條路。
- **App Log 的 `!` 只在 panel 上**：K1 的表寫「在 panel 上打開」；popup 裡不作用，跟 `Space` 一樣。
- **app 自己的 popup 有要送出的值時就是一張表單**（tdp popup.8：照表單）：`Popup.Actions` 開的是 `formView`，欄位區換成 app 的
  body（`itemContent` 一個停點）。動作區、`Tab`、按鈕上的鍵、放棄的 confirm、`q`、跑得久的按鈕、錯誤列走表單同一份程式，所以兩邊
  不會各長各的；body 只回答 `Changed`、`Check`，`Focus` 讓它知道要不要畫自己的 cursor。內容上的鍵照舊先給 body，`Tab`、
  `Shift-Tab`、`Esc`、`q` 不給：它們在表單上是固定的。
- **loading 與錯誤畫在 panel 上，不在 body 裡**（tdp panel.15）：`Panel.Loading`、`LoadingText`、`Fail` 對每一種 panel 都一樣，
  body 只回答 `Empty()`。PTY 還沒 Start 也算空的；Start 失敗時錯誤寫在它的畫面上，不算空的，不然 app 忘了關 `Loading`
  就蓋掉錯誤。
- **畫的時候才知道做不出內容，body 自己回答 `Failure()`**（tdp panel.15）：照 panel 的寬度排版的內容（例：mermaid 圖），
  要等 `Draw` 拿到寬度才知道排不排得出來，終端機大小變了答案也會變。讓 `Draw` 回頭設 `Panel.Fail`，畫的時候就會改 panel 的狀態，
  順序也得一直保證；所以錯誤留在 body 上，panel 每次 `Draw` 之後問它，跟 `Empty()`、`Uncover()` 同一種可選方法。回了就當成空的，
  app 不用另外讓 `Empty()` 跟著對。
- **toast 與 App Log 的字照原樣**（tdp toast.2）：開頭大寫是 app 的字。lib 分不出一列的開頭是名稱（`kbu.yaml saved`）還是一般的字，
  替 app 改大寫會改壞名稱，tdptest 檢查也會誤報，所以兩邊都不做；lib 自己給的字都大寫開頭。
- **項目的附註**（tdp panel.18，v1.2.22-beta.3，取代 inspect toast）：`Panel.Note`、`Mode.Note` 跟 inspect 一樣只回答 cursor 那一項
  的附註；頭在哪一列要 body 說（`NoteSpot.NoteAt`：`List` 畫的時候記下 cursor 那一項的第一列、最後一列、字從哪一格開始），加上 panel
  上面的框與位置列（`Panel.bodyY`）就是畫面上的位置。打開時先重畫一次（`a.Frame()`）拿到現在的位置，再開一個 `Viewer`，`at()` 讓它
  貼在頭的位置而不是置中，高度最多 panel 的一半，下面放不下又是上面比較寬時往上開。`i` 的動作在 `p.actions()` 裡現加，app 的
  `Actions` 不動；模式的 `i` 在 `EnterMode`／`EnterLayer` 時加進模式的鍵（只加一次）。
- **toast 往上疊**（tdp toast.2、toast.3，v1.2.22-beta.3）：同一種、同樣的字的 toast 在顯示時，不開新的，只換新的 id（時間重算）、
  次數加一；`Notify` 不再合成一個 toast，一件一個。
- **inspect toast 由 lib 問、app 只回答**（tdp toast.4，v1.1.2，webu；tdp 已拿掉，v1.2.22-beta.3 起標成 Deprecated，`a.inspectT`
  跟一般 toast 分開放，一般 toast 在時不畫）：`Panel.Inspect`、`Mode.Inspect` 只回答游標那一項有什麼
  可看。每個訊息之後 lib 問一次 focus 的 panel（在模式裡先問最內層有 `Inspect` 的那一層），出現、換成另一項的、消失、被一般 toast
  取代後回來都由 lib 做（`syncInspect`）：app 不用在每個移動游標的地方叫 lib，離開模式時 toast 也不會留下來。toast 在哪裡是 lib 的，
  捲動是 body 的：lib 每次畫之前用 `Uncover(rows)` 告訴 focus 的 panel 的 body 下面幾列被蓋住，`List`、`Values` 自己捲，app 自己的
  body 實作 `Uncover` 自己捲；lib 不知道 app 的 body 裡游標在哪一列。
- **提權時密碼由 lib 問、只交給 sudo**（tdp terminal.7，v0.11.4，hostu 回報）：`App.Elevate` 只收指令與工具，問密碼的 popup
  是 lib 自己建的 `lineInput`，沒有 `Done` 拿得到值，所以 app 碰不到密碼。跟 sudo 講話的方式（`elevate.go`）：
  - **先問要不要密碼，不跑指令**：`sudo -n -v`。直接 `sudo -n <指令>` 失敗時分不出是要密碼還是指令失敗，再跑一次就跑了兩次。
    sudoers 只對某個指令 `NOPASSWD`、其他要密碼的機器上，`-v` 會說要密碼，這時多問一次密碼，但指令照樣只跑一次。
  - **密碼錯不看 sudo 印的字**：交密碼時用 `-S -p <lib 每次隨機產生的提示>`，數這個提示出現幾次；出現第二次就是 sudo 在問下一次，
    密碼錯了。當場停掉 sudo（停不掉就關掉它的標準輸入），不讓它讀到空的輸入：讀到空的輸入在 `pam_faillock` 的機器上會多算一次失敗。
  - **先驗再跑**：`sudo -S -v` 只驗密碼、不跑指令，結束碼 0 就是對的，所以之後的失敗一定是指令的（error popup），不會被當成密碼錯。
    驗過後再 `sudo -n -v`：sudo 記著（一般的 `timestamp_timeout`）就 `sudo -n <指令>`、標準輸入是空的；不記（`timestamp_timeout=0`）
    就 `sudo -S <指令>` 再交一次密碼，交完就關掉標準輸入，sudo 只讀到換行為止，指令讀不到密碼。
  - 驗密碼要等（錯的時候 sudo 會停兩三秒），所以在背景跑，popup 標題後面 loading（tdp popup.4），除了 `Esc` 都吞掉，跟 locku
    的暫停一樣。驗的時候按 `Esc` 會停掉 sudo，指令不跑；密碼驗過、指令已經在跑時按 `Esc`，popup 關掉，但指令跑完還是會叫 `Done`，
    因為停不掉以 root 跑的指令，也不能讓 app 以為沒寫。
  - doas 不能從標準輸入讀密碼，照舊在 terminal popup 裡跑、讓它自己問；`doas -n` 失敗時分不出原因，跟 hostu 原本的做法一樣直接開
    terminal popup。Windows 不走 `Elevate`。
- **旗標畫在標記欄**（tdp panel.7，v0.11.4，locku 回報的）：`List.Flags` 保留標記欄，`Row.Flag` 是一列的 glyph 與顏色。
  可以標記的清單同時開 `Flags` 是寫錯程式，跟登記了不能用的鍵一樣在 `AddScreen` panic，不放進 tdptest `Check`：
  `Check` 要等 app 寫了測試、跑起來才報，`AddScreen` 一開 app 就報。
- **關掉終端機時 `Run` 照樣回來**（tgo #4，terminu 定）：bubbletea 只聽 SIGINT 與 SIGTERM；收到 SIGHUP 時，Go 預設直接結束程式，
  `Run` 之後的收尾（存檔）跑不到。現在 `Run` 也聽 SIGHUP：先掛斷每個 `Terminal` 裡的程式（`running` 記著整個 process 開過、還沒結束的），
  再跟 SIGTERM 一樣送 `QuitMsg`，`Run` 回 nil。終端機斷掉時，讀 stdin 可能同時出錯，所以只要掛斷過，就不回那個錯。掛斷之後
  一直攔著 SIGHUP：shell 被關掉時會把掛斷轉給它底下的程式，這時 main 可能還在存檔。不另給 hook，收尾只放在 `Run` 之後。
  Windows 沒有 SIGHUP：關掉主控台視窗是 `CTRL_CLOSE_EVENT`，Go 交成 SIGTERM，所以 Windows 上聽的是 SIGTERM，走同一條路（bubbletea 本來就把 SIGTERM 當 quit，但不會關掉 `Terminal` 裡的程式，`Run` 也可能回讀輸入的錯）。只差一處：Windows 上 lib 不自己送 `QuitMsg`，交給 bubbletea 送。bubbletea 送的那一下不管程式結束了沒有，
  lib 的先到、程式先結束的話，它就一直卡在那裡，`Run` 收尾時等它，等到 Windows 把 app 結束，main 來不及存檔（CI 上大約一半會卡住；
  `TestHangupAsOnWindows` 在 unix 把關掉改成 SIGTERM 重現）。攔著的時候 Windows 會等幾秒才結束 app，`Run` 之後的收尾要在這段時間裡做完。測試 `TestConPTYCloseEndsRun` 在 ConPTY 裡跑一份測試程式，再關掉那個 pseudo console；這邊要一直讀它的輸出，不然 console 等著輸出被讀，app 會卡在畫畫面。
  - 測試在 PTY 裡跑一份測試程式，再關掉 PTY 的 master。測試這邊不能讀 PTY：有 `Read` 在等時，Go 要等它回來才真的關掉檔案，
    app 就收不到掛斷。
- **差異清單疊在 panel 上，不換掉它的 Body**（tdp panel.9、note.8，v1.2.18-beta.1，gitreu 來的）：Diffing 模式比兩個裝著許多項目的列、
  或 `OpenDiff` 進到一個 commit 時，panel 多一層 `levels`（一層一個 lib 自己的 `List`，標記放在 `Flags` 的標記欄，名字欄從前面截），
  `Body`、`Actions`、`Location` 都不動。lib 讀 panel 的內容與動作一律走 `p.body()`、`p.actions()`，畫位置列時有清單就用清單的：
  app 在清單開著時換了自己的 `Body`（例：`OnTab` 換 tab）或改了列，`Esc` 退回時看到的就是 app 現在的樣子，不會被 lib 存著的舊值蓋掉。
  清單裡 panel 自己的 inspect 與 `OtherKeys` 不出現，它們講的是 app 自己的列。Diffing 模式裡進去的清單記著那個模式：模式不變，
  它的鍵改作用在清單上，`Esc` 先退一層（`leavePanelMode`），模式結束時一起關掉（`LeaveMode`）。app 自己的動作要在 panel 顯示
  別的東西時叫 `Panel.LeaveDiff()`，一次拿掉全部的層（gitreu 在分支上按 `Enter` 時，commit 圖可能還在某個 commit 的清單裡）；
  不另給 `InDiff`：沒有清單時叫它什麼都不做，app 不用先問。
  - 比較每次都在 UNIFIED 打開，選的 tab 只在那一個比較開著時有效（縮到 96 以下再拉回來，回到這次選的 SPLIT），不記（tdp e7c5b13：
    兩個 tab 只差一個鍵，不值得存）。`DiffMode.Split` 因此沒有作用，標成 Deprecated、留著讓 kbu 照樣編得過，之後的 minor 版拿掉。
  - Diffing 模式放在明細裡（`DiffMode.InDetails`，tdp panel.9 的「有明細 panel 時」）：明細由 lib 自己畫，不把那一對交給 app 畫，
    整個家族的樣子才一樣（gittu 提的兩種裡選這一種）。明細 panel 多一個 `over`（`diffOver`：lib 的 `Pager`、差異項目的 `List` 或空狀態
    `diffState`），`p.body()`、`p.actions()` 先看 `levels`、再看 `over`、最後才是 app 的 `Body`；app 的 `Body`、`Location`、`Fail`、
    loading 那句與 inspect 在模式裡藏起來，app 的 `OnMove` 照常更新它們，離開模式就是 app 現在的樣子。明細在每次 Update 之後
    （`checkCompares`）照 cursor 那一列重填，同一列不重讀；換了列，明細裡進去的那幾層一起丟掉，它們是上一對的。模式跨兩個 panel：
    清單與明細各進一個 `Mode`（都叫 `Diff`，框都是模式色），`Mode.with` 是另一個 panel，`Pause` 照樣擋其他 panel、放行它；
    明細那一層的 `Mode.back` 讓 `Esc` 回清單而不是離開（`leavePanelMode`），清單那一層的 `OnExit` 把明細一起帶出模式。
- **明細跟著那一筆變**（tdp panel.13、panel-201，gittu 來的，user 接受新 API）：`Row.Rev`、`Field.Rev` 是 app 貼在每一筆上、內容一變就會換的標記。`moved` 除了比 cursor 那一列的 ID（Values 比 field 指標與選項），也比上次跑 OnMove 時記下的 Rev（`atRev`），不一樣就再跑一次。不比畫面上的內容：字沒變、東西變了的會漏掉（沒有 upstream 的分支 commit 之後），每次讀都會變的欄位（age）又會讓明細每次白白重讀、閃動，所以由 app 說。叫 Rev 不叫 Version：revision，填 hash 自然，lib 只看一不一樣、不看順序；Version 會讓人想成 tdp、terminu-go、app 那種有順序的版本號。不填照舊，跟 v1.3.12 一樣。每次重讀都換掉整份 `Values.Fields` 的 app，因為用指標認 field，現在每次都跑 OnMove；這次不改，等成員遇到再談。tdp v1.3.11 起背景發生的事不清篩選（panel-202）：Rev 讓 OnMove 再跑時，明細裡的篩選要留著；cursor 換到別列時照 panel-180 要清。OnMove 只拿到那一列，分不出是哪一種，app 自己比 ID 就分得出來，所以沒加 API。
- **`SelfUpdate` 不用 GitHub 的 API 查最新版**（ccdrawu 回報）：沒登入的 API 一個 IP 每小時只能查 60 次，同一個網路上的程式一起算（公司、學校的 NAT 後面、CI 機器），用完就回 403，`<app> update` 就在使用者要用的時候失敗。改看 `github.com/<owner>/<app>/releases/latest`轉到哪裡（不跟著轉，`CheckRedirect` 回 `http.ErrUseLastResponse`）：轉到 `…/releases/tag/<tag>` 就是最新的正式版，GitHub 的 latest 不會是 pre-release，跟 API 的意思一樣；還沒有 release 時轉到 `…/releases`，說查不到。下載本來就走 `github.com` 的 `releases/download`，所以整個更新只靠 `github.com`。缺點是靠網頁的轉址，不是正式的 API；GitHub 改了轉址的樣子時，這裡會說查不到，而不是裝錯的版本。
- **使用者移動 panel 之間的線**（tdp screen.9，gittu 與 ccodu 來的）：app 照舊只給 `Layout`（預設版面）與每個 panel 的最小寬高，
  lib 從預設的 Rect 找線（`resize.go` 的 `findLines`）：同一個 x（或 y）上，panel 的邊沿著它一路接著（碰到也算），就是一條線，兩邊
  都要有 panel。哪幾個 panel 在一條線上照預設版面認，之後不變：使用者把兩條線移到同一個位置，它們還是兩條，原本對齊的才一起動。
  現在的版面是「預設的 Rect，邊換成它那條線現在的位置」（`place`）。一條線用它在預設版面的位置認（`"52"`，同一個位置第二條是
  `"52#2"`，由上往下或由左往右數），依終端機寬度（直線）或高度（橫線）記：L5 藏起來的位置，它的線跟著不見，沒受影響的線預設位置
  不變，所以照樣用記著的；被 `Layout` 重排的線預設位置換了，就是另一條，有自己的記憶。記著的值一個方向一起套用，套上去有 panel
  比最小還小（app 改了版面或最小尺寸）就整個方向用預設，那個寬度或高度記的拿掉（`dropStale`，每個 message 之後看一次，
  交給 `OnLines` 寫回），什麼都不說（user 定：E3 唯一的例外）。最小尺寸比預設版面給的還大時，
  以預設的為準，線不會因此動不了。動不了時的 toast 站在 panel 的邊上（`toastView.at`），每一個邊自己一疊；每一格畫面重排一次
  （`Frame` 叫 `placeToasts`），線動了它就跟著那條邊。lib 不寫檔：`App.OnLines` 把整個 `Lines` 交給 app 寫進 state。
  - 不另給一種「版面樹」的 API：tree 表達不了 screen.9 的「四格的直線上下共用」，而且每個 app 都得改版面的寫法；從 Rect 找線，
    現有的 `Layout` 不用改就能調。
- **只有一個 panel 的畫面讓那個 panel 拿數字鍵**（`Panel.Digits`，boxu 來的，user 接受；tdp v1.3.8 寫進 K1，K1-10）：K1 把數字留給跳 panel，是因為
  框上的 `[N]` 等於保證「按 N 到這裡」。畫面上只有一個位置有號碼時，`2`–`9` 沒有 panel、`1` 就是它自己，給它用不會讓任何 `[N]`
  失信。是不是只有一個，每按一次鍵、每畫一次都重算（`Screen.digits`），用的是 `?` 的 `1–N`、footer 的 `Tab|1–N` 同一個 `count()`
  （說明牌不算，L5 藏起來的位置算）：同一個畫面上一個鍵不會同時有兩種意思，也不會因為某個位置顯示或藏起來就換意思。`Run` 擋得到
  的先擋（`checkDigits`）；執行中才多出來的不擋、不 panic，多出來的期間數字照 K1 跳 panel。hint 的範圍照 tdp 的鍵名寫法用 `–`。
  - 用 Panel 的欄位，不交給 body 的 `Key`：只要宣告一處，lib 的 body（List、Pager）也能用。

## 已否決，不要重提

- **bubbletea v2 與 lipgloss v2**：見「設計決定」。
- **用 lipgloss 的 `Style` 排版、`Join*`、`Place`，或 bubbletea-overlay 疊 popup**：icon 佔兩格時框歪，而且換不了寬度函式（`proto/c1` 驗過）。

## 已知的牆與未做

- **畫面自己管的 app 用 `App.Canvas`**：例：locku 的鎖定畫面。整個畫面由 app 畫，lib 不畫畫面、chip 列與 footer，popup 與 toast
  照樣疊在上面，按鍵先給 `CanvasKey`；它一樣走 `App.Run`，renderer 補的「清到行尾」照樣由 `screenOutput` 拿掉。自己開 bubbletea
  program 的 app 沒有那一層輸出，`screenOutput` 沒有開放出去。
- **splash**（Rules S）：機制是 `App.Splash`（`V` 打開、任意鍵關掉、不揭露、只在 panel 上、10ms 的 tick）；`NewSplash` 照 S5 畫：
  讀 app 的 `docs/icon.svg`，一格一個 `nf-fa-square`，下面六列字，揭露動畫全家族一樣。金色的字怎麼分成一個一個字：svg 裡每一個
  XML 註解開始下一個字（`<!-- K -->`），所以 svg 要照 app 名字的順序列字。`Run` 拒絕沒有 splash、或每個 panel 都把 `V` 讓出去的 app。
  展示場的 `examples/showcase/icon.svg` 是 tdp v0.5.4 `principle/icon.svg` 的複本（E8），`examples/minimal/icon.svg` 再複製一份。
- **檔案預覽**（`preview.go`）：照 input/file-picker 的「預覽」表。語法上色用 `alecthomas/chroma/v2`（MIT，catppuccin-mocha，
  照它的顏色、粗體、斜體與底線，不上背景色；斜體是 `Style.Italic`）；PDF 用 `dslipak/pdf`（BSD-3，rsc.io/pdf 的分支，能取純文字）；壓縮檔用標準庫（zip、tar、gzip、bzip2）。圖片的 data URI
  只讀畫得到的那一段，不把整個檔案（最多 1 MB）都編碼。預覽框不能捲，PDF 讀到預覽區滿了就停，不一定讀滿 20 頁。
- **chroma 漏掉的語法顏色**（file-picker.3 的表）：`lexers/` 裡是照 chroma v2.27.0 改的 lexer XML（TOML 整份重寫；YAML、Makefile、
  Dockerfile 照抄再改幾條；Markdown 在 chroma 是 Go 寫的，翻成 XML；`.gitconfig` 是 INI 的一份，priority 比 INI 高），embed 進 lib，
  init 時 `lexers.Register` 用 chroma 原本的名字登記，蓋掉 chroma 全域 registry 裡的那一個：預覽、viewer、`Syntax`，還有 app
  自己呼叫 chroma，拿到的都是補過的。不在 token 出來之後改種類，同一個檔怎麼讀全在 lexer 裡。被蓋掉的 chroma lexer 留在
  `chromaLexers`，`TestSyntaxGapsInChroma` 拿它跑表的每一列、要它還缺；chroma 自己補好了，這個測試就失敗，那份 XML 刪掉。
  chroma 是 MIT，`lexers/COPYING-chroma` 是它的授權。上色時最後一行後面補一個換行，跟檔案裡一樣：讀到換行才算一行的 lexer
  （Markdown 的標題、清單）最後一行才有顏色。
  chroma 沒有 lexer 或認錯的格式（go.mod、SSH 設定、hosts、ignore 檔、requirements.txt）也放在 `lexers/`；Go 的 lexer 在 chroma 是
  Go 寫的，raw string 裡套了模板的 lexer，翻不成 XML，`goLexer` 拿它的規則加三條。檔名相同的格式（`config`）看資料夾分：
  `byDirectory` 列出 `.ssh`、`.git`，預覽與 `lexerFor` 先問它。`TestSyntaxGapsInChroma` 拿 chroma 原本的 registry（`chromaOwn`，
  換掉之前留的一份）照檔名挑 lexer，看它還缺不缺，所以 chroma 不認得檔名（`Jenkinsfile`）也算缺。
  一行裡的 `\r`（進度列）不能交給 chroma：它把單獨的 `\r` 當換行，交給別的 lexer 的那段（Markdown 的程式碼區塊）還關不掉，
  後面每一行都錯一行。所以上色前換成檔案裡沒有的 U+0085（regex 把它跟 `\r` 一樣當空白），上完色換回來。
- **家族共用的設定 key**（Rules E3）：`hide_secrets_in_preview`、`input_tab_width` 是使用者的設定，lib 不讀設定檔；app 從自己的設定檔讀，
  設到 `App.HideSecretsInPreview`、`App.InputTabWidth`。
- **PTY 在 unix 與 Windows**：unix 用 creack/pty（`terminal_unix.go`）；Windows 用 ConPTY（`terminal_windows.go`，Windows 10 1809 起，x/sys 的 `CreatePseudoConsole`），程式照 os/exec 的規則找（PATH 上的名字；路徑沒寫副檔名時照 PATHEXT 補，相對路徑從 `Dir` 算），子程序不接 app 的標準輸出入（`STARTF_USESTDHANDLES`、不給 handle），不然 app 的被導向時（`go test`）它會寫到那裡去。ConPTY 的輸出要等 pseudo console 關掉才結束，所以子程序結束後另一個 goroutine 關它（還掛在同一個 console 的背景程式跟著結束；unix 是最後一個放開 PTY 的程式結束才算完）；`Stop` 也是關它，像關掉主控台視窗（`CTRL_CLOSE_EVENT`），對應 unix 的 SIGHUP。關的時候會等輸出讀完，不在 update loop 上關。沒有 ConPTY 的 Windows 與其他系統（`terminal_other.go`）開不了 PTY，只在畫面上寫出原因。沒給指令時跑使用者的 shell：`$SHELL`，Windows 是 `%ComSpec%`。Windows 的測試（`terminal_windows_test.go`，把測試執行檔自己當子程序）在 GitHub Actions 的 Windows runner 上跑。
- **tdptest 還沒做的**（跟 harness 談定的第二版）：檔案檢查裡要判斷的（README 的 12 段（第 10 段只要連到 CHANGELOG）、`tdp K4`
  的引用、splash 對 `docs/icon.svg`；tdp v0.10.0 起 dev-remarks 與 `docs/<app>-terminu-fix.md` 不再是規定，不查）、`coverage.md` 標上 checklist 的條目編號、自動打開每個動作的 popup、把設定檔改壞再開、檢查 app 沒寫到
  沙盒以外。範本、檔案、Makefile、CHANGELOG 的檢查已經在 `Check` 裡（見「設計決定」）。

## 做不到的規定

（沒有。lib 不自己另做（tdp E8）：做不到或不好用的回報成 tdp 的缺漏，記成盲點，規範改了 lib 才跟著改。tdp v0.10.0 起開發者
文件不在 tdp 的範圍裡（tdp P5），這份備忘照舊留著，給接手的人與 AI 協作用。）

## 設計文件導讀

- [`coverage.md`](coverage.md)：tdp 逐條的清單 —— 規範出處 → 展示場的哪裡、怎麼按到 → 測試名稱。也是展示場「所有的組合」的定義。
- [`walkthrough.md`](walkthrough.md)：手動走一遍展示場的起點 —— 怎麼開、每個畫面看什麼、要在真的終端機上看過
  才知道的事怎麼驗。

## 建置與開發

```sh
go test -race ./...
go vet ./...
gofmt -l .
make showcase    # 用目前的程式碼建展示場（/tmp/showcase）並打開
```

Go 原始碼裡的 Nerd Font glyph 一律寫成 `\U0000E0B0` 這種 8 位數的 code point（tdp E4）。用工具寫檔時，`\uE0B0` 這種 4 位數的寫法
會被當成 JSON 的跳脫字元、變成字面的 PUA 字元。

`proto/c1` 原型：

```sh
go run ./proto/c1 dump 80 24 menu fits           # 印一個畫面
SHOWCASE__ICON_WIDTH=2 go run ./proto/c1 tui     # bubbletea v1 的 renderer
proto/c1/tmux-check.sh 2 2 tui -- j j p          # 在 icon 佔兩格的 tmux 裡跑、按鍵、擷取畫面
proto/c1/tmux-check.sh 2 2 replay 80 24 j j p    # 同一串按鍵之後的畫面，整張直接印（跟上一行比對）
```

`tmux-check.sh` 要有 `codepoint-widths` 選項的 tmux（在 3.7c 上跑過）。

## 發布

公開在 [github.com/vulcanshen/terminu-go](https://github.com/vulcanshen/terminu-go)，版本是 tag。v1.0.0 是 stable 版，跟 tdp v1.0.0
一起發（user 2026-10-27）；之前是 v0.x（v0.1.0 起，對應 tdp v0.6.0）。module 路徑維持 `github.com/vulcanshen/terminu-go`；
之後 API 有不相容的改動要升 major，Go 的 module 路徑從 v2 起要加 `/v2`。每一版對應的 tdp 版本寫在 [CHANGELOG](../CHANGELOG.md)。

**push 與打 tag 先問 user**；terminu 的 session 定的版號算 user 同意，直接打 tag、push（user 2026-10-20）。

發一版的步驟：

1. CHANGELOG 最上面的 `## Unreleased — tdp vX.Y.Z` 改成 `## vA.B.C — tdp vX.Y.Z`，單獨一個 commit：`vA.B.C: implements tdp vX.Y.Z`。
2. 跑 `go test -race ./...`、`go vet ./...`、`gofmt -l .`。
3. 打 annotated tag，先推 main、再推 tag：

   ```sh
   git tag -a vA.B.C -m "terminu-go vA.B.C — tdp vX.Y.Z"
   git push origin main && git push origin vA.B.C
   ```

4. 在 repo 外面建一個乾淨的 module，確認 proxy 抓得到、build 得過：
   `GOWORK=off go get github.com/vulcanshen/terminu-go@vA.B.C && GOWORK=off go build ./...`。
5. 這一版要 app 改程式或行為時，通知所有開著的成員 session（webu 除外，user 自己更新）：這版改了什麼、要不要改呼叫的程式、
   怎麼升級，由成員自己判斷要不要跟進。只改文件的版（例：tdp v1.0.1）發了不寄，成員什麼都不用做，等下次有要改的版再一次
   升到最新（user 2026-10-27，經 terminu；取代「每次發版都通知所有成員」）。app 什麼時候發版，看它自己有沒有東西要給使用者，
   發版前先升到最新的 terminu-go；tdp、terminu-go 換版本本身不會讓 app 發版。

踩過的坑與定下來的做法：

- **tag 一推出去就被 proxy.golang.org 永久快取**：不搬、不刪、不重打。發錯了就發下一版。
- **每一版 tdp 都發一版 terminu-go，lib 不用改也發**（user 2026-10-26，經 terminu）：harness 從 terminu-go 的 CHANGELOG 看
  app 對應哪一版 tdp。CHANGELOG 的標題寫 `## vA.B.C — tdp vX.Y.Z`。（以前是 lib 不用改就不單獨發，跟下一版一起出去。）
- **README 與 CHANGELOG 寫的 tdp 版本，要先在 terminu 的 GitHub 上有那個 tag**，別人才查得到。tdp 還只在本機時先別發。
- **用 lib 的 app 不用 `replace`**：go.mod require 發布的版本；本機用 gitignore 掉的 `go.work`（`go work init . ../terminu-go`）
  接上這個 repo 的工作目錄。app 發版前用 `GOWORK=off go build ./... && GOWORK=off go test ./...`，確認只靠發布的版本也過。
