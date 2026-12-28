#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import unittest

from inject_bk_gateway import (collect_operation_id_errors, collect_route_conflict_errors, collect_tag_errors,
                               filter_operations, inject_extensions, normalize_operation_ids)


def build_paths(routes):
    paths = {}
    for method, path, operation_id in routes:
        paths.setdefault(path, {})[method] = {"operationId": operation_id}
    return paths


def normalize(paths):
    renamed, _ = normalize_operation_ids(paths)
    return renamed, collect_operation_id_errors(paths)


def operation_ids(paths):
    return {(method.upper(), path): config["operationId"]
            for path, item in paths.items() for method, config in item.items()}


class NormalizeOperationIdsTest(unittest.TestCase):

    def test_rename_bindings_by_route_scope(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/kvs/list", "Config_ListKvs"),
            ("post", "/api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list", "Config_ListKvs2"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list",
             "Config_ListKvs3"),
            ("put", "/api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs",
             "Config_ListKvs4"),
            ("get", "/api/v1/config/biz/{bizId}/projects/{projectId}/hooks", "Config_ListKvs5"),
            ("get", "/api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/query/by_name", "Config_ListKvs6"),
        ])

        renamed, errors = normalize(paths)

        self.assertEqual(errors, [])
        self.assertEqual(renamed, 5)
        self.assertEqual(sorted(operation_ids(paths).values()), sorted([
            "Config_ListKvs",
            "Config_Inner_ListKvs",
            "Config_Env_ListKvs",
            "Config_Inner_Env_ListKvs",
            "Config_Project_ListKvs",
            "Config_Inner_Project_ListKvs",
        ]))

    def test_abbreviate_rpc_when_too_long(self):
        env_prefix = "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}"
        paths = build_paths([
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/template_revisions",
             "Config_ListAppBoundTmplRevisions"),
            ("post", env_prefix + "/apps/{appId}/template_revisions", "Config_ListAppBoundTmplRevisions2"),
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/template_revisions",
             "Config_ListReleasedAppBoundTmplRevisions"),
            ("post", env_prefix + "/apps/{appId}/releases/{releaseId}/template_revisions",
             "Config_ListReleasedAppBoundTmplRevisions2"),
        ])

        _, errors = normalize(paths)

        self.assertEqual(errors, [])
        self.assertEqual(sorted(operation_ids(paths).values()), sorted([
            "Config_ListAppBoundTmplRevisions",
            "Config_Env_ListAppBoundTmplRevisions",
            "Config_ListReleasedAppBoundTmplRevisions",
            "Config_Env_ListReleasedAppBoundTmplRevs",
        ]))

    def test_abbreviate_words_in_order_until_short_enough(self):
        tmpl_prefix = "/api/v1/config/biz/{bizId}/projects/{projectId}/template_spaces/{templateSpaceId}"
        paths = build_paths([
            ("get", "/api/v1/config/biz/{bizId}/hooks/{hookId}/hook_revisions/{revisionId}/references",
             "Config_ListHookRevisionReferences"),
            ("get", "/api/v1/config/biz/{bizId}/projects/{projectId}/hooks/{hookId}/hook_revisions/{revisionId}/"
                    "references", "Config_ListHookRevisionReferences2"),
            ("get", "/api/v1/config/biz/{bizId}/template_sets/bound_unnamed_app_details",
             "Config_ListMultiTmplSetBoundUnnamedApps"),
            ("get", tmpl_prefix + "/template_sets/bound_unnamed_app_details",
             "Config_ListMultiTmplSetBoundUnnamedApps2"),
            ("post", "/api/v1/config/biz/{bizId}/template_variables/import/{format}",
             "Config_ImportOtherFormatTemplateVariables"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/template_variables/import/{format}",
             "Config_ImportOtherFormatTemplateVariables2"),
        ])

        _, errors = normalize(paths)

        self.assertEqual(errors, [])
        self.assertEqual(sorted(operation_ids(paths).values()), sorted([
            "Config_ListHookRevisionReferences",
            "Config_Project_ListHookRevReferences",
            "Config_ListMultiTmplSetBoundUnnamedApps",
            "Config_Project_ListMulTmplSetBndUnnmApps",
            "Config_ImportOtherFormatTemplateVariables",
            "Config_Project_ImportOtherFormatTmplVars",
        ]))

    def test_report_too_long_operation_id_except_inner(self):
        paths = build_paths([
            ("get", "/api/v1/config/biz/{bizId}/apps/{appId}/very_long", "Config_GetSomethingExtremelyLongForGateway"),
            ("get", "/api/v1/inner/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/releases/"
                    "{releaseId}/template_revisions", "Config_Inner_Env_ListReleasedAppBoundTmplRevisions"),
        ])

        _, errors = normalize(paths)

        self.assertEqual(len(errors), 1)
        self.assertIn("Config_GetSomethingExtremelyLongForGateway", errors[0])

    def test_keep_primary_and_unrelated_names(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/list", "Config_ListEnvironments"),
            ("get", "/api/v1/biz/{biz_id}/content/download_url", "get_content_download_url"),
            ("get", "/api/v1/config/biz/{bizId}/oauth2", "Config_GetOAuth2"),
        ])

        renamed, errors = normalize(paths)

        self.assertEqual(errors, [])
        self.assertEqual(renamed, 0)
        self.assertEqual(sorted(operation_ids(paths).values()),
                         ["Config_GetOAuth2", "Config_ListEnvironments", "get_content_download_url"])

    def test_report_conflict_when_bindings_share_scope(self):
        paths = build_paths([
            ("post", "/api/v1/config/create/release/app_id/{appId}/biz_id/{bizId}", "Config_CreateRelease"),
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/releases", "Config_CreateRelease2"),
        ])

        _, errors = normalize(paths)

        self.assertEqual(len(errors), 1)
        self.assertIn("Config_CreateRelease", errors[0])

    def test_allow_existing_long_operation_id(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz/{biz_id}/template_spaces/{template_space_id}/template_variables/import",
             "Config_ImportOtherFormatTemplateVariables"),
        ])

        _, errors = normalize(paths)

        self.assertEqual(errors, [])


class FilterOperationsTest(unittest.TestCase):

    def test_keep_listed_unscoped_and_all_scoped(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/kvs/list", "Config_ListKvs"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list",
             "Config_ListKvs2"),
            ("post", "/api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list", "Config_ListKvs3"),
            ("post", "/api/v1/config/task_batch/statistics", "Config_TaskStatistics"),
            ("get", "/healthz", "Healthz"),
        ])
        _, primary_of = normalize_operation_ids(paths)

        unlisted, deferred = filter_operations(paths, primary_of, {"Config_ListKvs"}, set())

        self.assertEqual(deferred, [])
        self.assertEqual(sorted(unlisted), [
            "GET /healthz (Healthz)",
            "POST /api/v1/config/task_batch/statistics (Config_TaskStatistics)",
        ])
        self.assertEqual(sorted(operation_ids(paths).values()),
                         ["Config_Env_ListKvs", "Config_Inner_ListKvs", "Config_ListKvs"])
        self.assertNotIn("/healthz", paths)

    def test_drop_other_bindings_of_deferred_rpc(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/hooks", "Config_CreateHook"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/hooks", "Config_CreateHook2"),
            ("post", "/api/v1/inner/config/biz/{bizId}/apps/{appId}/hooks", "Config_CreateHook3"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/list", "Config_ListEnvironments"),
        ])
        _, primary_of = normalize_operation_ids(paths)

        unlisted, deferred = filter_operations(paths, primary_of, {"Config_CreateHook"}, {"Config_CreateHook"})

        self.assertEqual(unlisted, [])
        self.assertEqual(len(deferred), 2)
        self.assertEqual(sorted(operation_ids(paths).values()), ["Config_CreateHook", "Config_ListEnvironments"])


class InjectExtensionsTest(unittest.TestCase):

    def test_iam_callback_requires_explicit_grant_without_user(self):
        path = "/api/v1/auth/iam/find/resource"
        paths = build_paths([("post", path, "Auth_PullResource")])
        inject_extensions(paths, set())
        self.assertEqual(paths[path]["post"]["x-bk-apigateway-resource"], {
            "isPublic": False,
            "allowApplyPermission": False,
            "authConfig": {
                "appVerifiedRequired": True,
                "userVerifiedRequired": False,
                "resourcePermissionRequired": True,
            },
        })

    def test_mark_listed_resources_private(self):
        paths = build_paths([
            ("post", "/api/v1/config/biz_id/{bizId}/config_instances", "Config_ListConfigInstances"),
            ("post", "/api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list",
             "Config_Env_ListKvs"),
            ("post", "/api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list", "Config_Inner_ListKvs"),
        ])

        inner, default, private = inject_extensions(paths, {"Config_ListConfigInstances"})

        def ext(path, method="post"):
            return paths[path][method]["x-bk-apigateway-resource"]

        self.assertEqual((inner, default, private), (1, 2, 1))
        listed = ext("/api/v1/config/biz_id/{bizId}/config_instances")
        self.assertFalse(listed["isPublic"])
        self.assertTrue(listed["authConfig"]["userVerifiedRequired"])
        self.assertTrue(ext("/api/v1/config/biz/{bizId}/projects/{projectId}/envs/{envId}/apps/{appId}/kvs/list")
                        ["isPublic"])
        self.assertFalse(ext("/api/v1/inner/config/biz/{bizId}/apps/{appId}/kvs/list")["authConfig"]
                         ["userVerifiedRequired"])

    def test_keep_explicit_extensions(self):
        explicit = {"isPublic": True, "authConfig": {"appVerifiedRequired": True}}
        paths = {"/api/v1/auth/user/info": {"get": {"operationId": "get_user_info",
                                                    "x-bk-apigateway-resource": explicit}}}

        inject_extensions(paths, set())

        self.assertIs(paths["/api/v1/auth/user/info"]["get"]["x-bk-apigateway-resource"], explicit)


class GatewayConflictTest(unittest.TestCase):

    def test_report_static_segment_overlapping_param_segment(self):
        paths = build_paths([
            ("get", "/api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}", "Config_GetConfigTemplate"),
            ("get", "/api/v1/config/biz_id/{bizId}/config_template/variable", "Config_ConfigTemplateVariable"),
            ("get", "/api/v1/config/biz/{bizId}/apps/{appId}/releases/{releaseId}/kvs/{key}", "Config_GetReleasedKv"),
            ("get", "/api/v1/config/biz/{bizId}/apps/{appId}/releases/name/{name}/check", "Config_CheckReleaseName"),
        ])

        errors = collect_route_conflict_errors(paths)

        self.assertEqual(len(errors), 2)
        self.assertIn("Config_ConfigTemplateVariable", errors[0] + errors[1])
        self.assertIn("Config_CheckReleaseName", errors[0] + errors[1])

    def test_allow_distinct_segments_and_methods(self):
        paths = build_paths([
            ("get", "/api/v1/config/biz_id/{bizId}/config_template/{configTemplateId}", "Config_GetConfigTemplate"),
            ("get", "/api/v1/config/biz_id/{bizId}/config_template_variables", "Config_ConfigTemplateVariable"),
            ("get", "/api/v1/config/biz/{bizId}/apps/{appId}/config_items/{id}", "Config_GetConfigItem"),
            ("post", "/api/v1/config/biz/{bizId}/apps/{appId}/config_items/list", "Config_ListConfigItems"),
            ("get", "/api/v1/config/biz/{bizId}/apps/{appId}/config_items/{configItemId}/x", "Config_X"),
        ])

        self.assertEqual(collect_route_conflict_errors(paths), [])

    def test_report_tags_differing_only_in_case(self):
        paths = {
            "/api/v1/auth/user/spaces": {"get": {"operationId": "list_user_spaces", "tags": ["auth"]}},
            "/api/v1/auth/iam/permission/check": {"post": {"operationId": "Auth_CheckPermission", "tags": ["Auth"]}},
            "/api/v1/config/biz/{bizId}/apps": {"get": {"operationId": "Config_ListApps", "tags": ["Config"]}},
        }

        self.assertEqual(collect_tag_errors(paths), ["标签只有大小写不同: Auth, auth"])
        paths["/api/v1/auth/iam/permission/check"]["post"]["tags"] = ["auth"]
        self.assertEqual(collect_tag_errors(paths), [])


if __name__ == "__main__":
    unittest.main()
