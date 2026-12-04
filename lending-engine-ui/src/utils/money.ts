// Exact money helpers for the browser simulator (sandboxEngine.ts).
//
// Amounts are whole rupiah held in safe integers, so adding and subtracting them is exact. Rates
// are the percentages typed in the console (24 means 24%, 0.4 means 0.4%). Multiplying an amount by
// such a rate in floating point can land just under a .5 and round the wrong way: 200 x 21% / 12 is
// exactly 3.5, but in floats it is 3.4999..., so Math.round gave 3. These helpers compute the
// product with BigInt and round half-up, as the engine does.

/** Splits a non-negative decimal number into an integer and a power-of-ten scale, exactly. */
function toScaled(value: number): { units: bigint; scale: bigint } {
  if (!Number.isFinite(value)) throw new Error(`not a finite number: ${value}`);
  const abs = Math.abs(value);
  let text = String(abs);
  if (text.includes('e') || text.includes('E')) {
    const [coeff, expStr] = text.toLowerCase().split('e');
    const exp = parseInt(expStr, 10);
    const [w, f = ''] = coeff.split('.');
    const digits = (w + f).replace(/^0+/, '') || '0';
    const shift = exp - f.length;
    if (shift >= 0) {
      return { units: BigInt(digits) * 10n ** BigInt(shift), scale: 1n };
    }
    return { units: BigInt(digits), scale: 10n ** BigInt(-shift) };
  }
  const [whole, frac = ''] = text.split('.');
  return { units: BigInt(whole + frac), scale: 10n ** BigInt(frac.length) };
}

/** Rounds numerator / denominator half-up (away from zero on .5). Denominator must be positive. */
function divHalfUp(numerator: bigint, denominator: bigint): bigint {
  const negative = numerator < 0n;
  const n = negative ? -numerator : numerator;
  const q = (2n * n + denominator) / (2n * denominator);
  return negative ? -q : q;
}

/**
 * amount x ratePercent% x multiplier / divisor, rounded half-up to whole rupiah. For example the
 * monthly interest of a 24% p.a. loan is applyRate(balance, 24, 12), and a 0.4% daily penalty over
 * 5 days is applyRate(base, 0.4, 1, 5).
 */
export function applyRate(amount: number, ratePercent: number, divisor = 1, multiplier = 1): number {
  const whole = Math.round(amount);
  if (!Number.isSafeInteger(whole) || !Number.isInteger(divisor) || divisor <= 0 || !Number.isInteger(multiplier)) {
    throw new Error(`applyRate: invalid input ${amount}, ${divisor}, ${multiplier}`);
  }
  const rate = toScaled(ratePercent);
  const sign = ratePercent < 0 ? -1n : 1n;
  const numerator = sign * BigInt(whole) * rate.units * BigInt(multiplier);
  const denominator = 100n * rate.scale * BigInt(divisor);
  return Number(divHalfUp(numerator, denominator));
}

/** Whole-rupiah amount divided into n parts, rounded down (the last part takes the remainder). */
export function splitFloor(amount: number, parts: number): number {
  return Number(BigInt(Math.round(amount)) / BigInt(parts));
}

/**
 * A percentage typed in the console as the fraction string the engine stores, exactly and rounded
 * half-up to `places` decimals (the database keeps 4): 24 -> "0.2400", 0.045 -> "0.0005".
 * (value / 100).toFixed(4) can round the wrong way, since 0.00045 is 0.000449999... in floats.
 */
export function percentToFraction(percent: number, places = 4): string {
  const { units, scale } = toScaled(percent);
  const target = 10n ** BigInt(places);
  let q = divHalfUp(units * target, 100n * scale);
  if (percent < 0) q = -q;
  const negative = q < 0n;
  const abs = negative ? -q : q;
  const whole = abs / target;
  const frac = (abs % target).toString().padStart(places, '0');
  return `${negative ? '-' : ''}${whole}.${frac}`;
}
