"""PreToolUse hook: lembra do graphify em buscas amplas, uma vez por sessao.

Substitui os hooks gerados por `graphify claude install`, que disparavam
em toda leitura de arquivo. Regras:
- So dispara em busca ampla: ferramentas Grep/Glob, ou Bash com busca
  recursiva (rg, grep -r, find, fd, ack, ag). Read de arquivo conhecido nunca.
- No maximo uma dica por sessao (marcador no diretorio temporario).
- Nunca bloqueia; qualquer erro sai em silencio.
"""

import json
import os
import re
import sys
import tempfile

BROAD_BASH = re.compile(
    r"(^|[;&|(]\s*|\s)(rg|fd|ack|ag|find)\s|grep\s+(-\w*[rR]\w*|--recursive)"
)

HINT = (
    "Tip: graphify-out/graph.json exists. For broad 'where/how/what depends' "
    "questions, prefer the graph: `graphify def NAME`, `graphify callers NAME`, "
    "`graphify explain \"X\"`, `graphify path \"A\" \"B\"`, `graphify query \"...\"`. "
    "Skip it when you already know the file. Shown once per session."
)


def main() -> None:
    data = json.load(sys.stdin)
    project = os.environ.get("CLAUDE_PROJECT_DIR") or data.get("cwd") or "."
    if not os.path.isfile(os.path.join(project, "graphify-out", "graph.json")):
        return

    tool = data.get("tool_name", "")
    tool_input = data.get("tool_input") or {}
    if tool == "Bash":
        if not BROAD_BASH.search(str(tool_input.get("command", ""))):
            return
    elif tool not in ("Grep", "Glob"):
        return

    session = re.sub(r"[^\w-]", "", str(data.get("session_id", ""))) or "nosession"
    marker = os.path.join(tempfile.gettempdir(), f"graphify-hint-{session}")
    if os.path.exists(marker):
        return
    open(marker, "w").close()

    print(json.dumps({
        "hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "additionalContext": HINT,
        }
    }))


if __name__ == "__main__":
    try:
        main()
    except Exception:
        pass
