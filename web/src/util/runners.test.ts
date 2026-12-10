import { describe, expect, it } from "vitest"

import {
  isKnownHostedRunnerLabel,
  isSelfHostedRunnerValue,
  verifyRunnerLabels,
  type OrgRunnersResult,
} from "./runners"

describe("isKnownHostedRunnerLabel", () => {
  it("recognizes current GitHub-hosted labels on every OS family", () => {
    for (const label of [
      "ubuntu-latest",
      "ubuntu-26.04",
      "ubuntu-26.04-arm",
      "ubuntu-24.04-arm",
      "ubuntu-slim",
      "windows-2025",
      "windows-11-arm",
      "macos-latest-xlarge",
      "macos-26",
      "macos-26-intel",
      "macos-26-large",
      "macos-26-xlarge",
      "macos-15-large",
    ]) {
      expect(isKnownHostedRunnerLabel(label)).toBe(true)
    }
  })

  it("ignores case and surrounding whitespace", () => {
    expect(isKnownHostedRunnerLabel(" Ubuntu-26.04 ")).toBe(true)
  })

  it("does not recognize a retired or never-valid label", () => {
    expect(isKnownHostedRunnerLabel("macos-latest-xl")).toBe(false)
    expect(isKnownHostedRunnerLabel("macos-14-large")).toBe(false)
  })
})

describe("verifyRunnerLabels", () => {
  const noAccess: OrgRunnersResult = { available: false, reason: "no-access" }
  const noRunners: OrgRunnersResult = { available: true, runners: [] }

  it("reports a lone known label as hosted without the org runner list", () => {
    expect(verifyRunnerLabels("ubuntu-slim", noAccess).kind).toBe("hosted")
    expect(verifyRunnerLabels("macos-26", noAccess).kind).toBe("hosted")
  })

  it("treats a retired hosted label like any unrecognized label", () => {
    // Readable org list with no match reads as a typo; an unreadable one can't
    // be judged either way.
    expect(verifyRunnerLabels("macos-14-large", noRunners).kind).toBe("problem")
    expect(verifyRunnerLabels("macos-14-large", noAccess).kind).toBe("unknown")
  })
})

describe("isSelfHostedRunnerValue", () => {
  it("is false for empty / hosted labels (built-in runtime options apply)", () => {
    expect(isSelfHostedRunnerValue("")).toBe(false)
    expect(isSelfHostedRunnerValue("   ")).toBe(false)
    expect(isSelfHostedRunnerValue("ubuntu-latest")).toBe(false)
    expect(isSelfHostedRunnerValue("macos-latest")).toBe(false)
  })

  it("is true when a standard self-hosted label is present", () => {
    expect(isSelfHostedRunnerValue("self-hosted")).toBe(true)
    expect(isSelfHostedRunnerValue("self-hosted, linux, x64")).toBe(true)
    // Order/whitespace/case-insensitive, matching label parsing.
    expect(isSelfHostedRunnerValue("linux, Self-Hosted")).toBe(true)
  })

  it("stays false for a lone custom label (ambiguous — not confirmed self-hosted)", () => {
    // Mirrors verifyRunnerLabels' no-org-access verdict: a lone unrecognized
    // label is `unknown`, not `self-hosted`, so options stay enabled rather
    // than disabling on an unverifiable value.
    expect(isSelfHostedRunnerValue("gpu")).toBe(false)
  })

  it("stays in lockstep with the RunnerField self-hosted verdict", () => {
    const noAccess = { available: false, reason: "no-access" } as const
    for (const raw of [
      "",
      "ubuntu-latest",
      "self-hosted",
      "self-hosted, linux, x64",
      "gpu",
    ]) {
      expect(isSelfHostedRunnerValue(raw)).toBe(
        verifyRunnerLabels(raw, noAccess).kind === "self-hosted",
      )
    }
  })
})
