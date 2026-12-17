import unittest

from normalize import (
    NAMESPACED_PROPERTIES,
    OMIT_NULL,
    RETIRED_RESPONSES,
    keep_retired_responses,
    namespace_properties,
    normalize,
    normalize_problems,
    omit_nulls,
)


class ProblemNormalizationTest(unittest.TestCase):
    def test_error_media_share_one_typed_problem_schema(self):
        success = {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/RunOrder"}}}}
        spec = {
            "paths": {
                "/v1/orders/start": {
                    "post": {
                        "responses": {
                            "200": success,
                            "401": {
                                "description": "Unauthorized",
                                "content": {
                                    "application/json": {"schema": {"$ref": "#/components/schemas/Problem"}},
                                    "application/problem+json": {},
                                },
                            },
                            "422": {
                                "content": {
                                    "application/json": {"schema": {"$ref": "#/components/schemas/HTTPValidationError"}}
                                }
                            },
                        }
                    }
                }
            }
        }
        normalize_problems(spec)
        responses = spec["paths"]["/v1/orders/start"]["post"]["responses"]
        self.assertIs(responses["200"], success)
        self.assertEqual(responses["401"]["description"], "Unauthorized")
        for status in ("401", "422"):
            self.assertEqual(
                responses[status]["content"],
                {"application/json": {"schema": {"$ref": "#/components/schemas/Problem"}}},
            )



class NullOnlyPropertyTest(unittest.TestCase):
    def test_a_property_that_can_only_be_null_is_dropped(self):
        schema = {
            "type": "object",
            "properties": {
                "publisher": {"anyOf": [{"$ref": "#/components/schemas/CvssPublisher"}, {"type": "null"}]},
                "product_scope": {"type": "null", "title": "Product Scope"},
                "reserved": {"type": "null"},
            },
            "required": ["publisher", "reserved"],
        }
        normalize(schema)
        self.assertEqual(sorted(schema["properties"]), ["publisher"])
        self.assertEqual(schema["required"], ["publisher"])
        self.assertTrue(schema["properties"]["publisher"]["nullable"])

    def test_a_nullable_property_stays(self):
        schema = {"type": "object", "properties": {"score": {"anyOf": [{"type": "string"}, {"type": "null"}]}}}
        normalize(schema)
        self.assertEqual(schema["properties"]["score"], {"type": "string", "nullable": True})



class RetiredResponseTest(unittest.TestCase):
    def spec(self, responses: dict) -> dict:
        return {"paths": {path: {method: {"responses": dict(responses)}} for path, method, _ in RETIRED_RESPONSES}}

    def test_a_retired_problem_response_is_restored_as_a_problem(self):
        spec = self.spec({"202": {"description": "Accepted"}})
        keep_retired_responses(spec)
        normalize_problems(spec)
        for path, method, status in RETIRED_RESPONSES:
            self.assertEqual(
                spec["paths"][path][method]["responses"][status]["content"],
                {"application/json": {"schema": {"$ref": "#/components/schemas/Problem"}}},
            )

    def test_a_response_declared_again_is_refused(self):
        path, method, status = RETIRED_RESPONSES[0]
        with self.assertRaisesRegex(SystemExit, "declared again"):
            keep_retired_responses(self.spec({status: {"description": "Conflict"}}))

    def test_a_vanished_operation_is_refused(self):
        with self.assertRaisesRegex(SystemExit, "the operation is gone"):
            keep_retired_responses({"paths": {}})



class OmitNullTest(unittest.TestCase):
    def spec(self, prop: dict, required: list[str]) -> dict:
        owner, name = OMIT_NULL[0]
        return {"components": {"schemas": {owner: {"properties": {name: prop}, "required": required}}}}

    def test_an_optional_nullable_property_is_marked_omitempty(self):
        spec = self.spec({"anyOf": [{"type": "array", "items": {}}, {"type": "null"}]}, ["finding"])
        normalize(spec)
        omit_nulls(spec)
        owner, name = OMIT_NULL[0]
        self.assertTrue(spec["components"]["schemas"][owner]["properties"][name]["x-omitempty"])

    def test_a_required_property_is_refused(self):
        owner, name = OMIT_NULL[0]
        spec = self.spec({"type": "array", "nullable": True}, [name])
        with self.assertRaisesRegex(SystemExit, "is required"):
            omit_nulls(spec)

    def test_a_property_no_longer_nullable_is_refused(self):
        spec = self.spec({"type": "array"}, [])
        with self.assertRaisesRegex(SystemExit, "no longer nullable"):
            omit_nulls(spec)


class NamespacedPropertyTest(unittest.TestCase):
    owner, prop, name = NAMESPACED_PROPERTIES[0]

    def spec(self, status: dict, **schemas: dict) -> dict:
        # every pinned property present, the one under test as given
        pinned = {owner: {"properties": {prop: {"type": "string", "enum": ["x"]}}} for owner, prop, _ in NAMESPACED_PROPERTIES}
        pinned[self.owner]["properties"][self.prop] = status
        return {"components": {"schemas": {**pinned, **schemas}}}

    def status(self, spec: dict) -> dict:
        return spec["components"]["schemas"][self.owner]["properties"][self.prop]

    def test_an_inline_enum_keeps_its_namespaced_names(self):
        spec = self.spec({"type": "string", "enum": ["applied", "awaiting_signoff"]})
        namespace_properties(spec)
        self.assertEqual(self.status(spec)["x-enum-varnames"], [self.name + "Applied", self.name + "AwaitingSignoff"])
        category = spec["components"]["schemas"]["CvssProductRelationship"]["properties"]["category"]
        self.assertEqual(category["x-enum-varnames"], ["CvssProductRelationshipCategoryX"])

    def test_an_enum_core_moved_to_a_component_is_inlined_under_the_same_names(self):
        # core 66b32b66 names it ChallengeStatus; inlining keeps the generated type CvssChallengeStatus
        component = {"type": "string", "enum": ["applied", "awaiting_signoff", "awaiting_base"], "description": "why"}
        spec = self.spec({"$ref": "#/components/schemas/ChallengeStatus"}, ChallengeStatus=component)
        namespace_properties(spec)
        self.assertNotIn("ChallengeStatus", spec["components"]["schemas"])
        self.assertEqual(self.status(spec)["enum"], ["applied", "awaiting_signoff", "awaiting_base"])
        self.assertEqual(self.status(spec)["description"], "why")
        self.assertEqual(
            self.status(spec)["x-enum-varnames"],
            [self.name + "Applied", self.name + "AwaitingSignoff", self.name + "AwaitingBase"],
        )

    def test_a_component_another_schema_references_is_refused(self):
        component = {"type": "string", "enum": ["applied"]}
        spec = self.spec(
            {"$ref": "#/components/schemas/ChallengeStatus"},
            ChallengeStatus=component,
            Other={"properties": {"status": {"$ref": "#/components/schemas/ChallengeStatus"}}},
        )
        with self.assertRaisesRegex(SystemExit, "referenced elsewhere"):
            namespace_properties(spec)

    def test_a_component_that_is_not_an_enum_is_refused(self):
        spec = self.spec({"$ref": "#/components/schemas/ChallengeStatus"}, ChallengeStatus={"type": "string"})
        with self.assertRaisesRegex(SystemExit, "is gone"):
            namespace_properties(spec)

    def test_a_property_gone_from_the_spec_is_refused(self):
        spec = self.spec({})
        del spec["components"]["schemas"][self.owner]["properties"][self.prop]
        with self.assertRaisesRegex(SystemExit, "is gone"):
            namespace_properties(spec)


if __name__ == "__main__":
    unittest.main()
