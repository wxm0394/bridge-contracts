#!/usr/bin/env python3
"""Validate fixtures against schemas; fail loud on drift."""
import json, sys, pathlib
from jsonschema import Draft202012Validator
root = pathlib.Path(__file__).resolve().parent.parent
failed = False
for name in ["offers", "probe-evidence", "lifecycle-event"]:
    schema = json.load(open(root / f"schema/{name}.schema.json"))
    fixture = json.load(open(root / f"fixtures/{name}.json"))
    errors = list(Draft202012Validator(schema).iter_errors(fixture))
    print(name, "OK" if not errors else "FAIL")
    for e in errors:
        print(" ", list(e.path), e.message)
        failed = True
sys.exit(1 if failed else 0)
