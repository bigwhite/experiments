/-
Proofs of the contracts in Port.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.

The proof of Port.Unstring is by hand, adapted from the port example in
the go2lean repository (examples/port).
-/
import Verify.Gen.Port

open Go2Lean Std.WP

-- The simp sets below are for all the cases; each case uses some of them.
set_option linter.unusedSimpArgs false

namespace Verify.Port

open Lean Elab Tactic Meta in
/-- Split each hypothesis `a ∧ b` into two. -/
elab "split_ands_hyps" : tactic => do
  for _ in [0:64] do
    let some h ← withMainContext do
        (← getLCtx).findDeclM? fun d => do
          if d.isImplementationDetail then return none
          if (← instantiateMVars d.type).isAppOfArity ``And 2 then return some d.fvarId
          return none
      | break
    liftMetaTactic fun g => do
      let gs ← g.cases h
      return gs.toList.map (·.mvarId)

theorem toNat_toInt_zero : (Int64.toInt 0).toNat = 0 := by decide
theorem toNat_toInt_one : (Int64.toInt 1).toNat = 1 := by decide

theorem len_eq_one (a : Slice GoString) : a.len = 1 ↔ a.data.size = 1 := by
  have h := Slice.toInt_len a
  have h1 : (1 : Int64).toInt = 1 := by decide
  rw [← Int64.toInt_inj, h, h1]
  simp only [Slice.size]
  omega

theorem len_eq_two (a : Slice GoString) : a.len = 2 ↔ a.data.size = 2 := by
  have h := Slice.toInt_len a
  have h1 : (2 : Int64).toInt = 2 := by decide
  rw [← Int64.toInt_inj, h, h1]
  simp only [Slice.size]
  omega

/-- `strconv.ParseUint(x, 10, 16)` in the form that `omega` uses. -/
theorem parse16 (x : GoString) :
    ((Strconv.parseUint x 10 16).2 = none →
        ((Strconv.parseUint x 10 16).1.toNat : Int) = Strconv.decimal x ∧
          0 ≤ Strconv.decimal x ∧ Strconv.decimal x ≤ 65535) ∧
      ((Strconv.parseUint x 10 16).2 ≠ none → ¬ (0 ≤ Strconv.decimal x ∧ Strconv.decimal x ≤ 65535)) ∧
      (Strconv.parseUint x 10 16).1.toNat < 65536 := by
  have h := Strconv.parseUint_decimal x 16 (by decide)
  have h16 : (16 : Int64).toInt.toNat = 16 := by decide
  rw [h16] at h
  simp only [Nat.reducePow] at h
  obtain ⟨h1, h2, h3⟩ := h
  refine ⟨fun he => ⟨h2 he, by have := h1.1 he; omega⟩, fun he hd => he (h1.2 ⟨hd.1, by omega⟩), h3⟩

/-- The contract of `Unstring`, by hand: the cases of the code, with the spec
of `strconv.ParseUint` on each part (`parse16`). -/
theorem Port.Unstring.correct : Port.Unstring.spec := by
  intro p s
  have hsep : (GoString.ofList [58]).data.size ≠ 0 := by decide
  vcgen [Port.Unstring]
  all_goals (try simp only [Prod.ext_iff, Option.some.injEq] at *)
  all_goals split_ands_hyps
  all_goals (try subst_vars)
  all_goals (try simp only [toNat_toInt_zero, toNat_toInt_one, Int.toNat_zero, Int.toNat_one,
    conv_uint64_uint16, Option.getD_some, ne_eq, reduceCtorEq, not_false_eq_true, true_and,
    errorf_ne_none, Option.isSome_iff_ne_none, len_eq_one, len_eq_two] at *)
  all_goals first
    | done
    | (have h0 := parse16 (Strings.splitSlice s (GoString.ofList [58])).data[0]!
       have h1 := parse16 (Strings.splitSlice s (GoString.ofList [58])).data[1]!
       have hl := Slice.toInt_len (Strings.splitSlice s (GoString.ofList [58]))
       generalize Strings.splitSlice s (GoString.ofList [58]) = P at *
       by_cases e0 : (Strconv.parseUint P.data[0]! 10 16).2 = none <;>
       by_cases e1 : (Strconv.parseUint P.data[1]! 10 16).2 = none <;>
       simp only [e0, e1, true_implies, false_implies, ne_eq, not_true_eq_false,
         not_false_eq_true] at h0 h1 ⊢ <;>
       (try simp only [true_iff, false_iff, true_and, false_and, and_true, true_implies,
         false_implies, implies_true] at h0 h1 ⊢) <;>
       first
         | (simp only [e0, e1, not_true_eq_false, Classical.not_not] at *; done)
         | omega
         | (simp only [Go2Lean.natCast_eq_cast, Slice.size] at *; omega)
         | (go_norm <;> omega))
go_spec Port.Unstring.correct

theorem Parse.correct : Parse.spec := by
  intro s
  go_verify [Parse]
go_spec Parse.correct

end Verify.Port