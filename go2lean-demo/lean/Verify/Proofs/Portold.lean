/-
Proofs of the contracts in Portold.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import Verify.Gen.Portold

open Go2Lean Std.WP

namespace Verify.Portold

theorem Port.Unstring.correct : Port.Unstring.spec := by
  intro p s
  go_verify [Port.Unstring]
go_spec Port.Unstring.correct

end Verify.Portold
