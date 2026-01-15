package prompts

import (
	"strings"
	"testing"
)

func TestRender_BasicVariableSubstitution(t *testing.T) {
	t.Run("single variable", func(t *testing.T) {
		template := "ID: {{id}}"
		vars := Variables{ID: "001"}

		result := Render(template, vars)
		expected := "ID: 001"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("multiple variables", func(t *testing.T) {
		template := "{{id}}|{{title}}|{{section}}"
		vars := Variables{
			ID:      "001",
			Title:   "Test",
			Section: "testing",
		}

		result := Render(template, vars)
		expected := "001|Test|testing"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("all basic variables", func(t *testing.T) {
		template := "{{id}}|{{title}}|{{section}}|{{overview}}|{{item_path}}|{{branch_name}}|{{base_branch}}|{{completion_signal}}"
		vars := Variables{
			ID:               "001",
			Title:            "Test",
			Section:          "testing",
			Overview:         "Overview",
			ItemPath:         "/path/to/item",
			BranchName:       "branch-001",
			BaseBranch:       "main",
			CompletionSignal: "<DONE>",
		}

		result := Render(template, vars)
		expected := "001|Test|testing|Overview|/path/to/item|branch-001|main|<DONE>"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestRender_IfConditional(t *testing.T) {
	t.Run("if with value - shows content", func(t *testing.T) {
		template := "{{#if overview}}Overview: {{overview}}{{/if}}"
		vars := Variables{Overview: "Test overview"}

		result := Render(template, vars)
		expected := "Overview: Test overview"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("if without value - hides content", func(t *testing.T) {
		template := "Start{{#if overview}}Overview: {{overview}}{{/if}}End"
		vars := Variables{Overview: ""}

		result := Render(template, vars)
		expected := "StartEnd"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("if with empty section", func(t *testing.T) {
		template := "Before\n{{#if research}}Research: {{research}}{{/if}}\nAfter"
		vars := Variables{Research: ""}

		result := Render(template, vars)
		expected := "Before\n\nAfter"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestRender_IfNotConditional(t *testing.T) {
	t.Run("ifnot without value - shows content", func(t *testing.T) {
		template := "{{#ifnot overview}}No overview{{/ifnot}}"
		vars := Variables{Overview: ""}

		result := Render(template, vars)
		expected := "No overview"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("ifnot with value - hides content", func(t *testing.T) {
		template := "{{#ifnot overview}}No overview{{/ifnot}}"
		vars := Variables{Overview: "Has overview"}

		result := Render(template, vars)
		expected := ""
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestRender_SDKMode(t *testing.T) {
	t.Run("SDK mode true", func(t *testing.T) {
		template := "{{#if sdk_mode}}SDK enabled{{/if}}"
		vars := Variables{SDKMode: true}

		result := Render(template, vars)
		expected := "SDK enabled"
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})

	t.Run("SDK mode false", func(t *testing.T) {
		template := "{{#if sdk_mode}}SDK enabled{{/if}}"
		vars := Variables{SDKMode: false}

		result := Render(template, vars)
		expected := ""
		if result != expected {
			t.Errorf("Expected '%s', got '%s'", expected, result)
		}
	})
}

func TestRender_SpecialVariables(t *testing.T) {
	t.Run("research variable", func(t *testing.T) {
		template := "{{#if research}}Research: {{research}}{{/if}}"
		vars := Variables{Research: "Research content"}

		result := Render(template, vars)
		if !strings.Contains(result, "Research content") {
			t.Errorf("Expected research content in result: '%s'", result)
		}
	})

	t.Run("plan variable", func(t *testing.T) {
		template := "{{#if plan}}Plan: {{plan}}{{/if}}"
		vars := Variables{Plan: "Plan content"}

		result := Render(template, vars)
		if !strings.Contains(result, "Plan content") {
			t.Errorf("Expected plan content in result: '%s'", result)
		}
	})

	t.Run("prd variable", func(t *testing.T) {
		template := "{{#if prd}}PRD: {{prd}}{{/if}}"
		vars := Variables{Prd: "PRD content"}

		result := Render(template, vars)
		if !strings.Contains(result, "PRD content") {
			t.Errorf("Expected PRD content in result: '%s'", result)
		}
	})

	t.Run("progress variable", func(t *testing.T) {
		template := "{{#if progress}}Progress: {{progress}}{{/if}}"
		vars := Variables{Progress: "Progress content"}

		result := Render(template, vars)
		if !strings.Contains(result, "Progress content") {
			t.Errorf("Expected progress content in result: '%s'", result)
		}
	})
}

func TestRender_EmptySectionRemoval(t *testing.T) {
	t.Run("empty research section removed", func(t *testing.T) {
		template := "Before\n{{#if research}}Research: {{research}}{{/if}}\nAfter"
		vars := Variables{Research: ""}

		result := Render(template, vars)
		if strings.Contains(result, "{{#if research}}") {
			t.Error("Template marker not removed")
		}
	})

	t.Run("empty plan section removed", func(t *testing.T) {
		template := "Before\n{{#if plan}}Plan: {{plan}}{{/if}}\nAfter"
		vars := Variables{Plan: ""}

		result := Render(template, vars)
		if strings.Contains(result, "{{#if plan}}") {
			t.Error("Template marker not removed")
		}
	})

	t.Run("empty prd section removed", func(t *testing.T) {
		template := "Before\n{{#if prd}}PRD: {{prd}}{{/if}}\nAfter"
		vars := Variables{Prd: ""}

		result := Render(template, vars)
		if strings.Contains(result, "{{#if prd}}") {
			t.Error("Template marker not removed")
		}
	})

	t.Run("empty progress section removed", func(t *testing.T) {
		template := "Before\n{{#if progress}}Progress: {{progress}}{{/if}}\nAfter"
		vars := Variables{Progress: ""}

		result := Render(template, vars)
		if strings.Contains(result, "{{#if progress}}") {
			t.Error("Template marker not removed")
		}
	})
}

func TestRender_ComplexTemplate(t *testing.T) {
	template := `# Task: {{title}}

{{#if overview}}## Overview
{{overview}}{{/if}}

{{#if research}}## Research
{{research}}{{/if}}

{{#if plan}}## Plan
{{plan}}{{/if}}

Branch: {{branch_name}} ({{base_branch}})
`

	vars := Variables{
		Title:      "Test Task",
		Overview:   "Task overview",
		Research:   "Research findings",
		Plan:       "Implementation plan",
		BranchName: "feature-branch",
		BaseBranch: "main",
	}

	result := Render(template, vars)

	// Verify all substitutions
	if !strings.Contains(result, "Test Task") {
		t.Error("Title not substituted")
	}
	if !strings.Contains(result, "Task overview") {
		t.Error("Overview not shown")
	}
	if !strings.Contains(result, "Research findings") {
		t.Error("Research not shown")
	}
	if !strings.Contains(result, "Implementation plan") {
		t.Error("Plan not shown")
	}
	if !strings.Contains(result, "feature-branch") {
		t.Error("Branch name not substituted")
	}
	if !strings.Contains(result, "main") {
		t.Error("Base branch not substituted")
	}
}

func TestRender_MultiLineContent(t *testing.T) {
	template := `{{#if overview}}
Overview:
{{overview}}
{{/if}}`

	vars := Variables{
		Overview: "Line 1\nLine 2\nLine 3",
	}

	result := Render(template, vars)

	if !strings.Contains(result, "Line 1") {
		t.Error("Multi-line content not preserved")
	}
	if !strings.Contains(result, "Line 2") {
		t.Error("Multi-line content not preserved")
	}
	if !strings.Contains(result, "Line 3") {
		t.Error("Multi-line content not preserved")
	}
}

func TestGetTemplate(t *testing.T) {
	templates := []string{"research", "plan", "implement", "pr"}

	for _, tmpl := range templates {
		t.Run(tmpl, func(t *testing.T) {
			template := GetTemplate(tmpl)
			if template == "" {
				t.Errorf("Template '%s' is empty", tmpl)
			}

			// Verify template contains expected markers
			if !strings.Contains(template, "{{") {
				t.Errorf("Template '%s' contains no variable markers", tmpl)
			}
		})
	}

	// ideas template is static and has no variables
	t.Run("ideas", func(t *testing.T) {
		template := GetTemplate("ideas")
		if template == "" {
			t.Error("Template 'ideas' is empty")
		}
	})
}

func TestGetTemplate_UnknownTemplate(t *testing.T) {
	template := GetTemplate("unknown")
	if template != "" {
		t.Errorf("Expected empty string for unknown template, got '%s'", template)
	}
}

func TestRender_ResearchTemplate(t *testing.T) {
	template := GetTemplate("research")
	vars := Variables{
		ID:               "001",
		Title:            "Test Item",
		Section:          "testing",
		Overview:         "Test overview",
		ItemPath:         "/path/to/item",
		CompletionSignal: "<COMPLETE>",
	}

	result := Render(template, vars)

	// Verify key sections
	if !strings.Contains(result, "Research Task") {
		t.Error("Template missing title")
	}
	if !strings.Contains(result, "001") {
		t.Error("ID not substituted")
	}
	if !strings.Contains(result, "Test Item") {
		t.Error("Title not substituted")
	}
	if !strings.Contains(result, "Test overview") {
		t.Error("Overview not substituted")
	}
	if !strings.Contains(result, "<COMPLETE>") {
		t.Error("Completion signal not substituted")
	}
}

func TestRender_PlanTemplate(t *testing.T) {
	template := GetTemplate("plan")
	vars := Variables{
		ID:         "001",
		Title:      "Test Item",
		Overview:   "Test overview",
		Research:   "Research findings",
		ItemPath:   "/path/to/item",
		BranchName: "wreckit/001",
	}

	result := Render(template, vars)

	if !strings.Contains(result, "Planning Task") {
		t.Error("Template missing title")
	}
	if !strings.Contains(result, "Research findings") {
		t.Error("Research section not shown")
	}
	if !strings.Contains(result, "wreckit/001") {
		t.Error("Branch name not substituted")
	}
}

func TestRender_ImplementTemplate(t *testing.T) {
	template := GetTemplate("implement")
	vars := Variables{
		ID:         "001",
		Title:      "Test Item",
		BranchName: "wreckit/001",
		BaseBranch: "main",
		Plan:       "Implementation plan",
		Prd:        "PRD content",
	}

	result := Render(template, vars)

	if !strings.Contains(result, "Implementation Task") {
		t.Error("Template missing title")
	}
	if !strings.Contains(result, "Implementation plan") {
		t.Error("Plan section not shown")
	}
	if !strings.Contains(result, "PRD content") {
		t.Error("PRD section not shown")
	}
	if !strings.Contains(result, "wreckit/001") {
		t.Error("Branch name not substituted")
	}
}
