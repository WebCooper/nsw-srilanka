import { expect, it } from 'vitest'

// Throwaway: checks that the Unit Test Report workflow still builds its report
// when a test fails. It fails only on GitHub Actions. Revert it right after.
it('throwaway CI failure', () => {
  if (process.env.GITHUB_ACTIONS === 'true') {
    expect('deliberate failure to check the unit test report workflow').toBe('')
  }
})
