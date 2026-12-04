---
sidebar_position: 1
type: Guide
title: Recipes
description: 列出可直接复制粘贴的 skillshare recipe，涵盖 CI 校验、私有企业仓库、项目模式、跨机器同步和团队入职。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:48Z" }
---

# Recipes

> 针对常见 skillshare 场景的即抄即用解决方案。

每个 recipe 都遵循相同的结构：**Scenario**（何时/为何使用）、**Solution**（分步操作）、**Verification**（如何确认）和 **Variations**（其他替代方案）。

## Available Recipes

| Recipe | Scenario |
|--------|----------|
| [CI/CD Skill Validation](ci-cd-skill-validation) | 在 GitHub Actions / GitLab CI 中审计 + Sync |
| [Private Enterprise Skills](private-enterprise-skills) | 使用 token 验证安装私有仓库 |
| [Project Mode Workflow](skill-per-project-workflow) | 完整的 Project 范围 Skill 生命周期 |
| [Cross-Machine Sync](cross-machine-sync-recipe) | 跨机器 Push/Pull Skill |
| [Team Onboarding](team-onboarding-recipe) | 新员工 Skill 环境搭建 |
| [Centralized Skills Repo](centralized-skills-repo) | 一个仓库存放 Skill，Targets 由每位开发者各自配置 |
| [Many Projects, One Config](many-projects-one-config) | 通过 global 配置将 Skill 和 MCP server 发送到多个项目文件夹 |
