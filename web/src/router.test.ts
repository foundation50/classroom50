// @vitest-environment happy-dom
import { describe, expect, it, vi } from "vitest"
import { createMemoryHistory, createRouter } from "@tanstack/react-router"

import appRouter from "./router"
import type { RouterContext } from "./types/router"

// Only routing is under test, and loading the real pages is slow enough to time
// out on a cold CI runner.
vi.mock("@/pages/AcceptAssignmentPage", () => ({ default: () => null }))
vi.mock("@/pages/SubmissionsPage", () => ({ default: () => null }))
vi.mock("@/pages/StudentListPage", () => ({ default: () => null }))

const signedIn = { user: null, status: "authenticated" } as const
const signedOut = { user: null, status: "unauthenticated" } as const

// The app's own options (routes and search parsing), on an in-memory history.
async function openAt(path: string, auth: RouterContext["auth"] = signedIn) {
  const router = createRouter({
    ...appRouter.options,
    history: createMemoryHistory({ initialEntries: [path] }),
    context: { auth },
  })
  await router.load()
  return router
}

const pageSearch = (router: Awaited<ReturnType<typeof openAt>>) =>
  router.state.matches.at(-1)?.search

const ACCEPT = "/acme/cs101/assignments/hw1/accept"

// All valid keys ([a-z0-9]{4,64}) that JSON parsing would drop or change.
const NUMBER_LIKE_KEYS = [
  "2026",
  "12345678901234567890",
  "12e4",
  "99e999",
  "true",
  "null",
]

describe("accept link access key", () => {
  it.each(["ab12cd34", ...NUMBER_LIKE_KEYS])(
    "keeps ?k=%s exactly as shared",
    async (key) => {
      const router = await openAt(`${ACCEPT}?k=${key}`)

      expect(pageSearch(router)).toEqual({ k: key })
      expect(router.state.location.href).toBe(`${ACCEPT}?k=${key}`)
    },
  )

  it.each(NUMBER_LIKE_KEYS)("carries ?k=%s through sign-in", async (key) => {
    const router = await openAt(`${ACCEPT}?k=${key}`, signedOut)
    expect(router.state.location.pathname).toBe("/login")
    expect(pageSearch(router)).toEqual({ redirect: `${ACCEPT}?k=${key}` })

    router.update({ ...router.options, context: { auth: signedIn } })
    await router.load()

    expect(router.state.location.pathname).toBe(ACCEPT)
    expect(pageSearch(router)).toEqual({ k: key })
  })

  it("still opens links the app used to write with quotes", async () => {
    const router = await openAt(`${ACCEPT}?k=%222026%22`)

    expect(pageSearch(router)).toEqual({ k: "2026" })
  })

  it("drops a key that isn't valid", async () => {
    const router = await openAt(`${ACCEPT}?k=..%2Fother`)

    expect(pageSearch(router)).toEqual({ k: undefined })
  })
})

describe("other search params", () => {
  it("reads page numbers as numbers", async () => {
    const router = await openAt(
      "/acme/cs101/assignments/hw1/submissions?status=not-submitted&page=2&pageSize=50",
    )

    expect(pageSearch(router)).toEqual({
      status: "not-submitted",
      page: 2,
      pageSize: 50,
    })
  })

  it.each(["12345", "%2212345%22"])(
    "filters the roster by an all-digit username (?q=%s)",
    async (q) => {
      const router = await openAt(`/acme/cs101/roster?q=${q}`)

      expect(pageSearch(router)).toEqual({ q: "12345" })
    },
  )
})
