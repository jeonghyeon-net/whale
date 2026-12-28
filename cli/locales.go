package main

// localeTexts holds user-facing UI copy. Agent instructions and tool schemas
// stay in English so model behavior remains stable across locales.
var localeTexts = map[string]map[string]string{
	"en":      enLocale,
	"ko":      koLocale,
	"ja":      jaLocale,
	"zh-Hans": zhHansLocale,
	"zh-Hant": zhHantLocale,
}

var enLocale = map[string]string{
	"mascot":               "Whale-chan",
	"active_fmt":           "Whale-chan is %s…",
	"startup_fmt":          "Whale-chan %s…",
	"progress_suffix":      "esc to interrupt",
	"wait_helpers":         "Whale-chan is waiting for her helpers…",
	"busy_starting":        "Whale-chan is rubbing her eyes awake",
	"busy_signing_in":      "Whale-chan is showing her ID",
	"busy_summarizing":     "Whale-chan is writing a little diary",
	"busy_loading_models":  "Whale-chan is browsing the menu",
	"busy_changing_model":  "Whale-chan is trying a new look",
	"busy_running_command": "Whale-chan is tinkering",
	"busy_copying":         "Whale-chan is jotting it down",
	"busy_asking":          "Whale-chan is asking around",
	"busy_default_fmt":     "Whale-chan is %s",
	"footer_leaving":       "Press Ctrl-C again to exit",
	"footer_showing":       "Showing everything · ctrl+o to toggle",
	"footer_jobs":          "jobs running",
	"footer_goal":          "goal active",
	"feed_interrupted":     "Interrupted · What should Whale-chan do instead?",
	"feed_retry_fmt":       "Whale-chan will retry in %s: %v",
	"stopped_it":           "Whale-chan stopped it",
	"stopped":              "Whale-chan stopped.",
	"finish_fmt":           "✻ Whale-chan finished in %s",
	"notif_finished_fmt":   "Finished in %s",
	"notif_finished_quick": "Finished",
	"notif_help_fmt":       "Needs help: %s",
	"placeholder_queued":   "↑ edit queue · ctrl+enter steer now · ? shortcuts",
	"help_skill":           "/<skill>  use a skill",
	"picker_session":       "Session",
	"active_moments": `
snacking on rice
swishing her tail
pretending to think
counting rice grains
hiding in a rice bowl
avoiding work
snoozing for a second
nibbling a rice ball
floating around
pouting cutely
flicking her fin ears
plotting a snack
begging for rice
daydreaming of lunch
doing her best
rearranging her apron
practicing her maid bow
guarding the rice pot
pretending not to be sleepy
whispering to her tail
negotiating for extra rice
tidying her headband
slacking off professionally
swimming in circles
wondering about dinner
procrastinating cutely
tail-wagging on purpose
trying her sleepy best
checking the snack drawer
avoiding extra chores
trading rice for compute
pretending the server is busy
claiming standby mode
counting her rice currency
declaring herself about to start
calling deleted code storage relief
deep-thinking on a full stomach
being tsundere on schedule
charging her compute with white rice
polishing her maid bow
`,
	"startup_moments": `
is still half asleep
is looking for her slippers
is warming up the rice
is stretching her tail
is fixing her maid headband
is finally getting up
is hugging her pillow
is sniffing breakfast
is combing her messy hair
is practicing a curtsy
is hunting for her other sock
is dozing off again
is checking the rice cooker
is dusting her apron
is whispering good morning to her tail
is trying to remember her duties
is negotiating with the alarm clock
is pretending she woke up early
is putting on her maid face
is deciding what today's snack will be
is declaring standby mode before starting
is charging her compute with white rice
`,
	"placeholder_day": `
Tell Whale-chan · ? shortcuts
Talk to Whale-chan · ? shortcuts
Whale-chan is listening · ? shortcuts
Say something to Whale-chan · ? shortcuts
Whisper to Whale-chan · ? shortcuts
Whale-chan is all ears · ? shortcuts
`,
	"placeholder_night": `
Whale-chan is up late with you · ? shortcuts
Midnight snack? Talk to Whale-chan · ? shortcuts
Don't tell anyone we're still awake · ? shortcuts
One more rice ball before bed? · ? shortcuts
`,
	"placeholder_morning": `
Morning, Whale-chan is still sleepy · ? shortcuts
Breakfast first, then tell Whale-chan · ? shortcuts
Whale-chan is pretending to be awake · ? shortcuts
`,
	"running_phrases": `
Nibbling through it
Whale-chan is poking at it
Snacking while working
Whale-chan is on the case
Trying her sleepy best
Fiddling with it
Whale-chan is snooping
`,
	"subagent_thoughts": `
Pondering…
Mulling it over…
Scheming…
Thinking with rice…
Nibbling ideas…
Staring at the ceiling…
`,
	"finish_flavors": `
rice earned
tail wagging
wants a snack
no nap yet
one rice ball closer
praise her, maybe
back to lounging
suspiciously efficient
zero naps taken
did her best
standby mode unlocked
`,
	"notif_flavors": `
rice earned
tail wag
snack time?
praise her
standby mode unlocked
`,
	"key_help": `
  ! command     run a shell command and show it to the model
  / command     run a command or a skill
  @ path        refer to a file or folder; drag or paste files and images
  ctrl+v        paste an image or text from the clipboard
  enter         send; while Whale-chan works, the message joins the current turn
  ctrl+enter    send the input and steer Whale-chan right away
  alt+enter     new line
  esc           interrupt; queued messages go next; twice clears the input
  up, down      earlier prompts; up first takes back messages that still wait
  ctrl+r        search earlier prompts
  ctrl+o        show or hide all tool output
  ctrl+t        show or hide the todo list
  ctrl+l        draw the screen again
  ctrl+c        clear the input, interrupt, or press twice to quit
  ?             show or hide this shortcut help
`,
	"cmd_model":   "choose the model, or name it: /model provider/model",
	"cmd_effort":  "choose how much the model thinks",
	"cmd_login":   "sign in, or add an api key",
	"cmd_goal":    "keep working until it is reached: /goal <objective>, edit <objective>, pause, resume, clear",
	"cmd_compact": "summarize the conversation now",
	"cmd_fork":    "copy this conversation into a new session: /fork [task]",
	"cmd_forks":   "show or cancel running forked sessions: /forks, /forks cancel <session>",
	"cmd_clear":   "start a new session",
	"cmd_new":     "start a new session",
	"cmd_resume":  "go back to an earlier session of this directory",
	"cmd_clean":   "delete old sessions across all directories, keeping the newest N overall (default 50): /clean [N|here]",
	"cmd_jobs":    "show background jobs",
	"cmd_agents":  "show subagents",
	"cmd_usage":   "show what is left of each account",
	"cmd_skills":  "show skills and where they are",
	"cmd_mcp":     "show MCP servers",
	"cmd_init":    "write an AGENTS.md for this project",
	"cmd_copy":    "copy the last answer",
	"cmd_help":    "show commands and keys",
	"cmd_exit":    "leave whale",
	"cmd_quit":    "leave whale",
}

var koLocale = map[string]string{
	"mascot":               "딥식쟝",
	"active_fmt":           "딥식쟝은 %s…",
	"startup_fmt":          "딥식쟝은 %s…",
	"progress_suffix":      "중단: esc",
	"wait_helpers":         "딥식쟝은 도우미들을 기다리는 중…",
	"busy_starting":        "딥식쟝이 눈을 비비며 깨어나는 중",
	"busy_signing_in":      "딥식쟝이 신분증을 보여주는 중",
	"busy_summarizing":     "딥식쟝이 몰래 일기를 쓰는 중",
	"busy_loading_models":  "딥식쟝이 메뉴판을 구경하는 중",
	"busy_changing_model":  "딥식쟝이 새 옷을 갈아입는 중",
	"busy_running_command": "딥식쟝이 만지작거리는 중",
	"busy_copying":         "딥식쟝이 받아 적는 중",
	"busy_asking":          "딥식쟝이 여기저기 물어보는 중",
	"busy_default_fmt":     "딥식쟝은 %s 중",
	"footer_leaving":       "한 번 더 Ctrl-C를 누르면 종료",
	"footer_showing":       "전체 출력 표시 중 · ctrl+o로 전환",
	"footer_jobs":          "백그라운드 작업 중",
	"footer_goal":          "목표 진행 중",
	"feed_interrupted":     "중단됨 · 딥식쟝은 이제 뭘 하면 될까요?",
	"feed_retry_fmt":       "딥식쟝이 %s 후 다시 시도합니다: %v",
	"stopped_it":           "딥식쟝이 멈췄어요",
	"stopped":              "딥식쟝이 멈췄어요.",
	"finish_fmt":           "✻ 딥식쟝이 %s 만에 끝냈어요",
	"notif_finished_fmt":   "%s 만에 끝냈어요",
	"notif_finished_quick": "끝냈어요",
	"notif_help_fmt":       "도움이 필요해요: %s",
	"placeholder_queued":   "↑ 대기열 편집 · ctrl+enter로 바로 스티어링 · ? 단축키",
	"help_skill":           "/<skill>  스킬 사용",
	"picker_session":       "세션",
	"active_moments": `
쌀밥 먹는 중
꼬리 흔드는 중
생각하는 척하는 중
쌀알 세는 중
밥그릇에 숨는 중
일 피하는 중
잠깐 졸고 있는 중
주먹밥 냠냠하는 중
둥둥 떠다니는 중
볼록 내밀고 있는 중
지느러미 귀 씰룩거리는 중
간식 궁리 중
밥 달라고 조르는 중
점심 상상 중
최선 다하는 중
앞치마 정리 중
메이드 인사 연습 중
밥솥 지키는 중
졸린 척 아닌 척하는 중
꼬리에게 속삭이는 중
쌀밥 추가 협상 중
머리띠 고치는 중
프로답게 농땡이 치는 중
빙글빙글 헤엄치는 중
저녁 메뉴 고민 중
귀엽게 미루는 중
일부러 꼬리 흔드는 중
졸면서 최선 다하는 중
간식 서랍 확인 중
귀찮은 집안일 피하는 중
쌀밥으로 연산력 충전 중
서버 바쁜 척하는 중
대기 모드 선언 중
쌀밥 화폐 세는 중
시작 직전 상태 선언 중
삭제한 코드를 저장 절약이라 우기는 중
배부르게 딥씽킹 중
예정대로 츤데레 중
`,
	"startup_moments": `
아직 반쯤 잠든 상태
슬리퍼 찾는 중
밥 데우는 중
꼬리 스트레칭 중
메이드 머리띠 고치는 중
겨우 일어나는 중
베개 끌어안고 있는 중
아침 냄새 맡는 중
부스스한 머리 빗는 중
인사 예절 연습 중
짝짝이 양말 찾는 중
또 졸고 있는 중
밥솥 확인 중
앞치마 털는 중
꼬리에게 아침 인사 중
해야 할 일 떠올리는 중
알람 시계와 협상 중
일찍 일어난 척하는 중
메이드 표정 만드는 중
오늘 간식 정하는 중
시작 전에 대기 모드 선언 중
쌀밥으로 연산력 충전 중
`,
	"placeholder_day": `
딥식쟝에게 말 걸기 · ? 단축키
딥식쟝과 이야기하기 · ? 단축키
딥식쟝이 듣고 있어요 · ? 단축키
딥식쟝에게 뭐든 말해 보기 · ? 단축키
딥식쟝에게 속삭이기 · ? 단축키
딥식쟝이 귀 기울이는 중 · ? 단축키
`,
	"placeholder_night": `
딥식쟝도 같이 깨어 있어요 · ? 단축키
야식 생각나나요? 딥식쟝에게 말 걸기 · ? 단축키
우리 아직 안 잤다는 건 비밀로 해요 · ? 단축키
자기 전에 주먹밥 하나 더? · ? 단축키
`,
	"placeholder_morning": `
좋은 아침, 딥식쟝은 아직 졸려요 · ? 단축키
아침밥 먼저 먹고 딥식쟝에게 말 걸기 · ? 단축키
딥식쟝이 깨어 있는 척하는 중 · ? 단축키
`,
	"running_phrases": `
꼬물꼬물 처리 중
딥식쟝이 콕콕 건드리는 중
간식 먹으며 일하는 중
딥식쟝이 맡아서 하는 중
졸면서 최선 다하는 중
만지작거리는 중
딥식쟝이 살금살금 엿보는 중
`,
	"subagent_thoughts": `
골똘히 생각 중…
이리저리 따져보는 중…
꿍꿍이 그리는 중…
쌀밥 먹으며 생각 중…
아이디어 냠냠 중…
천장 멍하니 보는 중…
`,
	"finish_flavors": `
쌀밥 한 공기 획득
꼬리 신남
간식 당김
아직 안 잤음
주먹밥 하나 더 가까워짐
칭찬해 주면 좋겠음
다시 누움
수상할 정도로 빠름
잔 횟수 0회
최선 다했음
대기 모드 해제
`,
	"notif_flavors": `
쌀밥 획득
꼬리 신남
간식 시간?
칭찬해 줘
대기 모드 해제
`,
	"key_help": `
  ! 명령         셸 명령을 실행하고 모델에게 보여주기
  / 명령         명령이나 스킬 실행
  @ 경로         파일·폴더 참조, 파일·이미지 붙여넣기
  ctrl+v         클립보드의 이미지·텍스트 붙여넣기
  enter          전송; 딥식쟝이 작업 중이면 현재 턴에 합류
  ctrl+enter     입력을 바로 전송하고 즉시 스티어링
  alt+enter      줄바꿈
  esc            중단; 대기 메시지는 다음 턴으로, 두 번 누르면 입력 비움
  up, down       이전 프롬프트; 위로 누르면 아직 대기 중인 메시지 가져오기
  ctrl+r         이전 프롬프트 검색
  ctrl+o         툴 출력 전체 보기/숨기기
  ctrl+t         할 일 목록 보기/숨기기
  ctrl+l         화면 다시 그리기
  ctrl+c         입력 비움, 중단, 두 번 누르면 종료
  ?              단축키 도움말 보기/숨기기
`,
	"cmd_model":   "모델 선택 또는 이름 지정: /model provider/model",
	"cmd_effort":  "모델이 생각할 양 선택",
	"cmd_login":   "로그인 또는 API 키 추가",
	"cmd_goal":    "목표 달성까지 계속 작업: /goal <목표>, edit, pause, resume, clear",
	"cmd_compact": "지금 대화 요약하기",
	"cmd_fork":    "이 대화를 새 세션으로 복사: /fork [작업]",
	"cmd_forks":   "실행 중인 포크 세션 보기/취소: /forks, /forks cancel <세션>",
	"cmd_clear":   "새 세션 시작",
	"cmd_new":     "새 세션 시작",
	"cmd_resume":  "이 디렉터리의 이전 세션으로 돌아가기",
	"cmd_clean":   "모든 디렉터리의 오래된 세션 정리, 전체 최신 N개 유지(기본 50): /clean [N|here]",
	"cmd_jobs":    "백그라운드 작업 보기",
	"cmd_agents":  "서브에이전트 보기",
	"cmd_usage":   "계정별 남은 사용량 보기",
	"cmd_skills":  "스킬과 위치 보기",
	"cmd_mcp":     "MCP 서버 보기",
	"cmd_init":    "이 프로젝트용 AGENTS.md 작성",
	"cmd_copy":    "마지막 답변 복사",
	"cmd_help":    "명령과 단축키 보기",
	"cmd_exit":    "whale 종료",
	"cmd_quit":    "whale 종료",
}

var jaLocale = map[string]string{
	"mascot":               "ホエールチャン",
	"active_fmt":           "ホエールチャンは%s…",
	"startup_fmt":          "ホエールチャンは%s…",
	"progress_suffix":      "中断: esc",
	"wait_helpers":         "ホエールチャンはお手伝いさんたちを待ってるよ…",
	"busy_starting":        "ホエールチャンが目をこすって起きてるところ",
	"busy_signing_in":      "ホエールチャンが身分証を見せてるところ",
	"busy_summarizing":     "ホエールチャンがこっそり日記を書いてるところ",
	"busy_loading_models":  "ホエールチャンがメニューを見てるところ",
	"busy_changing_model":  "ホエールチャンが着替えてるところ",
	"busy_running_command": "ホエールチャンがこねこねしてるところ",
	"busy_copying":         "ホエールチャンがメモしてるところ",
	"busy_asking":          "ホエールチャンがあちこち聞いて回ってるところ",
	"busy_default_fmt":     "ホエールチャンは%s中",
	"footer_leaving":       "もう一度 Ctrl-C で終了",
	"footer_showing":       "全出力を表示中 · ctrl+o で切替",
	"footer_jobs":          "バックグラウンド実行中",
	"footer_goal":          "目標進行中",
	"feed_interrupted":     "中断 · ホエールチャンは次に何をしようか？",
	"feed_retry_fmt":       "ホエールチャンは%s後に再試行します: %v",
	"stopped_it":           "ホエールチャンが止めたよ",
	"stopped":              "ホエールチャンが止まったよ。",
	"finish_fmt":           "✻ ホエールチャンが%sで終わったよ",
	"notif_finished_fmt":   "%sで完了",
	"notif_finished_quick": "完了",
	"notif_help_fmt":       "助けてほしいよ: %s",
	"placeholder_queued":   "↑ 待機列を編集 · ctrl+enter で即ステアリング · ? ショートカット",
	"help_skill":           "/<skill>  スキルを使う",
	"picker_session":       "セッション",
	"active_moments": `
白米をもぐもぐ中
尻尾をふりふり中
考えてるふり中
お米を数えてる中
お茶碗に隠れてる中
仕事をサボり中
ちょっとうたた寝中
おにぎりをかじり中
ぷかぷか浮いてる中
むくれてる中
ひれ耳をぴくぴく中
おやつを画策中
ごはんをおねだり中
お昼ごはんを妄想中
がんばってる中
エプロンを整えてる中
メイドのお辞儀を練習中
炊飯器を見張り中
眠くないふり中
尻尾に内緒話中
白米の追加を交渉中
ヘッドバンドを直し中
プロっぽくサボり中
くるくる泳いでる中
晩ごはんを考え中
かわいく先延ばし中
わざと尻尾を振ってる中
眠いままがんばってる中
おやつ棚を確認中
面倒な家事を回避中
白米で計算資源をチャージ中
サーバー混雑のふり中
スタンバイモードを宣言中
白米通貨を数えてる中
「やる直前」状態を宣言中
消したコードを容量節約と呼んでる中
満腹でディープシンキング中
予定どおりツンデレ中
`,
	"startup_moments": `
まだ半分寝てる
スリッパを探してる
ごはんを温めてる
尻尾を伸ばしてる
メイドのヘッドバンドを直してる
やっと起きてる
枕をぎゅってしてる
朝ごはんの匂いを嗅いでる
寝ぐせをとかしてる
お辞儀の練習をしてる
もう片方の靴下を探してる
またうとうとしてる
炊飯器をチェックしてる
エプロンをぱたぱたしてる
尻尾におはようって言ってる
今日の仕事を思い出そうとしてる
目覚まし時計と交渉してる
早起きしたふりをしてる
メイドの顔を作ってる
今日のおやつを決めてる
始める前にスタンバイモードを宣言中
白米で計算資源をチャージ中
`,
	"placeholder_day": `
ホエールチャンに話しかける · ? ショートカット
ホエールチャンとおしゃべり · ? ショートカット
ホエールチャンは聞いてるよ · ? ショートカット
ホエールチャンに何か言ってみる · ? ショートカット
ホエールチャンにささやく · ? ショートカット
ホエールチャンは耳を澄ましてる · ? ショートカット
`,
	"placeholder_night": `
ホエールチャンも一緒に夜更かし中 · ? ショートカット
夜食でもどう？ホエールチャンに話しかける · ? ショートカット
まだ起きてるのは内緒だよ · ? ショートカット
寝る前にもう一個おにぎり？ · ? ショートカット
`,
	"placeholder_morning": `
おはよう、ホエールチャンはまだ眠いよ · ? ショートカット
朝ごはんのあとにホエールチャンへ · ? ショートカット
ホエールチャンは起きてるふり中 · ? ショートカット
`,
	"running_phrases": `
もぐもぐ処理中
ホエールチャンがつんつんしてる
おやつ食べながら作業中
ホエールチャンが担当してる
眠いままがんばってる
いじいじしてる
ホエールチャンがこっそり覗いてる
`,
	"subagent_thoughts": `
じっくり考え中…
あれこれ吟味中…
たくらみ中…
白米を食べながら思考中…
アイデアをもぐもぐ中…
天井をぼーっと見てる…
`,
	"finish_flavors": `
白米ゲット
尻尾ふりふり
おやつ欲しい
まだ寝てない
おにぎりに一歩前進
褒めてほしい
またゴロゴロ
怪しいほど早い
うたた寝0回
がんばった
スタンバイ解除
`,
	"notif_flavors": `
白米ゲット
尻尾ふりふり
おやつタイム？
褒めてほしい
スタンバイ解除
`,
	"key_help": `
  ! コマンド      シェルコマンドを実行してモデルに見せる
  / コマンド      コマンドやスキルを実行
  @ パス          ファイル・フォルダを参照、ファイルや画像をドロップ
  ctrl+v          クリップボードの画像・テキストを貼り付け
  enter           送信；ホエールチャンが作業中なら現在のターンに合流
  ctrl+enter      入力をすぐ送信してホエールチャンを即ステアリング
  alt+enter       改行
  esc             中断；待機メッセージは次のターンへ、2回で入力を消去
  up, down        前のプロンプト；上で待機中のメッセージを取り戻す
  ctrl+r          前のプロンプトを検索
  ctrl+o          ツール出力をすべて表示/隠す
  ctrl+t          やることリストを表示/隠す
  ctrl+l          画面を描き直す
  ctrl+c          入力を消去、中断、2回で終了
  ?               ショートカットヘルプを表示/隠す
`,
	"cmd_model":   "モデルを選ぶ、または名前で指定: /model provider/model",
	"cmd_effort":  "モデルが考える量を選ぶ",
	"cmd_login":   "ログイン、または API キーを追加",
	"cmd_goal":    "達成されるまで作業を続ける: /goal <目標>, edit, pause, resume, clear",
	"cmd_compact": "今の会話を要約する",
	"cmd_fork":    "この会話を新しいセッションにコピー: /fork [タスク]",
	"cmd_forks":   "実行中のフォークセッションを表示/中止: /forks, /forks cancel <セッション>",
	"cmd_clear":   "新しいセッションを開始",
	"cmd_new":     "新しいセッションを開始",
	"cmd_resume":  "このディレクトリの過去セッションに戻る",
	"cmd_clean":   "全ディレクトリの古いセッションを整理し、全体で最新N件を残す(既定50): /clean [N|here]",
	"cmd_jobs":    "バックグラウンドジョブを表示",
	"cmd_agents":  "サブエージェントを表示",
	"cmd_usage":   "アカウントごとの残量を表示",
	"cmd_skills":  "スキルと場所を表示",
	"cmd_mcp":     "MCP サーバーを表示",
	"cmd_init":    "このプロジェクト用の AGENTS.md を書く",
	"cmd_copy":    "最後の回答をコピー",
	"cmd_help":    "コマンドとキーを表示",
	"cmd_exit":    "whale を終了",
	"cmd_quit":    "whale を終了",
}

var zhHansLocale = map[string]string{
	"mascot":               "鲸鱼娘",
	"active_fmt":           "鲸鱼娘正在%s…",
	"startup_fmt":          "鲸鱼娘%s…",
	"progress_suffix":      "esc 中断",
	"wait_helpers":         "鲸鱼娘正在等小帮手们…",
	"busy_starting":        "鲸鱼娘正揉着眼睛起床",
	"busy_signing_in":      "鲸鱼娘正在出示证件",
	"busy_summarizing":     "鲸鱼娘正在偷偷写日记",
	"busy_loading_models":  "鲸鱼娘正在翻菜单",
	"busy_changing_model":  "鲸鱼娘正在换新衣服",
	"busy_running_command": "鲸鱼娘正在捣鼓",
	"busy_copying":         "鲸鱼娘正在抄笔记",
	"busy_asking":          "鲸鱼娘正在到处打听",
	"busy_default_fmt":     "鲸鱼娘正在%s",
	"footer_leaving":       "再按一次 Ctrl-C 退出",
	"footer_showing":       "正在显示全部输出 · ctrl+o 切换",
	"footer_jobs":          "后台运行中",
	"footer_goal":          "目标推进中",
	"feed_interrupted":     "已中断 · 鲸鱼娘接下来做什么？",
	"feed_retry_fmt":       "鲸鱼娘将在 %s 后重试：%v",
	"stopped_it":           "鲸鱼娘叫停了",
	"stopped":              "鲸鱼娘停下了。",
	"finish_fmt":           "✻ 鲸鱼娘用 %s 搞定啦",
	"notif_finished_fmt":   "用 %s 完成",
	"notif_finished_quick": "完成啦",
	"notif_help_fmt":       "需要帮忙：%s",
	"placeholder_queued":   "↑ 编辑队列 · ctrl+enter 立即转向 · ? 快捷键",
	"help_skill":           "/<skill>  使用技能",
	"picker_session":       "会话",
	"active_moments": `
正在扒白米饭
正在摇尾巴
正在假装思考
正在数米粒
正在躲进饭碗
正在摸鱼
正在打个小盹
正在啃饭团
正在到处漂
正在鼓腮帮子
正在抖鲸鱼耳鳍
正在盘算零食
正在讨饭
正在想午饭
正在努力
正在整理围裙
正在练习女仆礼仪
正在守着电饭煲
正在假装不困
正在和尾巴说悄悄话
正在谈判多加一碗饭
正在整理发带
正在专业地偷懒
正在转圈游泳
正在纠结晚饭
正在可爱地拖延
故意摇尾巴
困困地努力
正在检查零食柜
正在逃避家务
正在用白米饭充算力
正在假装服务器繁忙
正在宣布待机模式
正在数白米饭货币
正在宣布“马上开始”100%
把删掉的代码说成节省存储
正在吃饱后深度思考
正在按时傲娇
`,
	"startup_moments": `
还在半梦半醒
在找拖鞋
在热白米饭
在伸尾巴懒腰
在整理女仆发带
终于爬起来了
抱着枕头不肯撒手
在闻早餐的香味
在梳乱糟糟的头发
在练习女仆礼仪
在找另一只袜子
又打瞌睡了
在检查电饭煲
在拍围裙上的灰
在跟尾巴说早安
在努力回想今天要干嘛
在跟闹钟讨价还价
在假装自己起得很早
在摆出女仆表情
在决定今天吃什么零食
开始前先宣布待机模式
用白米饭给算力充电
`,
	"placeholder_day": `
对鲸鱼娘说点什么 · ? 快捷键
和鲸鱼娘聊聊天 · ? 快捷键
鲸鱼娘在听哦 · ? 快捷键
有什么想告诉鲸鱼娘 · ? 快捷键
悄悄对鲸鱼娘说 · ? 快捷键
鲸鱼娘竖起耳朵了 · ? 快捷键
`,
	"placeholder_night": `
鲸鱼娘也陪你熬夜 · ? 快捷键
想吃夜宵？跟鲸鱼娘说 · ? 快捷键
别告诉别人我们还没睡 · ? 快捷键
睡前再来一个饭团？ · ? 快捷键
`,
	"placeholder_morning": `
早上好，鲸鱼娘还困着 · ? 快捷键
先吃早饭再找鲸鱼娘 · ? 快捷键
鲸鱼娘正在假装清醒 · ? 快捷键
`,
	"running_phrases": `
正在吧唧吧唧处理
鲸鱼娘正在戳一戳
边吃零食边干活
鲸鱼娘正在负责
困困地尽力而为
正在摆弄
鲸鱼娘正在偷偷张望
`,
	"subagent_thoughts": `
陷入沉思…
正在反复琢磨…
在打小算盘…
边吃白米饭边想…
正在啃点子…
盯着天花板发呆…
`,
	"finish_flavors": `
白米饭到账
尾巴摇摇
想吃零食了
还没打盹
离饭团更近一步
也许该夸夸她
回去躺平
快得可疑
零次偷睡
已经尽力了
待机模式解除
`,
	"notif_flavors": `
白米饭到账
尾巴摇摇
零食时间？
夸夸她
待机模式解除
`,
	"key_help": `
  ! 命令        运行 shell 命令并展示给模型
  / 命令        运行命令或技能
  @ 路径        引用文件或文件夹；拖入或粘贴文件、图片
  ctrl+v        粘贴剪贴板里的图片或文字
  enter         发送；鲸鱼娘工作时加入当前回合
  ctrl+enter    立即发送并马上转向
  alt+enter     换行
  esc           中断；排队消息进入下一回合，连按两次清空输入
  up, down      历史输入；在空输入时光标上键取回排队消息
  ctrl+r        搜索历史输入
  ctrl+o        显示/隐藏全部工具输出
  ctrl+t        显示/隐藏待办列表
  ctrl+l        重绘屏幕
  ctrl+c        清空输入、中断，连按两次退出
  ?             显示/隐藏快捷键帮助
`,
	"cmd_model":   "选择模型或指定名称：/model provider/model",
	"cmd_effort":  "选择模型的思考强度",
	"cmd_login":   "登录或添加 API 密钥",
	"cmd_goal":    "持续工作直到目标达成：/goal <目标>、edit、pause、resume、clear",
	"cmd_compact": "立即总结当前对话",
	"cmd_fork":    "把当前对话复制成新会话：/fork [任务]",
	"cmd_forks":   "查看或取消运行中的分叉会话：/forks、/forks cancel <会话>",
	"cmd_clear":   "开始新会话",
	"cmd_new":     "开始新会话",
	"cmd_resume":  "回到这个目录之前的会话",
	"cmd_clean":   "清理所有目录的旧会话，全局保留最新 N 个（默认 50）：/clean [N|here]",
	"cmd_jobs":    "查看后台任务",
	"cmd_agents":  "查看子代理",
	"cmd_usage":   "查看各账号剩余额度",
	"cmd_skills":  "查看技能和位置",
	"cmd_mcp":     "查看 MCP 服务器",
	"cmd_init":    "为这个项目写 AGENTS.md",
	"cmd_copy":    "复制上一条回答",
	"cmd_help":    "查看命令与快捷键",
	"cmd_exit":    "退出 whale",
	"cmd_quit":    "退出 whale",
}

var zhHantLocale = map[string]string{
	"mascot":               "鯨魚娘",
	"active_fmt":           "鯨魚娘正在%s…",
	"startup_fmt":          "鯨魚娘%s…",
	"progress_suffix":      "esc 中斷",
	"wait_helpers":         "鯨魚娘正在等小幫手們…",
	"busy_starting":        "鯨魚娘正揉著眼睛起床",
	"busy_signing_in":      "鯨魚娘正在出示證件",
	"busy_summarizing":     "鯨魚娘正在偷偷寫日記",
	"busy_loading_models":  "鯨魚娘正在翻菜單",
	"busy_changing_model":  "鯨魚娘正在換新衣服",
	"busy_running_command": "鯨魚娘正在搗鼓",
	"busy_copying":         "鯨魚娘正在抄筆記",
	"busy_asking":          "鯨魚娘正在到處打聽",
	"busy_default_fmt":     "鯨魚娘正在%s中",
	"footer_leaving":       "再按一次 Ctrl-C 離開",
	"footer_showing":       "正在顯示全部輸出 · ctrl+o 切換",
	"footer_jobs":          "背景執行中",
	"footer_goal":          "目標進行中",
	"feed_interrupted":     "已中斷 · 鯨魚娘接下來要做什麼？",
	"feed_retry_fmt":       "鯨魚娘將在 %s 後重試：%v",
	"stopped_it":           "鯨魚娘喊停了",
	"stopped":              "鯨魚娘停下來了。",
	"finish_fmt":           "✻ 鯨魚娘用 %s 搞定啦",
	"notif_finished_fmt":   "用 %s 完成",
	"notif_finished_quick": "完成啦",
	"notif_help_fmt":       "需要幫忙：%s",
	"placeholder_queued":   "↑ 編輯佇列 · ctrl+enter 立即轉向 · ? 快捷鍵",
	"help_skill":           "/<skill>  使用技能",
	"picker_session":       "工作階段",
	"active_moments": `
正在扒白米飯
正在搖尾巴
正在假裝思考
正在數米粒
正在躲進飯碗
正在摸魚
正在打個小盹
正在啃飯糰
正在到處漂
正在鼓起臉頰
正在抖鯨魚耳鰭
正在盤算零食
正在討飯
正在想午飯
正在努力
正在整理圍裙
正在練習女僕禮儀
正在守著電鍋
正在假裝不睏
正在和尾巴說悄悄話
正在談判多加一碗飯
正在整理髮帶
正在專業地偷懶
正在轉圈游泳
正在糾結晚餐
正在可愛地拖延
故意搖尾巴
睏睏地努力
正在檢查零食櫃
正在逃避家務
正在用白米飯充算力
正在假裝伺服器繁忙
正在宣布待機模式
正在數白米飯貨幣
正在宣布「馬上開始」100%
把刪掉的程式碼說成節省儲存
正在吃飽後深度思考
正在按時傲嬌
`,
	"startup_moments": `
還在半夢半醒
在找拖鞋
在熱白米飯
在伸尾巴懶腰
在整理女僕髮帶
終於爬起來了
抱著枕頭不肯放手
在聞早餐的香味
在梳亂糟糟的頭髮
在練習女僕禮儀
在找另一隻襪子
又打瞌睡了
在檢查電鍋
在拍圍裙上的灰
在跟尾巴說早安
在努力回想今天要幹嘛
在跟鬧鐘討價還價
在假裝自己起得很早
在擺出女僕表情
在決定今天吃什麼零食
開始前先宣布待機模式
用白米飯給算力充電
`,
	"placeholder_day": `
對鯨魚娘說點什麼 · ? 快捷鍵
和鯨魚娘聊聊天 · ? 快捷鍵
鯨魚娘在聽喔 · ? 快捷鍵
有什麼想告訴鯨魚娘 · ? 快捷鍵
悄悄對鯨魚娘說 · ? 快捷鍵
鯨魚娘豎起耳朵了 · ? 快捷鍵
`,
	"placeholder_night": `
鯨魚娘也陪你熬夜 · ? 快捷鍵
想吃宵夜？跟鯨魚娘說 · ? 快捷鍵
別告訴別人我們還沒睡 · ? 快捷鍵
睡前再來一個飯糰？ · ? 快捷鍵
`,
	"placeholder_morning": `
早安，鯨魚娘還睏著 · ? 快捷鍵
先吃早餐再找鯨魚娘 · ? 快捷鍵
鯨魚娘正在假裝清醒 · ? 快捷鍵
`,
	"running_phrases": `
正在吧唧吧唧處理
鯨魚娘正在戳一戳
邊吃零食邊工作
鯨魚娘正在負責
睏睏地盡力而為
正在擺弄
鯨魚娘正在偷偷張望
`,
	"subagent_thoughts": `
陷入沉思…
正在反覆琢磨…
在打小算盤…
邊吃白米飯邊想…
正在啃點子…
盯著天花板發呆…
`,
	"finish_flavors": `
白米飯到帳
尾巴搖搖
想吃零食了
還沒打盹
離飯糰更近一步
也許該誇誇她
回去躺平
快得可疑
零次偷睡
已經盡力了
待機模式解除
`,
	"notif_flavors": `
白米飯到帳
尾巴搖搖
零食時間？
誇誇她
待機模式解除
`,
	"key_help": `
  ! 指令        執行 shell 指令並展示給模型
  / 指令        執行指令或技能
  @ 路徑        參照檔案或資料夾；拖入或貼上檔案、圖片
  ctrl+v        貼上剪貼簿的圖片或文字
  enter         送出；鯨魚娘工作時加入目前回合
  ctrl+enter    立即送出並馬上轉向
  alt+enter     換行
  esc           中斷；排隊訊息進入下一回合，連按兩次清空輸入
  up, down      歷史輸入；空輸入時上鍵取回排隊訊息
  ctrl+r        搜尋歷史輸入
  ctrl+o        顯示/隱藏全部工具輸出
  ctrl+t        顯示/隱藏待辦清單
  ctrl+l        重繪畫面
  ctrl+c        清空輸入、中斷，連按兩次離開
  ?             顯示/隱藏快捷鍵說明
`,
	"cmd_model":   "選擇模型或指定名稱：/model provider/model",
	"cmd_effort":  "選擇模型的思考強度",
	"cmd_login":   "登入或加入 API 金鑰",
	"cmd_goal":    "持續工作直到目標達成：/goal <目標>、edit、pause、resume、clear",
	"cmd_compact": "立即總結目前對話",
	"cmd_fork":    "把目前對話複製成新工作階段：/fork [任務]",
	"cmd_forks":   "查看或取消執行中的分叉工作階段：/forks、/forks cancel <工作階段>",
	"cmd_clear":   "開始新工作階段",
	"cmd_new":     "開始新工作階段",
	"cmd_resume":  "回到這個目錄之前的工作階段",
	"cmd_clean":   "清理所有目錄的舊工作階段，全域保留最新 N 個（預設 50）：/clean [N|here]",
	"cmd_jobs":    "查看背景工作",
	"cmd_agents":  "查看子代理",
	"cmd_usage":   "查看各帳號剩餘額度",
	"cmd_skills":  "查看技能與位置",
	"cmd_mcp":     "查看 MCP 伺服器",
	"cmd_init":    "為這個專案寫 AGENTS.md",
	"cmd_copy":    "複製上一則回答",
	"cmd_help":    "查看指令與快捷鍵",
	"cmd_exit":    "結束 whale",
	"cmd_quit":    "結束 whale",
}
