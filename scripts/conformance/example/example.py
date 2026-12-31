#!/usr/bin/env python3
# The example module with no SDK: only the JSON of docs/en/tasks/module-spec.md.
import json, os, re, sys


def say(message):
    print("\n" + json.dumps({"jsonrpc": "2.0", **message}), flush=True)


def progress(message, **more):
    say({"method": "progress", "params": {"message": message, **more}})


def file(options, check):
    path, text = options["path"], options.get("text", "")
    now = None
    if os.path.exists(path):
        with open(path, encoding="utf-8", newline="") as f:
            now = f.read()
    want = None if options.get("state") == "absent" else text
    if now == want:
        return False, "", {"path": path}
    if not check:
        if want is None:
            os.remove(path)
        else:
            with open(path, "w", encoding="utf-8", newline="") as f:
                f.write(want)
    done = "deleted" if want is None else "created" if now is None else "changed"
    return True, f"{done} {path}", {"path": path}


def plain(value):
    if value is None:
        return ""
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, (list, dict)):
        raise ValueError("it has to be a simple value")
    return value


def read(text):  # a number stays as it was written
    return json.loads(text, parse_int=str, parse_float=str)


def flag(text):
    return {"true": True, "false": False}[text]


def size(text):
    number, unit = re.fullmatch(r"(\d+(?:\.\d+)?)\s*([KMGT])(?:I?B)?", text.strip().upper()).groups()
    total = float(number) * 1024 ** ("KMGT".index(unit) + 1)
    if total >= 2**62:
        raise ValueError("too big")
    return int(total)


def many(text):
    if text.strip().startswith("["):
        return [plain(x) for x in read(text)]
    return [x.strip() for x in text.split(",")]


def group(text):
    return {name: plain(value) for name, value in read(text).items()}


def options(given, check):
    data, bad = {}, []
    for name, kind in {"text": str, "number": int, "flag": flag, "size": size, "list": many, "map": group}.items():
        if given.get(name, "") == "":
            continue
        try:
            data[name] = kind(given[name])
        except Exception:
            bad.append(f"{name}: {given[name]!r} is wrong")
    if bad:
        raise ValueError(", ".join(bad))
    return False, "", data


def talk(given, check):
    print(given.get("say", ""), end="")
    progress("copying", percent=40)
    progress("almost done")
    if given.get("fail"):
        raise ValueError(given["fail"])
    return False, "", {}


id = 1
try:
    request = json.load(sys.stdin)
    id = request.get("id", 1)
    if request["method"] != "run":
        raise ValueError(f"this module does not know the method {request['method']!r}")
    asked = request["params"]
    part = {"file": file, "options": options, "talk": talk}[asked.get("part", "file")]
    changed, message, data = part(asked["params"], asked["check"])
except Exception as why:
    say({"id": id, "error": {"code": 1, "message": str(why) or "it failed"}})
    sys.exit(1)
say({"id": id, "result": {"changed": changed, "message": message, "data": data}})
