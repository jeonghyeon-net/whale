# whale 명령 훅

`~/.whale/hooks.json`에 JSON 배열을 저장하세요. 파일이 없거나 `[]`이면 사용자 훅이 꺼집니다. 예를 들어 다음 설정은 `bash`를 실행하기 전에 시각만 기록하고, 턴이 성공하면 백그라운드에서 완료 시각을 기록합니다.

```json
[
  {"event":"PreToolUse", "matcher":"bash", "command":"date >> \"$HOME/.whale/bash-times.log\""},
  {"event":"Stop", "async":true, "command":"date >> \"$HOME/.whale/finished.log\"", "timeout_seconds":2}
]
```

## 검사와 프로젝트 승인

- `whale hooks` 또는 `whale hooks status`: 명령을 실행하지 않고 설정을 검사하고 활성 이벤트를 표시합니다.
- `whale hooks trust`: **직접 검토한 후** 현재 디렉터리의 `.whale/hooks.json`을 승인합니다. 상위 디렉터리를 탐색하지 않습니다. 홈에서 실행하면 사용자 설정만 한 번 적용됩니다.
- `whale hooks revoke`: 설정이 손상되거나 사라져도 해당 디렉터리의 승인을 해제합니다. 사용자 설정은 그대로 유지됩니다.

승인 전에는 프로젝트 명령을 실행하지 않습니다. `~/.whale/hook-trust/`에 실제 디렉터리 경로와 설정 파일 내용의 SHA-256을 사용해 승인을 기록합니다. 설정 파일 자체는 심볼릭 링크가 아닌 일반 파일이어야 합니다. **참조한 스크립트, 실행 파일이나 저장소 전체를 검증하지는 않습니다.**

이벤트마다 파일 상태를 확인하고 변경 시 규칙을 다시 읽습니다. 실행 중인 이벤트에는 소급 적용하지 않습니다. 잘못된 전역 설정이나 승인했던 프로젝트 파일의 변경·삭제는 세션 시작, 사용자 입력, 도구 실행을 막습니다. 설정을 복원하거나 프로젝트를 다시 검토하고 승인 또는 해제하세요. 세션을 다시 시작할 필요가 없습니다. 부분 저장을 피하려면 임시 파일을 작성한 뒤 원자적으로 교체하세요.

## 이벤트와 표준 입력

명령은 세션 작업 디렉터리에서 `/bin/sh -c`로 실행됩니다. 표준 입력은 JSON 객체 하나로 `hook_event_name`, `session_id`, `cwd`, `agent`를 포함합니다. 리드의 `agent`는 `lead`입니다. 빈 선택 필드는 생략됩니다. 첨부 파일의 바이너리 데이터는 보내지 않습니다.

| 이벤트 | 시점과 추가 필드 |
| --- | --- |
| `SessionStart` | 리드 세션 생성·재개 시 한 번 |
| `UserPromptSubmit` | 사용자 입력을 저장하기 전, `prompt`(텍스트만) |
| `PreToolUse` | 호출 직전, `tool_name`, `tool_use_id`, `tool_input`(보정된 인자) |
| `PostToolUse` | 성공 직후, 실제 도구 필드와 `tool_response` |
| `PostToolUseFailure` | 실행한 도구가 실패했을 때, 실제 도구 필드와 `error`, 출력이 있으면 `tool_response` |
| `Notification` | 내부 알림을 세션에 추가하기 전, `prompt` |
| `Stop` | 정상 턴 종료, `last_assistant_message` |
| `StopFailure` | 턴 오류, `error` |
| `SubagentStart` | 서브에이전트 턴 시작(다시 깨운 경우 포함) |
| `SubagentStop` | 서브에이전트 턴 종료, `last_assistant_message` 또는 `error` |
| `PreCompact` | 자동·수동 압축의 모델 요약 요청 전 |
| `PostCompact` | 요약 요청이 오류 없이 반환된 직후, 저장 전 |
| `SessionEnd` | 리드 세션을 명시적으로 닫을 때 한 번, `reason: "close"` |

첫 세 이벤트는 **실행을 차단할 수 있습니다**. 실패하면 각각 세션 시작 중단, 입력 거부, 도구 호출 차단으로 처리합니다. 차단된 도구는 모델에 오류를 반환하며 사후 훅은 실행하지 않습니다. 나머지는 관찰용이므로 실패해도 경고만 표시합니다. 취소된 턴은 새 종료 훅을 기다리지 않습니다. 프로세스 강제 종료 시에는 종료 이벤트가 보장되지 않습니다.

`matcher`는 세 도구 이벤트에서만 쓰며 도구 이름 **전체**와 일치하는 Go 정규식입니다(예: `write|edit|apply_patch`). 생략하면 해당 이벤트 전체에 적용됩니다. 사용자 규칙, 프로젝트 규칙 순이며 파일 안에서는 배열 순서입니다. 동기 명령이 실패하거나 시간 초과되면 그 이벤트의 남은 규칙은 실행하지 않습니다.

## 표준 출력으로 제어하기

기본적으로 표준 출력은 무시합니다. `"json":true`인 명령은 종료 코드 0과 함께 표준 출력에 JSON 객체 하나만 써야 합니다. 예를 들어 다음 설정은 사용자 입력에 참고 사항을 덧붙이고 `write` 호출을 차단합니다.

```json
[
  {"event":"UserPromptSubmit", "json":true, "command":"printf '%s' '{\"additionalContext\":\"변경 후 테스트 결과를 보고하세요.\"}'"},
  {"event":"PreToolUse", "matcher":"write", "json":true, "command":"printf '%s' '{\"decision\":\"block\",\"reason\":\"이 프로젝트에서 write는 꺼져 있습니다.\"}'"}
]
```

- `{}`: 변경 없이 계속합니다. 잘못된 JSON, 알 수 없는 필드, 지원하지 않는 동작은 오류입니다.
- `decision: "block"`과 선택적 `reason`: 차단 가능한 세 이벤트에서만 사용합니다.
- `updatedInput`: `PreToolUse`에서만 가능합니다. 예를 들어 `{"updatedInput":{"description":"경로 확인","command":"pwd"}}`는 `bash` 인자 **전체**를 교체합니다. 다음 규칙은 변경된 인자를 받으며 최종 인자가 화면과 실제 실행, 사후 훅에 사용됩니다. 모델이 처음 요청한 호출 기록은 유지하고 도구 결과에 변경 사실을 알립니다. 마지막에 적용되는 프로젝트 훅도 인자를 변경할 수 있으므로 앞선 검사를 보안 경계로 간주하지 마세요.
- `additionalContext`: `SessionStart`는 세션 알림으로, `UserPromptSubmit`은 추가 텍스트로, 세 도구 이벤트는 도구 결과에 덧붙여 모델에 전달합니다. 대화에 저장될 수 있습니다. 이 다섯 이벤트만 `json` 모드를 지원합니다.

## 자원 제한과 주의 사항

- 파일당 256 KiB, 사용자와 프로젝트 합계 64개 규칙. `timeout_seconds`는 기본 5초(0 포함), 지정 범위 1~60초입니다. 동기 실행은 팀당 최대 4개 이벤트이며 슬롯 대기 포함 이벤트당 최대 60초, `SessionEnd`는 최대 2초입니다.
- 관찰용 규칙은 `"async":true`로 제출할 수 있습니다. `json`과 함께 쓸 수 없습니다. 팀당 2개가 실행 중이면 대기열 없이 건너뛰고 초당 최대 한 번 경고합니다. 시작·완료 순서는 보장하지 않습니다. 제출된 작업은 턴 취소와 독립적입니다. 종료 시 500ms 기다린 뒤 남은 작업을 취소하고 정리를 최대 500ms 더 기다립니다.
- 일치한 이벤트의 `prompt`와 `tool_input` 합계가 1 MiB를 넘으면 잘라서 실행하지 않고 실패합니다. 도구 출력·오류·답변·종료 사유는 각각 64 KiB까지 보내며 잘리면 `truncated:true`가 붙습니다. JSON 응답은 명령당 64 KiB, 추가 컨텍스트는 이벤트당 합계 16 KiB까지입니다. 실패 진단에는 표준 오류 앞 2 KiB만 사용합니다.
- 훅은 **현재 사용자 권한**으로 환경을 상속하며 샌드박스가 아닙니다. 신뢰하는 절대 경로의 스크립트를 쓰고 JSON을 데이터로 파싱하세요. `eval`하지 말고 비밀 정보를 로그나 응답에 남기지 마세요. 훅은 백그라운드 자식을 남기지 않아야 합니다. whale은 명령 종료 시 같은 프로세스 그룹을 정리합니다. `WHALE_HOOK_ACTIVE=1`을 상속한 whale은 재귀 실행을 건너뜁니다.

실제 프로세스를 사용하는 선택적 부하 검사는 저장소 루트에서 `WHALE_HOOK_SOAK=10m go test -timeout=12m -count=1 -v -run '^TestHookSoak$' ./agent/hooks`로 실행할 수 있습니다.
