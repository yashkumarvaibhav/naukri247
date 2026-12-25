"""Run by meaning_test.go, or: python3 -I test_recipe.py"""

import json
import math
import os
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
sys.dont_write_bytecode = True
import fit_table
import recipe

POSTING = """About Acme
Acme was started by two friends and loves dogs.

About the role
You will build our billing service.
• Design REST APIs in Go

Requirements
- 3+ years with Go and PostgreSQL
- We are an equal opportunity employer.

Nice to have
- Kafka

Benefits
- Free lunch and a gym
"""


class RecipeTest(unittest.TestCase):
    def test_job_text_keeps_the_work_and_drops_the_company(self):
        self.assertEqual(
            recipe.job_text(" Backend Engineer ", POSTING),
            "Backend Engineer. You will build our billing service. Design REST APIs in Go."
            " 3+ years with Go and PostgreSQL.",
        )

    def test_a_posting_without_headings_uses_its_opening_text(self):
        self.assertEqual(recipe.job_text("Tester", "Tests web shops for a bank."), "Tester. Tests web shops for a bank. ")
        self.assertEqual(recipe.job_text("Tester", ""), "Tester.  ")

    def test_long_parts_are_cut_so_requirements_always_fit(self):
        text = "Responsibilities\n" + "Build things.\n" * 500 + "Requirements\nKnows Go.\n"
        built = recipe.job_text("Engineer", text)
        self.assertTrue(built.endswith(" Knows Go."))
        self.assertLess(len(built), 1500)

    def test_profile_text_has_only_fields_and_skills(self):
        text = recipe.profile_text(["security", "backend"], ["SIEM", "Go"])
        self.assertEqual(text, recipe.QUERY + "cybersecurity, backend development. Skills: SIEM, Go")
        self.assertEqual(recipe.profile_text([], ["Go"]), recipe.QUERY + "Skills: Go")
        self.assertEqual(recipe.profile_text(["qa_test"], []), recipe.QUERY + "software testing and QA")

    def test_every_role_of_the_site_has_a_field_name(self):
        catalog = os.path.join(HERE, "..", "..", "..", "api", "src", "main", "resources", "profile-catalog.json")
        with open(catalog, encoding="utf-8") as file:
            roles = {role["id"] for role in json.load(file)["roles"]}
        self.assertEqual(roles, set(recipe.FIELDS))

    def test_one_byte_per_number_keeps_the_direction(self):
        numbers = [math.sin(i * i) for i in range(recipe.SIZE)]
        packed = [b - 256 if b > 127 else b for b in recipe.pack(numbers)]
        self.assertEqual(max(map(abs, packed)), 127)
        dot = sum(a * b for a, b in zip(numbers, packed))
        self.assertGreater(dot / math.sqrt(sum(a * a for a in numbers) * sum(b * b for b in packed)), 0.9999)
        for broken in ([0.0] * recipe.SIZE, [float("nan")] * recipe.SIZE, [1.0], [float("inf")] + [0.0] * 383):
            with self.assertRaises(ValueError):
                recipe.pack(broken)

    def test_the_refit_accepts_only_real_numbers_at_the_limits(self):
        nan = float("nan")
        for mean, lowest, good in ((0.98, 0.96, True), (0.9799, 0.97, False), (0.99, 0.9599, False),
                                   (nan, 0.97, False), (0.99, nan, False)):
            self.assertEqual(fit_table.close_enough({"mean": mean, "lowest_5_percent": lowest}), good)


if __name__ == "__main__":
    unittest.main()
