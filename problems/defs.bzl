load("@rules_cc//cc:defs.bzl", "cc_library", "cc_test")
load("@rules_go//go:def.bzl", "go_library", "go_test")
load("@rules_python//python:defs.bzl", "py_library", "py_test")

def _prob_name(name):
    pkg_name = native.package_name().split("/")[-1]
    return name or pkg_name

def leetcode_cc_problem(name = None, variants = [], extra_deps = []):
    prob_name = _prob_name(name)

    if not variants:
        cc_library(
            name = prob_name,
            srcs = [prob_name + ".cc"],
            hdrs = [prob_name + ".h"],
            deps = extra_deps,
            visibility = ["//visibility:public"],
        )

        cc_test(
            name = prob_name + "_cc_test",
            srcs = [prob_name + "_test.cc"],
            tags = ["cc"],
            deps = [
                ":" + prob_name,
                "@googletest//:gtest_main",
            ] + extra_deps,
        )

        native.test_suite(
            name = "cc_test",
            tags = ["cc"],
            tests = [":" + prob_name + "_cc_test"],
        )
    else:
        cc_test_targets = []

        for v in variants:
            target_cc_lib = prob_name + "_" + v
            target_cc_test = prob_name + "_" + v + "_cc_test"

            cc_library(
                name = target_cc_lib,
                srcs = [prob_name + "_" + v + ".cc"],
                hdrs = [prob_name + ".h"],
                deps = extra_deps,
                visibility = ["//visibility:public"],
            )

            cc_test(
                name = target_cc_test,
                srcs = [prob_name + "_test.cc"],
                tags = ["cc"],
                deps = [
                    ":" + target_cc_lib,
                    "@googletest//:gtest_main",
                ] + extra_deps,
            )
            cc_test_targets.append(":" + target_cc_test)

        native.alias(
            name = prob_name,
            actual = ":" + prob_name + "_" + variants[0],
            visibility = ["//visibility:public"],
        )

        native.test_suite(
            name = "cc_test",
            tags = ["cc"],
            tests = cc_test_targets,
        )

def leetcode_py_problem(name = None, variants = [], extra_deps = []):
    prob_name = _prob_name(name)

    if not variants:
        py_library(
            name = prob_name + "_py",
            srcs = [prob_name + ".py"],
            imports = ["."],
            deps = extra_deps,
            visibility = ["//visibility:public"],
        )

        py_test(
            name = prob_name + "_py_test",
            srcs = [
                "//tools:pytest_runner.py",
                prob_name + ".py",
                prob_name + "_test.py",
            ],
            main = "//tools:pytest_runner.py",
            imports = ["."],
            tags = ["py"],
            args = [native.package_name() + "/" + prob_name + "_test.py"],
            deps = [
                ":" + prob_name + "_py",
                "@pip//pytest",
            ] + extra_deps,
        )

        native.test_suite(
            name = "py_test",
            tags = ["py"],
            tests = [":" + prob_name + "_py_test"],
        )
    else:
        py_test_targets = []

        for v in variants:
            target_py_lib = prob_name + "_" + v + "_py"
            target_py_test = prob_name + "_" + v + "_py_test"

            py_library(
                name = target_py_lib,
                srcs = [prob_name + "_" + v + ".py"],
                imports = ["."],
                deps = extra_deps,
                visibility = ["//visibility:public"],
            )

            py_test(
                name = target_py_test,
                srcs = [
                    "//tools:pytest_runner.py",
                    prob_name + "_" + v + ".py",
                    prob_name + "_test.py",
                ],
                main = "//tools:pytest_runner.py",
                imports = ["."],
                tags = ["py"],
                env = {
                    "LEETCODE_SOLUTION_MODULE": prob_name + "_" + v,
                },
                args = [native.package_name() + "/" + prob_name + "_test.py"],
                deps = [
                    ":" + target_py_lib,
                    "@pip//pytest",
                ] + extra_deps,
            )
            py_test_targets.append(":" + target_py_test)

        native.alias(
            name = prob_name + "_py",
            actual = ":" + prob_name + "_" + variants[0] + "_py",
            visibility = ["//visibility:public"],
        )

        native.test_suite(
            name = "py_test",
            tags = ["py"],
            tests = py_test_targets,
        )

def leetcode_go_problem(name = None, variants = [], extra_deps = []):
    prob_name = _prob_name(name)
    import_path = "github.com/mathusanm6/LeetCode/problems/" + prob_name

    if not variants:
        go_library(
            name = prob_name + "_go",
            srcs = [prob_name + ".go"],
            importpath = import_path,
            deps = extra_deps,
            visibility = ["//visibility:public"],
        )

        go_test(
            name = prob_name + "_go_test",
            srcs = [prob_name + "_test.go"],
            embed = [":" + prob_name + "_go"],
            tags = ["go"],
            deps = extra_deps,
        )

        native.test_suite(
            name = "go_test",
            tags = ["go"],
            tests = [":" + prob_name + "_go_test"],
        )
    else:
        go_test_targets = []

        for v in variants:
            target_go_lib = prob_name + "_" + v + "_go"
            target_go_test = prob_name + "_" + v + "_go_test"

            go_library(
                name = target_go_lib,
                srcs = [prob_name + "_" + v + ".go"],
                importpath = import_path,
                deps = extra_deps,
                visibility = ["//visibility:public"],
            )

            go_test(
                name = target_go_test,
                srcs = [prob_name + "_test.go"],
                embed = [":" + target_go_lib],
                tags = ["go"],
                deps = extra_deps,
            )
            go_test_targets.append(":" + target_go_test)

        native.alias(
            name = prob_name + "_go",
            actual = ":" + prob_name + "_" + variants[0] + "_go",
            visibility = ["//visibility:public"],
        )

        native.test_suite(
            name = "go_test",
            tags = ["go"],
            tests = go_test_targets,
        )
