# -*- coding: utf-8 -*-
"""Classifica contas do Antigravity: parceria (só Hydrogen) vs completa."""
import base64, ctypes, json, subprocess, sys, time
from pathlib import Path

from cryptography.hazmat.primitives.ciphers.aead import AESGCM

AGY = r"C:\Users\trcnologia\AppData\Local\agy\bin\agy.exe"
VAULT = r"C:\Users\trcnologia\AppData\Roaming\orca\antigravity-accounts\vault"
LOCAL_STATE = r"C:\Users\trcnologia\AppData\Roaming\orca\Local State"
TARGET = "gemini:antigravity"
TYPE_GENERIC = 1

class DATA_BLOB(ctypes.Structure):
    _fields_ = [("cbData", ctypes.c_ulong), ("pbData", ctypes.POINTER(ctypes.c_char))]

class CREDENTIAL(ctypes.Structure):
    _fields_ = [
        ("Flags", ctypes.c_int), ("Type", ctypes.c_int),
        ("TargetName", ctypes.c_wchar_p), ("Comment", ctypes.c_wchar_p),
        ("LastWritten", ctypes.c_int64), ("CredentialBlobSize", ctypes.c_int),
        ("CredentialBlob", ctypes.c_void_p), ("Persist", ctypes.c_int),
        ("AttributeCount", ctypes.c_int), ("Attributes", ctypes.c_void_p),
        ("TargetAlias", ctypes.c_wchar_p), ("UserName", ctypes.c_wchar_p),
    ]

def dpapi_unprotect(data: bytes) -> bytes:
    inb = DATA_BLOB(len(data), ctypes.cast(ctypes.create_string_buffer(data), ctypes.POINTER(ctypes.c_char)))
    out = DATA_BLOB()
    if not ctypes.windll.crypt32.CryptUnprotectData(ctypes.byref(inb), None, None, None, None, 0, ctypes.byref(out)):
        raise OSError("CryptUnprotectData failed")
    res = ctypes.string_at(out.pbData, out.cbData)
    ctypes.windll.kernel32.LocalFree(out.pbData)
    return res

def read_vault():
    ls = json.loads(Path(LOCAL_STATE).read_text(encoding="utf-8"))
    blob = base64.b64decode(ls["os_crypt"]["encrypted_key"])[5:]
    key = dpapi_unprotect(blob)
    raw = Path(VAULT).read_bytes()
    data = json.loads(AESGCM(key).decrypt(raw[3:15], raw[15:], None).decode("utf-8"))
    return data

def cred_read():
    p = ctypes.c_void_p()
    if not ctypes.windll.advapi32.CredReadW(TARGET, TYPE_GENERIC, 0, ctypes.byref(p)):
        return None, None
    c = ctypes.cast(p, ctypes.POINTER(CREDENTIAL)).contents
    buf = ctypes.string_at(c.CredentialBlob, c.CredentialBlobSize)
    meta = dict(Flags=c.Flags, Type=c.Type, TargetName=c.TargetName, Comment=c.Comment,
                Persist=c.Persist, TargetAlias=c.TargetAlias, UserName=c.UserName)
    ctypes.windll.advapi32.CredFree(p)
    return buf.decode("utf-8"), meta

def cred_write(text: str, meta):
    b = text.encode("utf-8")
    blob = ctypes.create_string_buffer(b)
    c = CREDENTIAL()
    c.Flags = meta["Flags"]; c.Type = meta["Type"]; c.TargetName = meta["TargetName"]
    c.Comment = meta["Comment"]; c.CredentialBlobSize = len(b)
    c.CredentialBlob = ctypes.cast(blob, ctypes.c_void_p)
    c.Persist = meta["Persist"]; c.AttributeCount = 0; c.Attributes = None
    c.TargetAlias = meta["TargetAlias"]; c.UserName = meta["UserName"]
    if not ctypes.windll.advapi32.CredWriteW(ctypes.byref(c), 0):
        raise OSError("CredWriteW failed")

def run_models():
    try:
        r = subprocess.run([AGY, "models"], capture_output=True, text=True, timeout=60, stdin=subprocess.DEVNULL)
        out = (r.stdout or "") + (r.stderr or "")
    except Exception as e:
        return [], f"ERRO: {e}"
    if "Error:" in out:
        line = [l for l in out.splitlines() if "Error" in l]
        return [], (line[0][:120] if line else "ERRO")
    ids = []
    for line in out.splitlines():
        line = line.strip()
        if not line or line.startswith("Fetching") or line.startswith("Usage") or line.startswith("Flags"):
            continue
        parts = line.split("\t")
        if len(parts) >= 2 and parts[0] and " " not in parts[0]:
            ids.append(parts[0])
    return ids, None

FAMILIES = [
    ("neon", "gemini-4-neon"), ("carbon", "gemini-4-carbon"), ("hydrogen", "gemini-4-hydrogen"),
    ("orchestrator", "gemini-pro-orchestrator"), ("opus", "claude-opus"), ("sonnet", "claude-sonnet"),
]

def classify(ids):
    fams = [name for name, pref in FAMILIES if any(i.startswith(pref) for i in ids)]
    if not ids:
        return "falha", fams
    if fams == ["hydrogen"] or (len(fams) <= 1 and "hydrogen" in fams):
        return "parceria", fams
    return "completa", fams

def main():
    vault = read_vault()
    accounts = vault["accounts"]
    orig_text, orig_meta = cred_read()
    if orig_text is None:
        print("ERRO: nao li o WinCred atual"); sys.exit(1)
    Path("C:/Users/trcnologia/Desktop/LegoLoop/_backup_wincred_antes_classificacao.json").write_text(orig_text, encoding="utf-8")
    print("ORIGINAL =", json.loads(orig_text).get("id_token_email"))
    print("CONTAS =", len(accounts))
    print()
    results = []
    try:
        for a in accounts:
            email = a.get("email")
            cred = a.get("credentials", "")
            try:
                cred_write(cred, orig_meta)
            except Exception as e:
                results.append((email, "falha gravar", [], str(e)[:60])); print(email, "FALHA_GRAVAR", e); continue
            ids, err = run_models()
            cls, fams = classify(ids)
            results.append((email, cls, fams, err or ""))
            print("%-40s %-10s %2d modelos  %-28s %s" % (email, cls, len(ids), ",".join(fams), err or ""))
    finally:
        cred_write(orig_text, orig_meta)
        print()
        print("RESTAURADO =", json.loads(orig_text).get("id_token_email"))
    print()
    print("RESUMO")
    par = [r[0] for r in results if r[1] == "parceria"]
    com = [r[0] for r in results if r[1] == "completa"]
    fal = [r[0] for r in results if r[1] not in ("parceria", "completa")]
    print("PARCERIA (so Hydrogen):", len(par)); [print("  -", e) for e in par]
    print("COMPLETA:", len(com)); [print("  -", e) for e in com]
    print("FALHA:", len(fal)); [print("  -", e) for e in fal]

if __name__ == "__main__":
    main()
