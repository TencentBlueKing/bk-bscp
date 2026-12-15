#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import unittest

from check_ui_coverage import (expand, extract_calls, match_route, normalize_url, strip_comments, to_segments)


def resource(method, path, operation_id):
    return {"method": method, "path": path, "segments": path.strip("/").split("/"), "operation_id": operation_id}


def urls(code):
    code = strip_comments(code)
    return [(c["method"], [normalize_url(u)[1] for u in c["candidates"] or []], c["func"])
            for c in extract_calls("api/x.ts", code)]


class ExtractCallsTest(unittest.TestCase):

    def test_template_and_relative_path(self):
        code = """import http from '../request';
export const getApp = (biz, id) => http.get(`config/biz/${biz}/apps/${id}?a=${x}`).then((r) => r.data);
"""
        self.assertEqual(urls(code), [("GET", ["/api/v1/config/biz/{}/apps/{}"], "getApp")])

    def test_local_const_with_ternary(self):
        code = """import http from '../request';
export const list = (biz, projectId) => {
  const path = projectId
    ? `/config/biz/${biz}/projects/${projectId}/vars/list`
    : `/config/biz/${biz}/vars/list`;
  return http.post(path, {});
};
"""
        self.assertEqual(urls(code), [("POST", ["/api/v1/config/biz/{}/projects/{}/vars/list",
                                                "/api/v1/config/biz/{}/vars/list"], "list")])

    def test_generic_call_and_string_ternary_in_template(self):
        code = """import http from '../request';
export const dl = (biz, json) =>
  http
    .get<string, Blob | string>(`/biz/${biz}/import/${json ? 'json' : 'yaml'}`, { responseType: 'blob' });
"""
        self.assertEqual(urls(code), [("GET", ["/api/v1/biz/{}/import/json", "/api/v1/biz/{}/import/yaml"], "dl")])

    def test_comments_are_ignored(self):
        code = """import http from '../request';
// export const a = () => http.get('/old');
/* http.post('/older') */
const re = /\\/\\//;
export const b = () => http.get('https://x.com/a');
"""
        self.assertEqual(urls(code), [("GET", ["https://x.com/a"], "b")])

    def test_api_base_link(self):
        code = "const u = `${(window as any).BK_BCS_BSCP_API}/api/v1/config/biz/${a}/export`;"
        calls = extract_calls("views/a.vue", strip_comments(code))
        self.assertEqual(normalize_url(calls[0]["candidates"][0]), ("internal", "/api/v1/config/biz/{}/export"))

    def test_unresolved_parameter(self):
        self.assertIsNone(expand("url", "const x = 1;", 10))


class MatchRouteTest(unittest.TestCase):

    def test_prefer_static_segment(self):
        resources = [
            resource("POST", "/api/v1/vars/{format}/import", "ImportFormat"),
            resource("POST", "/api/v1/vars/json/import", "ImportJson"),
        ]
        matched = match_route("POST", to_segments("/api/v1/vars/json/import"), resources)
        self.assertEqual([r["operation_id"] for r in matched], ["ImportJson"])

    def test_param_does_not_match_static(self):
        resources = [resource("GET", "/api/v1/apps/list", "List")]
        self.assertEqual(match_route("GET", to_segments("/api/v1/apps/{}"), resources), [])


if __name__ == "__main__":
    unittest.main()
