#!/usr/bin/env python3
"""Normalize core's OpenAPI 3.1 document to 3.0 for oapi-codegen.

kin-openapi (behind oapi-codegen v2) reads the 3.0 shapes. Two 3.1-isms
appear in core's document: exclusiveMinimum/exclusiveMaximum as numbers
instead of the 3.0 boolean flag, and pydantic's Optional as
anyOf: [schema, {type: "null"}] instead of 3.0's nullable: true. This
rewrites those forms, namespaces the enums in NAMESPACED, drops properties that can
only be null, and gives Core's error responses one JSON Problem schema so generated
parsers accept problem+json.
Wire values and validation constraints are unchanged.

Usage: normalize.py <openapi.json> <openapi-3.0.json>
"""

from __future__ import annotations

import json
import sys


def _strip_null_branches(node: dict) -> None:
    """Drop {type: "null"} branches from anyOf/oneOf (pydantic's Optional);
    a single remaining branch collapses with nullable: true, several remain
    as a list marked nullable."""
    for key in ("anyOf", "oneOf"):
        branches = node.get(key)
        if not isinstance(branches, list):
            continue
        kept = [b for b in branches if not (isinstance(b, dict) and b.get("type") == "null")]
        if len(kept) == len(branches):
            continue
        if len(kept) == 1 and isinstance(kept[0], dict):
            del node[key]
            if set(kept[0]) == {"$ref"}:
                # a bare $ref: 3.0 ignores nullable as its sibling, so the null
                # would silently vanish (a required nullable enum decoded as its
                # zero value) — wrap the ref so the flag survives
                node["allOf"] = [kept[0]]
            else:
                node.update(kept[0])
        else:
            node[key] = kept
        node["nullable"] = True


def _drop_null_only_properties(node: dict) -> None:
    """Drop a property whose schema is only {type: "null"} (pydantic's `x: None`): it carries no
    value, and oapi-codegen has no Go type for it. Core reserves such a field until it fills it."""
    properties = node.get("properties")
    if not isinstance(properties, dict):
        return
    for name in [n for n, schema in properties.items() if isinstance(schema, dict) and schema.get("type") == "null"]:
        del properties[name]
        if isinstance(node.get("required"), list) and name in node["required"]:
            node["required"].remove(name)


def normalize(node: object) -> None:
    if isinstance(node, dict):
        _drop_null_only_properties(node)
        for key in ("exclusiveMinimum", "exclusiveMaximum"):
            value = node.get(key)
            if isinstance(value, (int, float)):
                bound = "minimum" if key == "exclusiveMinimum" else "maximum"
                node[bound] = value if bound in node else value
                node[key] = True
        _strip_null_branches(node)
        for value in node.values():
            normalize(value)
    elif isinstance(node, list):
        for item in node:
            normalize(item)


def normalize_problems(spec: dict) -> None:
    """Use one JSON schema so oapi-codegen accepts problem+json, including charset parameters."""
    problem = {"schema": {"$ref": "#/components/schemas/Problem"}}
    for path in spec.get("paths", {}).values():
        for operation in path.values():
            if not isinstance(operation, dict):
                continue
            for status, response in operation.get("responses", {}).items():
                if str(status).isdigit() and 400 <= int(status) < 600:
                    response["content"] = {"application/json": problem}


def normalize_file_downloads(spec: dict) -> None:
    """Treat multi-format file downloads (e.g. GET /v1/reports/{order_id}/file) as raw bytes:
    core declares the file's media types side by side (application/json, an object, beside
    text/* strings) and serves the one the build asked for, so no single generated type fits.
    The caller decodes the bytes (DecodeReportView decodes a JSON view strictly)."""
    for path in spec.get("paths", {}).values():
        for operation in path.values():
            if not isinstance(operation, dict):
                continue
            ok = operation.get("responses", {}).get("200")
            if not isinstance(ok, dict):
                continue
            content = ok.get("content")
            if (
                isinstance(content, dict)
                and len(content) > 1
                and any(media_type.startswith("text/") for media_type in content)
                and all(
                    isinstance(media, dict)
                    and media.get("schema") in ({"type": "string"}, {"type": "object"})
                    for media in content.values()
                )
            ):
                ok["content"] = {
                    "application/octet-stream": {"schema": {"type": "string", "format": "binary"}}
                }


# Enums whose constants carry their type name, so a value shared with another enum never renames
# existing constants (SourceType beside SourceChannel; RunOrderReason's not_found, bad_request;
# FindingSort's severity beside the Severity type itself; ExecutivePanel's pqc beside the pqc
# view name; ReportFormat's bare html and csv, before any other enum takes them; Ecosystem's,
# which lost their prefix when core's enums stopped sharing a value with it; Validity's
# confirmed beside ReviewItemStatus and ValidationVerdict, whose naming oapi-codegen flipped
# when the impact schemas joined the spec; ReviewItemStatus's, which lost their prefix when
# core's enums stopped sharing its values).
NAMESPACED = (
    "Ecosystem",
    "SourceType",
    "RunOrderReason",
    "FindingSort",
    "FindingExposure",
    "SortDirection",
    "ExecutivePanel",
    "ReportFormat",
    "Validity",
    "ReviewItemStatus",
)

# The same pinning for an enum declared inline on a property: (schema, property, the type name
# oapi-codegen gives it). CvssChallenge.status shares awaiting_signoff with ReviewCaseKind,
# whose bare constant names oapi-codegen prefixed when the challenged vector joined the spec.
# Core 66b32b66 moved it to a ChallengeStatus component; it is inlined so the type keeps its name.
# CSAF's relationship categories would otherwise get bare names (InstalledOn, …) that rename as
# soon as another enum shares a value.
NAMESPACED_PROPERTIES = (
    ("CvssChallenge", "status", "CvssChallengeStatus"),
    ("CvssProductRelationship", "category", "CvssProductRelationshipCategory"),
)


def _references(node: object, ref: str) -> int:
    if isinstance(node, dict):
        return (node.get("$ref") == ref) + sum(_references(value, ref) for value in node.values())
    if isinstance(node, list):
        return sum(_references(item, ref) for item in node)
    return 0


def namespace_properties(spec: dict) -> None:
    """Pin each NAMESPACED_PROPERTIES enum's constant names; an enum component only that property
    references is inlined first. Refuse one that is gone or shared."""
    schemas = spec["components"]["schemas"]
    for owner, prop, name in NAMESPACED_PROPERTIES:
        properties = schemas.get(owner, {}).get("properties", {})
        schema = properties.get(prop)
        ref = schema.get("$ref") if isinstance(schema, dict) else None
        if isinstance(ref, str) and ref.startswith("#/components/schemas/"):
            component = ref.removeprefix("#/components/schemas/")
            if _references(spec, ref) != 1:
                raise SystemExit(f"normalize: namespaced enum {owner}.{prop} is {component}, referenced elsewhere")
            schema = properties[prop] = dict(schemas.pop(component, {}))
        if not isinstance(schema, dict) or "enum" not in schema:
            raise SystemExit(f"normalize: namespaced enum {owner}.{prop} is gone from core's spec")
        schema["x-enum-varnames"] = [name + _camel(value) for value in schema["enum"]]


# Problem responses core stopped declaring, kept so their generated JSON<status> fields stay: a
# consumer compiles against them, and the field is simply nil when core never answers that status.
# (path, method, status). POST /v1/reports answered 409 for a failed build until core 03effb74.
RETIRED_RESPONSES = (("/v1/reports", "post", "409"),)


def keep_retired_responses(spec: dict) -> None:
    """Restore each retired Problem response; refuse a stale entry so the table only shrinks."""
    for path, method, status in RETIRED_RESPONSES:
        operation = spec.get("paths", {}).get(path, {}).get(method)
        if not isinstance(operation, dict):
            raise SystemExit(f"normalize: retired response {method.upper()} {path} {status}: the operation is gone")
        responses = operation.setdefault("responses", {})
        if status in responses:
            raise SystemExit(f"normalize: retired response {method.upper()} {path} {status} is declared again; drop it")
        responses[status] = {"description": "Problem"}


# Optional nullable properties oapi-codegen would encode as an explicit null (it drops omitempty
# for nullable fields): (schema, property). Each is optional in core's spec with null as its
# absent value, so omitting the null is the same value. TriageItem.stated (traust-core#582) would
# otherwise add "stated":null to every prepared triage item a consumer re-encodes.
OMIT_NULL = (("TriageItem", "stated"),)


def omit_nulls(spec: dict) -> None:
    """Mark each OMIT_NULL property x-omitempty; refuse one that is gone, required, or not nullable."""
    for owner, prop in OMIT_NULL:
        schema = spec.get("components", {}).get("schemas", {}).get(owner, {})
        node = schema.get("properties", {}).get(prop)
        if not isinstance(node, dict) or not node.get("nullable"):
            raise SystemExit(f"normalize: omit-null property {owner}.{prop} is gone or no longer nullable")
        if prop in schema.get("required", []):
            raise SystemExit(f"normalize: omit-null property {owner}.{prop} is required; it must be sent")
        node["x-omitempty"] = True


def _camel(value: str) -> str:
    return "".join(part.title() for part in value.replace("-", "_").split("_"))


def main(argv: list[str]) -> int:
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    with open(argv[1], encoding="utf-8") as handle:
        spec = json.load(handle)
    normalize(spec)
    omit_nulls(spec)
    keep_retired_responses(spec)
    normalize_problems(spec)
    normalize_file_downloads(spec)
    for name in NAMESPACED:
        schema = spec["components"]["schemas"].get(name)
        if schema is None:
            # A namespaced enum gone from the spec means its pinned constant names silently
            # revert to oapi-codegen's bare ones — a consumer-breaking rename. Refuse instead.
            raise SystemExit(f"normalize: namespaced enum {name} is gone from core's spec")
        schema["x-enum-varnames"] = [name + _camel(value) for value in schema["enum"]]
    namespace_properties(spec)
    spec["openapi"] = "3.0.3"
    with open(argv[2], "w", encoding="utf-8") as handle:
        json.dump(spec, handle, indent=2)
        handle.write("\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
