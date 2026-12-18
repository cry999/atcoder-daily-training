# `atcoder` ツールの一般 TODO

ABC 本番対応に限定されない、`atcoder` ツール全般の改善 TODO。ABC 本番対応のロードマップは `abc-todo.md` を参照。

> このファイルは**これからやること**だけを残す。完了した項目はここには残さない:
> 各機能の what / how は要件定義 [`requirements/NNN-*.md`](requirements/)、why (採用理由・却下案・トレードオフ) は決定記録 [`decisions/`](decisions/)、使い方は利用手引 (`docs/tools/usage/*.md`) を参照。


## BJ. `:record edit` 完了時の自動 commit (`record.autocommit`) ✅ DONE

> 要件詳細は [`requirements/086-record-edit-autocommit.md`](requirements/086-record-edit-autocommit.md)。利用手引は [`usage/record.md`](usage/record.md) の「完了時の自動 commit」節。

- config `record.autocommit = true` のとき、chat の `:record edit` で完了状態 (solved_at・ac・editorial・5 軸すべて記録済み) を保存すると解答ファイル 1 本を commit する。件名 `exercise: <task_id> <AC|noAC> <時間> (目標 …, ±差)`、本文に記録の詳細。
- 将来: `:record ac …` / CLI `record` / `record edit` でも発火させるか。

## BI. start からの提出 + 判定追跡 (`:submit`) と結果確認 (`:status`) ✅ DONE

> 要件詳細は [`requirements/082-start-real-submit.md`](requirements/082-start-real-submit.md)。利用手引は [`usage/start.md`](usage/start.md) の「提出して判定を追跡する」節。

- `start` の chat の `:submit` で、Ctrl+S と同じ提出準備 (サンプル確認 → コピー + ブラウザ) → ブラウザで提出された新しい提出を検知 → ジャッジ結果を追跡。`start` では Ctrl+S も同じ動き ([要件 085](requirements/085-start-ctrl-s-track.md))。`test --interactive` の chat の Ctrl+S は提出準備のみ。
- 当初の直接 POST による実提出は、提出フォームが Cloudflare Turnstile (人間確認) で保護されていて CLI から送れないため撤去した (突破はしない)。config `submit_language` も削除 (設定ファイルに残っていても無視される。`config unset` では消せないので、消すならファイルを直接編集する)。
- ジャッジ結果は状態 JSON をポーリングし chat の 1 行を更新、`:status` で最新の提出も確認できる ([要件 083](requirements/083-start-submission-status.md))。

## BG. 開催中コンテストの問題を認証付きで取得 ✅ DONE

> 要件詳細は [`requirements/078-fetch-with-session.md`](requirements/078-fetch-with-session.md)。利用手引は [`usage/login.md`](usage/login.md) の「開催中コンテストの問題を取得する」節。

- `atcoder login` 済みなら、問題ページ・タスク一覧・コンテストトップの取得に `REVEL_SESSION` を自動で付ける (`internal/atcoder.Authorize`)。`start` / `test` / `gen` / `meta fetch` / `new <contest>` / `problem` が開催中のコンテストでも動く。
- cookie は `https://atcoder.jp` 宛にだけ送る。`/login` へのリダイレクトは `atcoder.ErrLoginRequired` (login 案内付き) にする。

## BH. 問題文の Markdown 表示 (`atcoder problem` / chat `:problem`) ✅ DONE

> 要件詳細は [`requirements/079-problem-statement-markdown.md`](requirements/079-problem-statement-markdown.md)。利用手引は [`usage/problem.md`](usage/problem.md)。

- 問題ページの HTML を簡易 Markdown に変換して (`internal/statement`) キャッシュの `statement.md` に保存する。サンプル取得時に同じ HTML から書くので追加の取得は無い。
- `atcoder problem <contest> --task <x>` で表示 (端末ならページャ)。chat の `:problem` は内蔵ビューアで開く ([要件 080](requirements/080-problem-viewer.md))。
- 端末表示は glamour で色付きに描画する ([要件 081](requirements/081-problem-glamour-render.md)。配色は `$GLAMOUR_STYLE`)。
- 将来: `--lang en`。

## BE. 指定期間の solve-stat 問題別テーブル ✅ DONE

> 要件詳細は [`requirements/076-stats-record-table.md`](requirements/076-stats-record-table.md)。利用手引は [`usage/stats.md`](usage/stats.md) の「問題別テーブル (`--table`)」節。

- `atcoder stats --table` (`-t`) で、既存の期間指定 (`--week` / `--month` / `--year` / `--last`) に入る solve を 1 問 1 行で表示する。
- 列は `date` / `problem` / `duration` / `ac` / `editorial` / `score`。特に `duration` / `ac` / `editorial` は常に見えるようにし、未記録値は `-` で表示する。
- solve-stat が無い問題も行に残す。並び順は新しい日付が先、同日内はファイル名昇順。

## BF. `review missed` の日付範囲指定 ✅ DONE

> 要件詳細は [`requirements/077-review-missed-date-range.md`](requirements/077-review-missed-date-range.md)。利用手引は [`usage/review.md`](usage/review.md) の「前日の未達問題を復習する (`review missed`)」節。

- `atcoder review missed --from YYYY-MM-DD --to YYYY-MM-DD` で、複数日の未達問題をまとめて一覧・チェックできる。
- `--date` と範囲フラグは併用できず、範囲指定では `--from` / `--to` の両方が必要。`--check` が複数日に同じ ID を見つけたときは安全に失敗する。

## BD. Debug 常時 on 化 ✅ DONE

> 要件詳細は [`requirements/075-always-on-debug.md`](requirements/075-always-on-debug.md)。利用手引は [`usage/test.md`](usage/test.md) / [`usage/start.md`](usage/start.md)。

- `atcoder test` / `start` / ad-hoc / interactive chat の実行で常に `DEBUG=1` を渡し、stdout の `[DEBUG]` 行を比較対象から除外して `debug:` 表示へ分離する。
- `-d` / `--debug` と chat `:debug` / `:set debug` / `:set nodebug` は削除。`--pp` / `:pp` は Debug 常時 on の表示修飾として残し、`-d` 不在 note は出さない。
- `--keep-debug` は提出用コピー加工の制御なので維持する。

## BC. 前日の未達問題を復習キューとして一覧・チェック ✅ DONE

> 要件詳細は [`requirements/074-review-missed-practice.md`](requirements/074-review-missed-practice.md) / 条件 config 化 [`requirements/075-review-missed-config.md`](requirements/075-review-missed-config.md)。利用手引は [`usage/review.md`](usage/review.md) の「前日の未達問題を復習する (`review missed`)」節。

- `atcoder review missed [--date YYYY-MM-DD]` で、対象日の `exercise/` 解答のうち `ac=false` または `editorial=true` の solve-stat を持つ問題を一覧する。
- `--check <id>` で復習済みを記録し、solve-stat に `reviewed_at` を保存する。`id` は `abc357_d` または `abc357/d` を受ける。
- 一覧では `[ ]` / `[x]` と件数フッタで、未復習・復習済みを見分けられる。
- `review.missed.mode` / `review.missed.conditions` config により、`score.impl<=1` や `duration>target` などの固定述語で復習対象条件を変更できる。

## BA. start 画面の AOJ v2.0 風レイアウト刷新 (判定一覧 + ケース詳細の横 2 カラム) — 優先度: 中

> 設計完了。実装は feature へ。要件 [072](requirements/072-start-aoj-mode.md)。[023](requirements/023-start-split-screen.md) (縦分割) と [036](requirements/036-start-watch-detail-view.md) (`Ctrl+G` トグル詳細) の**レイアウトを supersede**する (判定・chat・fetch のロジックは不変)。

- `atcoder start` の画面を AOJ v2.0 問題ページ風の 3 領域構成に刷新: **上部を横 2 カラム** (左=判定一覧 [`✓ 2/4` + per-case verdict + 選択カーソル] / 右=選択ケース詳細 [WA/TLE=diff・RE=stderr・AC=入力/期待]) + **下部 chat** + 最下部ヘルプ行。詳細は `Ctrl+G` トグルではなく**右カラムに常時表示**し、左で選んだケースを追従。
- **問題文・制約は取得も表示もしない** (AOJ の問題文エリアは作らない。fetch 拡張なし)。旧レイアウトは**全面置換**で撤去 (フラグで戻せない)。狭い端末は縦積みにフォールバック。
- 選択は `Ctrl+G` で判定ペインにフォーカス→ `↑`/`↓` で移動→ `Esc`/`Ctrl+G` で chat 復帰。既定選択=最初の失敗ケース。
- 影響範囲: `internal/ui/startsplit.go` (View 2 カラム化・`detail bool`→`focus`+`selected`・左右カラム描画・幅/高さ純粋関数)、`cmd/atcoder/start.go` (AC ケースにも I/O を載せる)、`internal/ui/startsplit_test.go`、`docs/tools/usage/start.md` / `atcoder-test-architecture.md`。API 素描・却下案・エラー/exit 規約は要件 072 に記載済み。

## BB. chat `:open` で現在の問題ページを開く ✅ DONE

> 要件詳細は [`requirements/073-chat-open-problem-page.md`](requirements/073-chat-open-problem-page.md)。利用手引は [`usage/test.md`](usage/test.md) の「ケース作成 + ライブ検証 (vim 風 command モード)」節。

- `test --interactive` / `start` の chat command モードに `:open` を追加し、現在の問題ページを OS 既定ブラウザで開けるようにした。
- URL は `meta.toml.url` を優先し、未取得なら標準の `/contests/<contest>/tasks/<task>` を使う。ブラウザ起動に失敗しても chat は継続し、手動で開ける URL を表示する。
- `:cheat` と Tab 補完にも `open` を追加した。

## AZ. 配置規約を `mode {contest,exercise}` に再設計 (`layout` 廃止) ✅ DONE (63219c5)

> 実装済み。要件 [070](requirements/070-contest-exercise-mode.md) / [ADR 0010](decisions/0010-mode-rename-contest-exercise.md)。

- `--layout {auto,abc,exercise}` を `--mode {contest,exercise}` に clean rename。contest モードは prefix 汎用化 (`abc457`→`abc/457/d.py`, `arc212`→`arc/212/c.py`)。`auto` 廃止、既定は config `mode` → `exercise`。
- `ATCODER_LAYOUT`→`ATCODER_MODE`、config `layout`→`mode`、`new abc <contest>`→`new <contest>`、`internal/layout`→`internal/mode`。
- record / stats を両モード横断に。stats は contest ツリーの **solve-stat 保有ファイルのみ**を母体に加える ([ADR 0002 追補](decisions/0002-stats-readonly-exercise-tree.md))。
- 影響範囲・API 素描・エラー/exit 規約は要件 070 に記載済み。fixtures / usage 更新も実装フェーズで。

## AY. start 初回起動時の ● REC 表示 (計測状態の復元) — 優先度: 低

> ナビ移動 (retarget) 後は移動先タスクの solve-stat から ● REC を復元する ([要件 064](requirements/064-chat-record.md) / `restoreRecordingFromStat`) が、**start 初回起動**の chat では復元しない。`atcoder start` は初期ターゲットの `started_at` を刻む (`start.go`) のに chat の REC は消灯のままで、一度他問題へ移動して戻ると REC が点く、という非対称が残る。
>
> 直すなら `RunStartSplit` の初期 chat 生成後にも `restoreRecordingFromStat` を通し、計測中 (started_at あり・solved_at 空) なら起動時から REC を点灯させる。ただし「`atcoder start` を叩くたび REC が点く」挙動変更になるため、意図を確認してから (feature 相当で要件に一言足してから) 入れる。

## AX. タスク URL のタスク一覧ページ解決 (404 フォールバック) ✅ DONE

> 要件詳細は [`requirements/065-task-url-from-tasklist.md`](requirements/065-task-url-from-tasklist.md)。利用手引は [`usage/meta.md`](usage/meta.md) の「URL が contest と食い違う問題」節、内部設計は [`atcoder-test-architecture.md`](atcoder-test-architecture.md) の「取得元 URL の解決」節。

- `test` / `gen` / `meta fetch` の取得元 URL 解決を **override → 機械生成 → (404 なら) タスク一覧ページ解決** の 3 段にした (`resolveAndFetch`)。task_id が contest と食い違う共催問題 (例: abc111 D = `arc103_b`) を、人手の `meta set --url` 無しで取得できる。
- 発火は override 無し **かつ** 機械生成 URL が **HTTP 404** のときだけ (`fetchProblem` を型付き `*httpStatusError` にして 404 を識別)。403/5xx や override 有りではフォールバックせず実エラーを表面化。解決した URL は meta.toml に記録し、追加の一覧ページ fetch は初回 1 回きり。
- 一覧ページのパースは `contestmeta.ExtractTaskIDs` に集約 (`new abc` の一覧取得と共通)。letter の出現順 index で実 task_id を引く。

## AV. 実装記録・正答率・5 軸スコア (`atcoder record`) ✅ DONE (MVP, 8e6dc32)

> 要件詳細は [`requirements/061-solve-record-stats.md`](requirements/061-solve-record-stats.md)。chat 統合 (`:record` コマンド) は [`requirements/064-chat-record.md`](requirements/064-chat-record.md)、全画面編集フォーム (`record edit` / `:record edit`) は [`requirements/066-record-edit.md`](requirements/066-record-edit.md)。利用手引は [`usage/record.md`](usage/record.md)。集計母体・Now 注入の流儀は [J / 要件 005](requirements/005-exercise-stats.md)、stats read-only の決定は [ADR 0002](decisions/0002-stats-readonly-exercise-tree.md)、実提出/AC 取得が不可な理由は [ADR 0006](decisions/0006-fold-submit-into-test.md)。

### 解きたい問題

- 現状の `stats` は「解答ファイルが存在するか」だけを数え、**どれだけ時間をかけたか・自力で AC できたか・どこでつまずいたか**が残らない。振り返りが「解いた/解いてない」の粒度に留まる。
- 練習の質を上げるには「どの局面 (知識・読解・計算量見積もり・実装・検証) が弱いか」を軸ごとに点数化して積み上げたい。実装時間も体感でなく実測で残したい。

### 決まったこと (MVP で実装したこと)

- 1 問の記録を **実装時間・AC (bool)・解説閲覧 (bool)・5 軸スコア (各 0–3)** として、解答ファイル冒頭の **solve-stat コメントブロック** (`# >>> atcoder-stat >>>` … `# <<< atcoder-stat <<<`) に埋める。Python コメントなので実行・判定に影響しない。提出 (`test --submit` / `Ctrl+S`) 時はクリップボードへ載せる前に除去される (要件 063、下記追補)。書き込みはキー単位の部分更新 + temp/rename の atomic、破損ブロックは自動修復せず停止。
- ライフサイクル: `atcoder start` / `record start` が `started_at` を刻む → `test --submit` 後の AC プロンプト or `record stop` で `solved_at`/`duration_ms` 確定 → `record` で AC/解説/5 軸を記録。AC は自己申告 (実提出/オンライン判定は Turnstile のため不可、[ADR 0006](decisions/0006-fold-submit-into-test.md) のまま)。
- 難易度 (= **category × letter**) ごとの**目標実装時間**を `config set target.<category>.<letter> <dur>` で設定。`record`/`record stop` が記録時点の目標を `target_ms` にスナップショットし、目標比・達成率を出す。
- `atcoder stats` に solve-stat があると `recorded` (ac率・自力AC率・editorial率・median time・target達成率) と `score (avg)` の 2 セクションが増える。記録が無ければ従来出力のまま (後方互換)。母集団 N と記録済み M の差を明示。
- 不変則: 解答ファイル不可侵 (書くのは記録系コマンドのみ、stats は read-only) / exit code (引数誤り=2・実行時失敗=1・成功=0) / 標準 `flag` 維持 / 前方互換 (未知キーは読み飛ばし)。

### 影響範囲 (実装済み)

- 新規 `internal/solvestat/` (`Stat`/`Score`・`Parse`/`Merge`/`Overwrite`・`ReadFile`/`Update`/`OverwriteFile`)、新規 `cmd/atcoder/record.go` (`record`/`record start`/`record stop` dispatch + 対話/非対話)、`cmd/atcoder/start.go` (着手刻印 + `--restart`)、`cmd/atcoder/submitprep.go` (提出後 AC プロンプト)、`cmd/atcoder/main.go` (dispatch/usage/builtins)。`internal/config/` (`[target.<category>]` 2 階層動的マップ + `TargetDuration`)、`internal/stats/{stats,render}.go` (solve-stat 読み込み経路 + `Record` 集計 + `recorded`/`score` セクション)、`internal/cliargs` (`--score`/`--time`/軸フラグを値フラグに)、`internal/complete` (`record` 候補・フラグ)。テスト: `internal/solvestat/solvestat_test.go`・`internal/config/target_test.go`・`internal/stats/record_test.go`・`fixtures/run.sh` (record スモーク群)。docs: `usage/record.md` (新規)・`usage/stats.md`・`usage/start.md`・`fixtures/README.md`・`atcoder-test-testing.md`・`CLAUDE.md`。
- Phase 2 (別出荷): ✅ `atcoder record edit` (専用編集 UI) は実装済み (要件 066)。chat TUI (Ctrl+S) 経路の AC プロンプト・`review` への per-cell 表示は将来拡張のまま。MVP でも `record` 再実行でキー単位訂正は可能。
- ✅ chat `:record` コマンド (要件 064)。start 分割画面 / `test --interactive` の chat から `:record start` / `:record stop` / `:record <非対話フラグ>` で計測・記録できる (`:meta`/`:gen` と同じ単発フック方式)。
- ✅ `record edit` / `:record edit` (要件 066)。ac/editorial/duration/5 軸を一覧する全画面フォームで既存記録を訂正・クリアできる (CLI standalone + chat 内モーダル)。逐次プロンプトの対話ウィザードはこれで置き換え。Ctrl+S 提出後の AC プロンプトは将来拡張のまま。
- ✅ record edit の計測状態トグル (要件 068)。編集フォームに `state` 行を足し、`Tab` (どこからでも) / `state` 行の `l`/`space` で `未計測 → 計測中(start) → 停止(stop) → 未計測(reset)` を 1 打鍵切替。遷移時に実時刻 now を刻み (`:record start`/`stop` と同義)、reset は全クリア (`restart` 相当)。chat では保存後に ● REC を保存内容へ同期。`started_at`/`solved_at` の**時刻直接編集**は引き続き将来拡張。
- ✅ record edit の reset 確認 (要件 069)。破壊的な reset (`停止 → 未計測` トグル / `state` 行の `Backspace`) を即実行せず確認プロンプトを挟むようにした。`y`/`Y` で実行、他キーはすべて取消 (誤爆防止)。start/stop トグルは非破壊なので確認なし。要件 068 の「フォームでは確認を挟めない」判断を reset に限って更新。

### 追補: 提出時に solve-stat を除去 ✅ DONE (2704476)

> 要件詳細は [`requirements/063-submit-strip-solve-stat.md`](requirements/063-submit-strip-solve-stat.md)。

- solve-stat ブロックは個人の練習メタデータなので、`test --submit` / chat `Ctrl+S` でクリップボードへ載せる前に **`buildSubmitSource` で丸ごと除去**する (`solvestat.Strip`)。`[DEBUG]` コメントアウト (要件 043) と同じ 1 箇所に乗る独立段で、`--keep-debug` の有無に関わらず常時 ON。ブロック無し/破損時は誤削除を避けて無加工。解答ファイル本体は不変 (記録は残る)。

## H. エディタ・テンプレート連携

### 解きたい問題

- 練習でも本番でも、新規問題ファイルを開いた直後はいつも同じ boilerplate (`import sys; input=sys.stdin.readline`、`from collections import defaultdict` 等) を書くことになり、書き始めまでの摩擦が大きい。
- 練習用の `atcoder new` は当日 dir を mkdir するだけで、ファイルは生成していない。

### 決めること

- テンプレートの所在
  - 候補 1: リポジトリ内 `templates/python.py` (git で履歴管理、共有しやすい)
  - 候補 2: `$XDG_CONFIG_HOME/atcoder-daily-training/templates/python.py` (個人設定として分離)
  - 第一候補は **リポジトリ内**。1 人のリポジトリなので個人設定と区別する利得は薄い。
- テンプレート選択方法
  - 候補: `atcoder new --task d --template default` のように名前指定。デフォルトは "default"。
  - 言語ごとに複数テンプレート (`python_basic.py`, `python_io_fast.py` 等) を持てるようにする。
- 既存ファイルとの衝突
  - 既にファイルがある場合は上書きしない (確認プロンプトもしくは `--force` で上書き)。
- どのコマンドから生成されるか
  - `atcoder new --task d`: 当日 dir に `<task>.py` を生成 (現状は dir のみ作成)
  - ABC 本番対応 (`abc-todo.md` の B) の `contest prepare` でも内部的にこのテンプレート生成を呼ぶ
- テンプレート内の変数展開 (`{{task}}`, `{{contest}}`, `{{date}}` 等を埋め込むか、純粋なテキストか)
- テンプレートの形式 (Go の `text/template` 等を使うか、単純文字列か)

### 影響範囲

- 新規 `templates/` ディレクトリ
- 新規 `internal/template/` パッケージ
- `cmd/atcoder/new.go` の拡張
- ABC ロードマップの B (contest prepare) と接続

### 関連項目

- `abc-todo.md` の B (コンテストメタの取り扱い): contest prepare の中で全タスクのスケルトンを一括生成する。テンプレート機構をそこから呼べるようにしておく。

## AP. DEBUG 行の最小 JSON pretty print (`test/run --pp` / chat `:pp`) ✅ DONE (dee5a9d)

> 要件詳細は [`requirements/047-debug-json-pretty-print.md`](requirements/047-debug-json-pretty-print.md)。`:debug` ([要件 030](requirements/030-chat-debug-cheat-commands.md)) / watch ペイン波及 ([要件 034](requirements/034-start-debug-watch-sync.md)) / `--json` ([要件 042](requirements/042-test-json-output.md)) で整備した debug パイプラインの**表示層に整形を一段足すだけ**の最小機能。利用手引は [`usage/test.md`](usage/test.md) の「JSON デバッグ出力の整形」節。

### 決まったこと (実装したこと)

- `[DEBUG]` 行のうち **ペイロードが単独で valid JSON (`{`/`[` 始まり) のものだけ** を `json.Indent` で 2-space 再インデント。Python `repr`・ラベル付き `key = {...}`・グリッド検出には踏み込まない (言語非依存・`encoding/json` のみ)。
- オプトイン: バッチ `--pp` フラグ / chat `:pp` (`:set pp|nopp`) トグル、既定 off。**verdict・`--json` の `debug` フィールド・exit code・保存値は不変** (整形は表示時のみの純関数 `prettifyDebug`)。
- `--pp` は Debug 表示の修飾だけを担い、キー順・数値は `json.Indent` で保存 (`Unmarshal`+`Marshal` は使わない)。当初の `-d` 不在 note は、Debug 常時 on 化 ([075](requirements/075-always-on-debug.md)) により撤去済み。

### 影響範囲 (実装済み)

- 新規 `internal/ui/prettydebug.go` (`prettifyDebug`/`prettifyJSONPayload`)・`internal/ui/prettydebug_test.go`、`internal/ui/reporter.go` (`TestReporter`/`RunReporter` に `pp bool` + コンストラクタ引数)、`cmd/atcoder/{test,adhoc}.go` (`--pp` フラグ + `-d` 無し note + 伝播)、`internal/runexec/runexec.go` (`Options.PP`/`ChatHeader.PP`)、`internal/ui/chat.go` (`ChatHeader.PP` + ingestion で整形 + `renderMsgBlock` の複数行対応)、`internal/ui/chat_casebuilder.go` (`:pp`・`:set pp|nopp`・`setPP`/`togglePP`・cheat)、`internal/ui/command_complete.go` (`pp`/`nopp` 補完)、`internal/complete/complete.go` (`--pp` shell 補完)。fixture: `fixtures/fixture_debugjson.py` + cache + `run.sh` (`-d --pp` 整形/非整形/note スモーク)。docs: `usage/test.md`・`fixtures/README.md`・`atcoder-test-testing.md`。

## AV. `atcoder update` の go ツールチェイン非依存な更新経路 (優先度: 低)

> 実装済みの自己更新 ([要件 050](requirements/050-atcoder-self-update.md)、`--check` のローカル比較は [要件 059](requirements/059-update-local-check.md)) の将来拡張ポイント。要件 050 の「将来の拡張ポイント」にも記載。

- 現状の `update` は `go install …@latest` に委譲するため、利用環境に `go` が必要。`go` 無しでも更新できるよう、GitHub Releases のプリビルドバイナリを取得して自身を差し替える経路を将来用意する (OS/arch 判定・ダウンロード・実行ファイルの atomic 置換・チェックサム検証が要る)。
- リリースを発行する運用が前提になるので、当面は優先度低め。

## AW. 機械可読出力の段階 1 の残り + nvim 薄フロント (段階 2)

> `test --json` ([要件 042](requirements/042-test-json-output.md)) で始めた「コアは Go CLI エンジン / UI は薄グルー」方針の続き。全面書き直しも全面 TUI 重装化もせず、bubbletea 版 TUI は並走で残す。

### 段階 1 の残り (機械可読出力)

- `stats --json` / `review --json`: それぞれの nvim 機能を作る段で `test --json` と同じ流儀で機械出力を足す。
- `--watch --json` (NDJSON): 再判定のたびに 1 行 JSON を流し nvim 側がライブ更新。

### 段階 2 (nvim 薄フロント)

- nvim Lua フロントの増設 (薄グルー)。`vim.system()` でコア CLI を叩き quickfix / diff 表示。competitest.nvim のテストケースの扱い方 (Competitive Companion 受信 port 27121・diff トグル・popup/split UI・テンプレ) を参考にする。

## K. 認証 (`atcoder login` / `logout`) — REVEL_SESSION cookie 取り込みで再設計 ✅ DONE (login/logout + internal/atcoder)

> 要件詳細は [`requirements/062-atcoder-login-revel-session.md`](requirements/062-atcoder-login-revel-session.md)、方針の決定記録は [ADR 0009](decisions/0009-atcoder-login-revel-session-cookie.md)。技術背景・出典は [`docs/knowledge/atcoder-auth-state.md`](../knowledge/atcoder-auth-state.md)。利用手引は [`usage/login.md`](usage/login.md)。
>
> **実装済み** (`feature`): 新パッケージ `internal/atcoder` (`Session` 型・`Path`/`Load`/`Save`/`Clear`・`Validate`・`NewRequest`・`ErrNoSession`/`ErrUnauthenticated`/`ErrChallenge`) と `atcoder login` / `logout` サブコマンド。cookie は手貼り (`--session-cookie` / stdin 秘匿読み)、検証 GET は `/settings` を 1 回、保存は `$XDG_DATA_HOME/atcoder-tools/session.toml` (0600)。`login --status [--check]` で状態表示。fixture (run.sh) とユニットテスト (`internal/atcoder`) で経路を固定。**セッションの消費 (実提出 POST・verdict 取得) は将来の別要件**で `internal/atcoder.NewRequest` を入口に接続する。

### 決めたこと (設計)

- ブラウザで得た **`REVEL_SESSION` cookie を手貼り** (`atcoder login --session-cookie <v>` / stdin 秘匿読み) で取り込み、login-gated ページを 1 回 GET して検証し、`$XDG_DATA_HOME/atcoder-tools/session.toml` (0600) に保存する。`atcoder logout` で破棄、`atcoder login --status` で状態表示。
- スコープは **login / セッション管理まで**。セッションの消費 (実提出 POST・verdict 取得) は新パッケージ `internal/atcoder` の公開 API 経由で**将来の別要件**に切る ([ADR 0006](decisions/0006-fold-submit-into-test.md) の案 A = `test --submit` の実 POST 格上げの土台になる)。
- **自動ログイン (Turnstile 突破) は恒久的に作らない** — 利用者が既に持つ cookie を再利用するだけ。cookie は秘匿情報として 0600・非表示で扱う。

### 経緯 (なぜ cookie 取り込み一択か)

- AtCoder は 2025 年初頭に Cloudflare Turnstile を導入し、username/password の **programmatic ログインは全ツールで全滅**。生存策は `REVEL_SESSION` cookie 取り込みのみ (oj / atcoder-cli / AtCoder Tools も収束。詳細・出典は knowledge doc)。
- かつて `login`/`status` を実装したが「手貼り UX が重い」等で撤去した (旧 K)。今回はその UX を受け入れ、cookie 取り込みに一本化して再設計した。撤去理由の第一 (programmatic ログイン不可) には抵触しない — Turnstile を突破せず既存 cookie を再利用するだけ。
- **verdict 取得 (status) は本設計に含めない**。AtCoder Problems API は約 5 分遅延で live 判定に不適 (knowledge doc)、`/submissions/me` 取得は submit 設計とセットで別途検討する。
