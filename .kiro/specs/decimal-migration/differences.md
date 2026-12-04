# Golden differences after the decimal conversion (task 4.9)

Compared `internal/pkg/core-engine/golden/testdata` before (commit `fdb8100`, float) and after the conversion. Every value that changed moved by at most 0.0004, except one row of the 240-month mortgage (0.0012, its last installment). Each is classified below.

| Area | What changed | Classification |
|---|---|---|
| FLAT schedules (10,000,000 / 12 months; 1,000 / 7 months; 1,000,000 / 6 weeks) | Principal parts now sum exactly to the principal (before: 9,999,999.9996, 999.9997, 1,000,000.0002). The last installment takes the rounding remainder. FLAT interest parts sum to the total interest (40.2740; before 40.2738). | Correction |
| DECLINING_BALANCE schedules | Interest per period is rounded half-up to 4 decimals before the principal part is derived, so principal parts move by 0.0001 here and there; the last installment repays exactly what is left. The 240-month mortgage now sums to 500,000,000.0000 (before 499,999,999.9994). Installment totals stay level. | Correction |
| Waterfall | Allocations follow from the schedule amounts above (0.0001 to 0.0002 shifts). Allocated + remaining equals each payment exactly in every case. | Follows from the schedule correction |
| Penalty and cap, interest recognition | Earned interest is rounded half-up per installment; recognised amounts move by 0.0001. Penalty per day is rounded half-up before it is added (before, the unrounded float was added and the stored value rounded later). | Correction |
| Early settlement and write-off | Write-off principal and interest move by 0.0001 (from the schedule correction). The quote is unchanged. | Follows from the schedule correction |
| Funding allocation | Parts still sum exactly. The rounding remainder now goes to the last funding source with a positive limit instead of the one with the largest limit (for three equal limits: 333,333.3333 / 333,333.3333 / 333,333.3334 instead of 333,333.3334 / ... ). | Accepted change (documented in `decimal.Allocate`) |
| Statement waterfall, statement accrual, bullet, zero-rate schedules | Identical. | — |

Other behaviour changes found while converting (not visible in the golden files):
- With the OJK cap off, "unlimited" headroom was 999,999,999, which silently capped penalties above about one billion. Now effectively unlimited. Correction.
- `LAST_INSTALLMENT` restructure used the annual rate per period when the period unit was empty, and gave every new installment the restructure day as start date (wrong for interest recognition). It now uses the period rate and the same schedule builder as disbursement. Correction.
- Funding allocation percentages on a second disbursement counted already-updated sources twice. Correction.
- Early-settlement amount check is exact at 4 decimals (before: float difference within 0.0001).
