package prompts

import (
	"regexp"
	"strings"
)

// Variables holds template variables
type Variables struct {
	ID               string
	Title            string
	Section          string
	Overview         string
	ItemPath         string
	BranchName       string
	BaseBranch       string
	CompletionSignal string
	SDKMode          bool
	Research         string
	Plan             string
	Prd              string
	Progress         string
}

// Render substitutes variables in a template
func Render(template string, vars Variables) string {
	result := template

	// Handle {{#if}} conditionals
	reIf := regexp.MustCompile(`\{\{#if (\w+)\}\}([\s\S]*?)\{\{\/if\}\}`)
	result = reIf.ReplaceAllStringFunc(result, func(match string) string {
		parts := reIf.FindStringSubmatch(match)
		varName := parts[1]
		content := parts[2]

		value := getVarValue(vars, varName)
		if value != "" {
			return content
		}
		return ""
	})

	// Handle {{#ifnot}} conditionals
	reIfNot := regexp.MustCompile(`\{\{#ifnot (\w+)\}\}([\s\S]*?)\{\{\/ifnot\}\}`)
	result = reIfNot.ReplaceAllStringFunc(result, func(match string) string {
		parts := reIfNot.FindStringSubmatch(match)
		varName := parts[1]
		content := parts[2]

		value := getVarValue(vars, varName)
		if value == "" {
			return content
		}
		return ""
	})

	// Handle variable substitution
	result = strings.ReplaceAll(result, "{{id}}", vars.ID)
	result = strings.ReplaceAll(result, "{{title}}", vars.Title)
	result = strings.ReplaceAll(result, "{{section}}", vars.Section)
	result = strings.ReplaceAll(result, "{{overview}}", vars.Overview)
	result = strings.ReplaceAll(result, "{{item_path}}", vars.ItemPath)
	result = strings.ReplaceAll(result, "{{branch_name}}", vars.BranchName)
	result = strings.ReplaceAll(result, "{{base_branch}}", vars.BaseBranch)
	result = strings.ReplaceAll(result, "{{completion_signal}}", vars.CompletionSignal)

	if vars.SDKMode {
		result = strings.ReplaceAll(result, "{{sdk_mode}}", "true")
	} else {
		result = strings.ReplaceAll(result, "{{sdk_mode}}", "")
	}

	if vars.Research != "" {
		result = strings.ReplaceAll(result, "{{research}}", vars.Research)
	} else {
		// Remove empty research sections
		reResearch := regexp.MustCompile(`\{\{#if research\}\}[\s\S]*?\{\{\/if\}\}`)
		result = reResearch.ReplaceAllString(result, "")
	}

	if vars.Plan != "" {
		result = strings.ReplaceAll(result, "{{plan}}", vars.Plan)
	} else {
		// Remove empty plan sections
		rePlan := regexp.MustCompile(`\{\{#if plan\}\}[\s\S]*?\{\{\/if\}\}`)
		result = rePlan.ReplaceAllString(result, "")
	}

	if vars.Prd != "" {
		result = strings.ReplaceAll(result, "{{prd}}", vars.Prd)
	} else {
		// Remove empty prd sections
		rePrd := regexp.MustCompile(`\{\{#if prd\}\}[\s\S]*?\{\{\/if\}\}`)
		result = rePrd.ReplaceAllString(result, "")
	}

	if vars.Progress != "" {
		result = strings.ReplaceAll(result, "{{progress}}", vars.Progress)
	} else {
		// Remove empty progress sections
		reProgress := regexp.MustCompile(`\{\{#if progress\}\}[\s\S]*?\{\{\/if\}\}`)
		result = reProgress.ReplaceAllString(result, "")
	}

	return result
}

func getVarValue(vars Variables, name string) string {
	switch name {
	case "id":
		return vars.ID
	case "title":
		return vars.Title
	case "section":
		return vars.Section
	case "overview":
		return vars.Overview
	case "item_path":
		return vars.ItemPath
	case "branch_name":
		return vars.BranchName
	case "base_branch":
		return vars.BaseBranch
	case "completion_signal":
		return vars.CompletionSignal
	case "research":
		return vars.Research
	case "plan":
		return vars.Plan
	case "prd":
		return vars.Prd
	case "progress":
		return vars.Progress
	case "sdk_mode":
		if vars.SDKMode {
			return "true"
		}
		return ""
	default:
		return ""
	}
}

// GetTemplate returns a prompt template by name
func GetTemplate(name string) string {
	templates := map[string]string{
		"research": researchTemplate,
		"plan":     planTemplate,
		"implement": implementTemplate,
		"pr":       prTemplate,
		"ideas":    ideasTemplate,
	}

	if template, ok := templates[name]; ok {
		return template
	}
	return ""
}

const researchTemplate = `# Research Task

You are researching the following item:

**ID:** {{id}}
**Title:** {{title}}
**Section:** {{section}}
**Overview:**
{{overview}}

## Instructions

1. Explore the codebase to understand the current implementation
2. Identify relevant files and patterns
3. Document your findings in {{item_path}}/research.md

## Completion

When you have completed your research, output the signal:
{{completion_signal}}
`

const planTemplate = `# Planning Task

You are creating an implementation plan for:

**ID:** {{id}}
**Title:** {{title}}
**Overview:**
{{overview}}

{{#if research}}
## Previous Research

{{research}}
{{/if}}

## Instructions

1. Create a detailed implementation plan in {{item_path}}/plan.md
2. Generate a PRD with user stories in {{item_path}}/prd.json

The PRD should follow this JSON schema:
{
  "schema_version": 1,
  "id": "{{id}}",
  "branch_name": "{{branch_name}}",
  "user_stories": [
    {
      "id": "US-001",
      "title": "Story title",
      "acceptance_criteria": ["criteria1", "criteria2"],
      "priority": 1,
      "status": "pending",
      "notes": "Optional notes"
    }
  ]
}

## Completion

When you have completed the plan and PRD, output the signal:
{{completion_signal}}
`

const implementTemplate = `# Implementation Task

You are implementing user stories for:

**ID:** {{id}}
**Title:** {{title}}
**Branch:** {{branch_name}}
**Base Branch:** {{base_branch}}

{{#if plan}}
## Plan

{{plan}}
{{/if}}

{{#if prd}}
## Product Requirements

{{prd}}
{{/if}}

{{#if progress}}
## Previous Progress

{{progress}}
{{/if}}

## Instructions

1. Work through pending user stories in the PRD
2. Implement each story according to its acceptance criteria
3. Commit your changes with descriptive messages
4. Update story status to "done" when complete

## Completion

When you have completed all stories, output the signal:
{{completion_signal}}
`

const prTemplate = `# Pull Request Summary

**Item ID:** {{id}}
**Title:** {{title}}
**Branch:** {{branch_name}}

## Overview

{{overview}}

{{#if plan}}
## Plan

{{plan}}
{{/if}}

## Changes

This PR implements the planned changes for this item.
`

const ideasTemplate = `# Ideas Capture

Please provide your ideas following this format:

## Title
Brief descriptive title

## Overview
Detailed description of the idea

### Problem Statement
What problem does this solve?

### Motivation
Why is this important?

### Success Criteria
What does success look like?

### Technical Constraints
Any technical limitations or requirements?

### Scope
**In Scope:**
- Item 1
- Item 2

**Out of Scope:**
- Item 1
- Item 2
`
