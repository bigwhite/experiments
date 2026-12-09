/-
Proofs of the contracts in Isqrt.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import Verify.Gen.Isqrt

open Go2Lean Std.WP

namespace Verify.Isqrt

theorem Isqrt.correct : Isqrt.spec := by
  intro n
  go_verify [Isqrt]
go_spec Isqrt.correct

end Verify.Isqrt
