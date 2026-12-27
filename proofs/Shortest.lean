/- A finite-horizon specification for the first hop of a shortest violation.
   The graph may contain cycles. A path may revisit a vertex. -/
namespace Shortest

variable {α : Type} (deps : α → List α) (target : α → Bool)

/-- A path with exactly n edges to any matching package. -/
inductive Route : α → Nat → Prop where
  | stop {v} : target v = true → Route v 0
  | step {u v n} : v ∈ deps u → Route v n → Route u (n + 1)

/-- Compute a reverse distance threshold one edge at a time. -/
def within : Nat → α → Bool
  | 0, v => target v
  | n + 1, v => target v || (deps v).any (within n)

variable {u v : α} {limit n : Nat}

theorem within_iff :
    within deps target limit u = true ↔ ∃ n ≤ limit, Route deps target u n := by
  induction limit generalizing u with
  | zero =>
    constructor
    · exact fun h => ⟨0, Nat.le_refl _, .stop h⟩
    · rintro ⟨n, bound, path⟩
      have eq := Nat.eq_zero_of_le_zero bound
      subst n
      cases path with
      | stop h => exact h
  | succ k ih =>
    rw [within, Bool.or_eq_true, List.any_eq_true]
    constructor
    · rintro (here | ⟨v, edge, step⟩)
      · exact ⟨0, Nat.zero_le _, .stop here⟩
      · obtain ⟨n, h, path⟩ := ih.mp step
        exact ⟨n + 1, Nat.succ_le_succ h, .step edge path⟩
    · rintro ⟨n, h, path⟩
      cases path with
      | stop here => exact Or.inl here
      | step edge tail =>
        exact Or.inr ⟨_, edge, ih.mpr ⟨_, Nat.le_of_succ_le_succ h, tail⟩⟩

/-- Even if u is a target, take a real edge first. The search budget counts
    the remaining edges, i.e. a budget of zero tests direct imports. -/
def firstHop (u : α) (limit : Nat) : Option (Nat × α) :=
  let budgets := List.range (limit + 1)
  let fit := fun k => (deps u).any (within deps target k)
  (budgets.find? fit).bind fun n =>
    ((deps u).find? (within deps target n)).map (Prod.mk n)

theorem firstHop_spec (chosen : firstHop deps target u limit = some (n, v)) :
    n ≤ limit ∧ v ∈ deps u ∧ Route deps target v n ∧
    (∀ m, Route deps target u (m + 1) → n ≤ m) ∧
    ∃ before after, deps u = before ++ v :: after ∧
      ∀ w ∈ before, ¬Route deps target w n := by
  simp only [firstHop, Option.bind_eq_some_iff, Option.map_eq_some_iff, Prod.mk.injEq] at chosen
  obtain ⟨k, hfind, x, hop, rfl, rfl⟩ := chosen
  obtain ⟨_, i, hi, hidx, skipped⟩ := List.find?_eq_some_iff_getElem.mp hfind
  rw [List.getElem_range] at hidx
  subst k
  have least : ∀ m, Route deps target u (m + 1) → i ≤ m := by
    intro m path
    apply Nat.le_of_not_lt
    intro smaller
    have miss := skipped m smaller
    rw [List.getElem_range, Bool.not_eq_true', ← Bool.not_eq_true] at miss
    cases path with
    | step edge tail =>
      exact miss (List.any_eq_true.mpr ⟨_, edge, (within_iff deps target).mpr ⟨_, Nat.le_refl _, tail⟩⟩)
  have edge := List.mem_of_find?_eq_some hop
  obtain ⟨hit, before, after, eq, prior⟩ := List.find?_eq_some_iff_append.mp hop
  obtain ⟨m, bound, path⟩ := (within_iff deps target).mp hit
  have eqm := Nat.le_antisymm bound (least m (.step edge path))
  subst m
  refine ⟨by simpa [Nat.lt_add_one_iff] using hi, edge, path, least, before, after, eq, ?_⟩
  intro w mem path
  have miss := prior w mem
  rw [Bool.not_eq_true', ← Bool.not_eq_true] at miss
  exact miss ((within_iff deps target).mpr ⟨_, Nat.le_refl _, path⟩)

theorem firstHop_none :
    firstHop deps target u limit = none ↔ ∀ m ≤ limit, ¬Route deps target u (m + 1) := by
  constructor
  · intro miss m bound path
    unfold firstHop at miss
    cases h : (List.range (limit + 1)).find? (fun k => (deps u).any (within deps target k)) with
    | none =>
      have nope := List.find?_eq_none.mp h m (List.mem_range.mpr (Nat.lt_add_one_iff.mpr bound))
      cases path with
      | step edge tail =>
        exact nope (List.any_eq_true.mpr ⟨_, edge, (within_iff deps target).mpr ⟨_, Nat.le_refl _, tail⟩⟩)
    | some k =>
      simp [h, List.find?_eq_none] at miss
      have hit := List.find?_some h
      obtain ⟨v, edge, ok⟩ := List.any_eq_true.mp hit
      exact Bool.false_ne_true ((miss v edge).symm.trans ok)
  · intro noRoute
    cases h : firstHop deps target u limit with
    | none => rfl
    | some result =>
      obtain ⟨k, w⟩ := result
      obtain ⟨bound, edge, tail, _⟩ := firstHop_spec deps target h
      exact False.elim (noRoute k bound (.step edge tail))

/-- The current start cannot occur again on a shortest route. Remove it from
    the pool of all vertices that could still occur in the remaining steps. -/
private theorem route_bound [DecidableEq α] (pool : List α)
    (path : Route deps target u n)
    (least : ∀ j, Route deps target u j → n ≤ j)
    (covers : ∀ v j, Route deps target v j → j ≤ n → v ∈ pool) :
    n + 1 ≤ pool.length := by
  induction path generalizing pool with
  | @stop v here =>
    exact List.length_pos_of_mem (covers v 0 (.stop here) (Nat.le_refl _))
  | @step u v m edge tail ih =>
    have mem := covers u (m + 1) (.step edge tail) (Nat.le_refl _)
    have small : ∀ j, Route deps target v j → m ≤ j :=
      fun j p => Nat.le_of_succ_le_succ (least (j + 1) (.step edge p))
    have cov : ∀ x j, Route deps target x j → j ≤ m → x ∈ pool.erase u := by
      intro x j route le
      have ne : x ≠ u := by
        intro eq
        subst x
        exact (Nat.not_succ_le_self m) (Nat.le_trans (least j route) le)
      exact (List.mem_erase_of_ne ne).mpr (covers x j route (Nat.le_step le))
    have bound := ih (pool.erase u) small cov
    rw [List.length_erase_of_mem mem] at bound
    exact (Nat.le_sub_iff_add_le (List.length_pos_of_mem mem)).mp bound

/-- For a non-target start, a search of at most |vertices| - 1 edges
    is complete even in a cyclic graph. The first edge costs no budget. -/
theorem finite_none [DecidableEq α] (vertices : List α)
    (cover : ∀ v, v ∈ vertices) (start : target u = false) :
    firstHop deps target u (vertices.length - 2) = none ↔
      ∀ m, ¬Route deps target u (m + 1) := by
  constructor
  · intro miss m path
    cases h : firstHop deps target u m with
    | none => exact (firstHop_none deps target).mp h m (Nat.le_refl _) path
    | some result =>
      obtain ⟨k, w⟩ := result
      obtain ⟨_, edge, tail, least, _⟩ := firstHop_spec deps target h
      have route : Route deps target u (k + 1) := .step edge tail
      have shortest : ∀ j, Route deps target u j → k + 1 ≤ j := by
        intro j p
        cases j with
        | zero =>
          cases p with
          | stop hit => simp [start] at hit
        | succ j => exact Nat.succ_le_succ (least j p)
      have bound := route_bound deps target vertices route shortest (fun v _ _ _ => cover v)
      exact (firstHop_none deps target).mp miss k (Nat.le_sub_of_add_le bound) route
  · intro h
    exact (firstHop_none deps target).mpr (fun k _ => h k)

/-- A successful scan needs a clean result in every selected build.
    Type findings are inputs, not a model of the Go type checker. -/
def allClear {β : Type} (builds : List β) (imports : β → α → List α)
    (badType : β → Bool) (vertices : List α) (start : α) : Bool :=
  builds.all fun b =>
    (firstHop (imports b) target start (vertices.length - 2)).isNone && !badType b

theorem allClear_iff [DecidableEq α] {β : Type} (builds : List β)
    (imports : β → α → List α) (badType : β → Bool)
    (vertices : List α) (cover : ∀ v, v ∈ vertices) (start : target u = false) :
    allClear target builds imports badType vertices u = true ↔
      ∀ b ∈ builds, (∀ m, ¬Route (imports b) target u (m + 1)) ∧ badType b = false := by
  simp only [allClear, List.all_eq_true, Bool.and_eq_true, Option.isNone_iff_eq_none,
    Bool.not_eq_true', finite_none _ target vertices cover start]

end Shortest

namespace Example

def vertices : List (Fin 4) := [0, 1, 2, 3]

/-- Each row has three bits. Dependencies are visited in ascending order. -/
def deps (mask : Nat) (u : Fin 4) : List (Fin 4) :=
  vertices.filter fun v =>
    let bit := 3 * u.val + if v < u then v.val else v.val - 1
    decide (u ≠ v) && mask.testBit bit

def target (v : Fin 4) : Bool := v == 3

theorem complete (mask : Nat) :
    Shortest.firstHop (deps mask) target 0 2 = none ↔
      ∀ m, ¬Shortest.Route (deps mask) target 0 (m + 1) := by
  exact Shortest.finite_none (deps mask) target vertices (by decide) (by decide)

end Example

namespace Variants

def vertices : List (Fin 3) := [0, 1, 2]

def deps (mask b : Nat) (v : Fin 3) : List (Fin 3) :=
  if v == 0 && mask.testBit (3 * b) then [1]
  else if v == 1 && mask.testBit (3 * b + 1) then [2]
  else []

def badType (mask b : Nat) : Bool := mask.testBit (3 * b + 2)

def clear (mask : Nat) : Bool :=
  Shortest.allClear (fun v => v == 2) [0, 1] (deps mask) (badType mask) vertices 0

-- Only build 0 has 0 → 1, and only build 1 has 1 → 2.
example : clear 17 = true := by decide
example : Shortest.firstHop (fun v => deps 17 0 v ++ deps 17 1 v)
    (fun v => v == 2) 0 1 = some (1, 1) := by decide

end Variants

def main (args : List String) : IO Unit := do
  if args == ["variants"] then
    for mask in [:64] do
      IO.println s!"{mask} {Variants.clear mask}"
    return
  for mask in [:4096] do
    match Shortest.firstHop (Example.deps mask) Example.target 0 2 with
    | none => IO.println s!"{mask} -1 -1"
    | some (n, v) => IO.println s!"{mask} {n + 1} {v.val}"
