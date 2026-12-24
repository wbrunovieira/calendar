#!/usr/bin/env python3
"""Fails when a tracked file contains what looks like a real bank account, CPF or CNPJ.

This repository is public, and real account numbers have been committed to it more than once.
Use a placeholder from PLACEHOLDERS in tests and docs. Matches are reported by file and line
only: CI logs are public too, so the value itself is never printed.

A safety net, not a proof: it knows only the punctuated formats below, not bare digits.
"""

import re
import subprocess
import sys

PATTERNS = {
    "account number": re.compile(r"(?<![\w.-])\d{6,12}-\d(?![\w-])"),
    "CPF": re.compile(r"(?<![\w.-])\d{3}\.\d{3}\.\d{3}-\d{2}(?![\w-])"),
    "CNPJ": re.compile(r"(?<![\w.-])\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}(?![\w-])"),
}
PLACEHOLDERS = {
    "12345678-9",
    "00000000-0",
    "00.000.000/0000-00",
    "00.000.000/0001-00",
    "12.345.678/0001-90",
    "000.000.000-00",
}
SKIPPED = ("package-lock.json", "go.sum")


def find_identifiers(text):
    return [
        (number, kind)
        for number, line in enumerate(text.splitlines(), 1)
        for kind, pattern in PATTERNS.items()
        for match in pattern.findall(line)
        if match not in PLACEHOLDERS
    ]


def decode(data):
    """Bank exports are often Latin-1 or UTF-16, so those must not be skipped as binary."""
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        return data.decode("utf-16", errors="replace")
    if b"\0" in data:
        return ""  # binary
    return data.decode("utf-8", errors="replace")


def main():
    files = subprocess.run(["git", "ls-files", "-z"], capture_output=True, check=True).stdout
    found = False
    for name in filter(None, files.decode().split("\0")):
        if find_identifiers(name):
            found = True
            print("A tracked file has what looks like a real identifier in its name.")
            continue  # reporting its contents would print the name
        if name.endswith(SKIPPED):
            continue
        try:
            with open(name, "rb") as handle:
                text = decode(handle.read())
        except (FileNotFoundError, IsADirectoryError):
            continue  # deleted, or a submodule
        for number, kind in find_identifiers(text):
            found = True
            print(f"{name}:{number}: looks like a real {kind}")
    if found:
        print("Replace it with a placeholder listed in scripts/check_bank_identifiers.py.")
    return int(found)


if __name__ == "__main__":
    sys.exit(main())
