/-
Fail if a theorem in the Go2Lean library or the examples uses `sorry` or an
axiom other than the three standard axioms of Lean, or if a contract `F.spec`
has no theorem `F.correct`.

Run: lake env lean --run scripts/CheckAxioms.lean [library…]
The default libraries are Go2Lean and Examples.
-/
import Lean

open Lean

/-- The axioms that a proof can use. `bv_decide` and `native_decide` proofs add
native axioms; they are not in this list. -/
def allowedAxioms : List Name := [``propext, ``Classical.choice, ``Quot.sound]

/-- The default modules to check, and the name prefixes of their declarations. -/
def defaultRoots : List Name := [`Go2Lean, `Examples]

def main (args : List String) : IO UInt32 := do
  let roots := if args.isEmpty then defaultRoots else args.map String.toName
  initSearchPath (← findSysroot)
  let imports : Array Import := (roots.map fun r => ({ module := r } : Import)).toArray
  let env ← importModules imports {} (trustLevel := 1024)
  let isThm : ConstantInfo → Bool
    | .thmInfo _ => true
    | _ => false
  let thms := env.constants.toList.filterMap fun (n, ci) =>
    if isThm ci && roots.contains n.getRoot && !n.isInternalDetail then some n else none
  let mut bad := 0
  let mut trusted : Array Name := #[]
  for n in thms do
    let axs ← (collectAxioms n : CoreM (Array Name)).toIO'
      { fileName := "CheckAxioms", fileMap := default } { env }
    -- A trusted contract (//lean:trusted) is an axiom F.trusted. It is
    -- permitted, and listed below.
    for a in axs do
      if a.isStr && a.getString! == "trusted" && !trusted.contains a then
        trusted := trusted.push a
    let extra := axs.filter fun a => !allowedAxioms.contains a && !(a.isStr && a.getString! == "trusted")
    unless extra.isEmpty do
      IO.eprintln s!"{n} uses {extra.toList}"
      bad := bad + 1
  -- Each generated contract F.spec needs a proof F.correct.
  let specs := env.constants.toList.filterMap fun (n, ci) =>
    match ci with
    | .defnInfo _ =>
      if roots.contains n.getRoot && n.isStr && n.getString! == "spec" then some n else none
    | _ => none
  let mut unproved := 0
  for n in specs do
    let c := n.getPrefix ++ `correct
    -- A trusted contract has the axiom F.trusted instead of a proof.
    unless env.contains c || env.contains (n.getPrefix ++ `trusted) do
      IO.eprintln s!"{n} has no proof {c}"
      unproved := unproved + 1
  IO.println s!"checked {thms.length} theorems, {bad} with sorry or other axioms"
  unless trusted.isEmpty do
    IO.println s!"the proofs trust these contracts (//lean:trusted): {trusted.toList}"
  IO.println s!"checked {specs.length} contracts, {unproved} without a proof"
  return if bad == 0 && unproved == 0 then 0 else 1
