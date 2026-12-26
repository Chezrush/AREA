#!/usr/bin/env python3
"""Tests of check-env.py on a small repository. Run it from anywhere."""

import importlib.util
import tempfile
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("check_env", Path(__file__).with_name("check-env.py"))
check_env = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check_env)

FILES = {
    ".env.example": "# Port of the product.\nHTTP_PORT=8080\n\n# Local development only.\nDB_PASSWORD=dev\n\n# Traces.\nOTEL_ENDPOINT=\n",
    "compose.yaml": 'a: "${HTTP_PORT:-8080}:80"\nb: ${DB_PASSWORD:?set it}\nc: $${INSIDE}\n# ${COMMENTED}\nd: ${COMPOSE_PROJECT_NAME}\n',
    "server/cmd/gateway/main.go": 'type c struct {\n\tAddr string `env:"HTTP_ADDR" envDefault:":80"`\n}\n',
    "server/cmd/gateway/.env.example": "# Listen address.\nGATEWAY_HTTP_ADDR=:80\n",
    "server/cmd/connector/main.go": 'var o = Options{EnvPrefix: "CONNECTOR_"}\n',
    "server/cmd/connector/.env.example": "# Log level.\nCONNECTOR_LOG_LEVEL=info\n\n# Application at the provider.\nGITHUB_CLIENT_ID=\nGITHUB_CLIENT_SECRET=\n",
    "server/internal/platform/service/service.go": 'type o struct {\n\tLevel string `env:"LOG_LEVEL"`\n}\nvar t = os.Getenv("OTEL_ENDPOINT")\n',
    "server/internal/connector/providers/github/manifest.yaml": "auth:\n  client_id_env: GITHUB_CLIENT_ID\n  client_secret_env: GITHUB_CLIENT_SECRET\n",
    "web/.env.example": "# API.\nAPI_TARGET=http://localhost\n",
    "web/vite.config.ts": "const t = env.API_TARGET; const d = import.meta.env.DEV;\n",
}


class CheckEnv(unittest.TestCase):
    def problems(self, changes=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            for name, content in {**FILES, **(changes or {})}.items():
                (root / name).parent.mkdir(parents=True, exist_ok=True)
                (root / name).write_text(content, encoding="utf-8")
            return check_env.check(root)

    def assert_one(self, expected, changes):
        self.assertEqual(self.problems(changes), [expected])

    def test_documented(self):
        self.assertEqual(self.problems(), [])

    def test_service_variable(self):
        source = FILES["server/cmd/gateway/main.go"].replace("}", '\tNew int `env:"NEW,required"`\n}')
        self.assert_one(
            "server/cmd/gateway/main.go reads GATEWAY_NEW, which server/cmd/gateway/.env.example does not document",
            {"server/cmd/gateway/main.go": source},
        )

    def test_platform_variable_only_concerns_services_built_on_it(self):
        self.assert_one(
            "server/internal/platform/service/service.go reads CONNECTOR_LOG_LEVEL, which server/cmd/connector/.env.example does not document",
            {"server/cmd/connector/.env.example": FILES["server/cmd/connector/.env.example"].replace("LOG_LEVEL", "OTHER")},
        )

    def test_shared_variable(self):
        self.assert_one(
            "server/internal/platform/service/service.go reads OTEL_ENDPOINT, which .env.example does not document",
            {".env.example": FILES[".env.example"].replace("OTEL_ENDPOINT", "OTHER")},
        )

    def test_provider_variable(self):
        manifest = "server/internal/connector/providers/github/manifest.yaml"
        self.assert_one(
            f"{manifest} reads GITLAB_CLIENT_ID, which server/cmd/connector/.env.example does not document",
            {manifest: FILES[manifest].replace("GITHUB_CLIENT_ID", "GITLAB_CLIENT_ID")},
        )

    def test_compose_variable(self):
        self.assert_one(
            "compose.prod.yaml reads AREA_HOST, which .env.example does not document",
            {"compose.prod.yaml": "h: ${AREA_HOST:?set it}\n"},
        )

    def test_client_variables(self):
        self.assert_one(
            "web/src/a.ts reads VITE_X, which web/.env.example does not document",
            {"web/src/a.ts": "import.meta.env.VITE_X"},
        )
        self.assert_one(
            "mobile/a.ts reads EXPO_PUBLIC_X, which mobile/.env.example does not document",
            {"mobile/a.ts": "process.env.EXPO_PUBLIC_X"},
        )

    def test_tests_are_not_read(self):
        self.assertEqual(self.problems({"server/cmd/gateway/main_test.go": 'os.Getenv("ONLY_IN_TESTS")'}), [])

    def test_commented_assignment_documents(self):
        example = FILES[".env.example"] + "\n# Public name.\n# AREA_HOST=\n"
        self.assertEqual(self.problems({"compose.prod.yaml": "${AREA_HOST}", ".env.example": example}), [])

    def test_description(self):
        self.assert_one(
            ".env.example: BARE has no description",
            {".env.example": FILES[".env.example"] + "\nBARE=1\n"},
        )

    def test_secret_value(self):
        self.assert_one(
            ".env.example: API_KEY is a secret with a value that is not marked as development only",
            {".env.example": FILES[".env.example"] + "\n# Key of the API.\nAPI_KEY=abc\n"},
        )


if __name__ == "__main__":
    unittest.main()
