"""Standard library only. The supplied cases fit without token truncation."""
from io import BytesIO
import json
from pathlib import Path
import unittest
from unittest.mock import patch

import model


class Tokens:
    def encode(self, text, add_special_tokens):
        assert not add_special_tokens
        return text.split()

    def decode(self, ids):
        return " ".join(ids)

    def apply_chat_template(self, messages, **options):
        assert options == dict(tokenize=False, enable_thinking=False, add_generation_prompt=True)
        assert messages[0] == {"role": "system", "content": model.SYSTEM}
        assert messages[1]["role"] == "user"
        return messages[1]["content"] + "\nassistant\n"


class Parity(unittest.TestCase):
    def test_prompt(self):
        fixture = json.loads(Path(__file__).with_name("parity.json").read_text())
        self.assertEqual(model.SYSTEM, fixture["system"])
        self.assertEqual(len(fixture["examples"]), 40)
        for case in fixture["examples"]:
            self.assertEqual(model.message(case["facts"], case["job"], Tokens()), case["user"])
            self.assertEqual(model.prompt(dict(case["job"], facts=case["facts"]), Tokens()),
                             {"prompt_token_ids": (case["user"] + "\nassistant\nGrade: ").split()})
        for case in fixture["shares_to_grade"]:
            self.assertAlmostEqual(model.grade(case["shares"]), case["grade"])
        long = dict(fixture["examples"][0]["job"], text=" ".join(map(str, range(2100))))
        self.assertIn("1499 1600", model.message("facts", long, Tokens()))

    def test_pins(self):
        self.assertEqual(len(model.PINS), 7)
        self.assertTrue(
            model.PINS["adapter_model.safetensors"].startswith("0ed7ecdb")
            and model.PINS["adapter_config.json"].startswith("a803aa15")
        )
        for digest in model.PINS.values():
            self.assertRegex(digest, r"^[a-f0-9]{64}$")
        with patch.object(Path, "open", return_value=BytesIO(b"wrong weights")):
            with self.assertRaises(ValueError):
                model.verify(Path("base"), Path("adapter"))
        with self.assertRaises(FileNotFoundError):
            model.verify(Path("missing"), Path("missing"))


if __name__ == "__main__":
    unittest.main()
