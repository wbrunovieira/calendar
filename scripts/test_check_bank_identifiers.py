import os
import subprocess
import sys
import tempfile
import unittest

from check_bank_identifiers import find_identifiers


class FindIdentifiers(unittest.TestCase):
    def test_reports_account_numbers_with_their_line(self):
        # Assembled at runtime so this file passes its own check.
        account = "98765" + "432-1"
        self.assertEqual(find_identifiers(f"ok\nName: {account},"), [(2, "account number")])

    def test_reports_cpf_and_cnpj(self):
        cpf = "529.982" + ".247-25"
        cnpj = "11.222.333" + "/0001-81"
        self.assertEqual(find_identifiers(cpf), [(1, "CPF")])
        self.assertEqual(find_identifiers(cnpj), [(1, "CNPJ")])

    def test_ignores_obvious_placeholders(self):
        for text in ("12345678-9", "00000000-0", "00.000.000/0001-00", "12.345.678/0001-90"):
            self.assertEqual(find_identifiers(text), [], text)

    def test_ignores_uuids_dates_and_versions(self):
        for text in (
            "73567965-1f0b-4d2e-868a-b1cfdc05fbbd",
            "95b71fc6-e4c2-494d-8444-020020020939",
            "2026-11-10",
            "1234-5",
            "20261012165222-1-x",
        ):
            self.assertEqual(find_identifiers(text), [], text)


class ScanRepository(unittest.TestCase):
    ACCOUNT = "98765" + "432-1"

    def scan(self, files):
        script = os.path.join(os.path.dirname(os.path.abspath(__file__)), "check_bank_identifiers.py")
        with tempfile.TemporaryDirectory() as repo:
            for name, data in files.items():
                with open(os.path.join(repo, name), "wb") as handle:
                    handle.write(data)
            subprocess.run(["git", "init", "-q"], cwd=repo, check=True)
            subprocess.run(["git", "add", "-A"], cwd=repo, check=True)
            return subprocess.run([sys.executable, script], cwd=repo, capture_output=True, text=True)

    def test_passes_a_clean_repository(self):
        result = self.scan({"a.md": b"12345678-9", "image.png": b"\x89PNG\0" + self.ACCOUNT.encode()})
        self.assertEqual((result.returncode, result.stdout), (0, ""))

    def test_fails_without_ever_printing_the_value(self):
        for encoding in ("utf-8", "latin-1", "utf-16"):
            with self.subTest(encoding):
                result = self.scan({"notes.md": f"cartão\n{self.ACCOUNT}\n".encode(encoding)})
                self.assertEqual(result.returncode, 1)
                self.assertIn("notes.md:2: looks like a real account number", result.stdout)
                self.assertNotIn(self.ACCOUNT, result.stdout + result.stderr)

    def test_fails_on_a_file_name_without_printing_it(self):
        result = self.scan({f"extrato {self.ACCOUNT}.csv": self.ACCOUNT.encode()})
        self.assertEqual(result.returncode, 1)
        self.assertNotIn(self.ACCOUNT, result.stdout + result.stderr)


if __name__ == "__main__":
    unittest.main()
