/- A cycle requires at least one edge. A zero-length walk cannot witness it. -/
namespace Design

variable {α : Type}

inductive Path (edge : α → α → Prop) : α → α → Prop where
  | single {a b} : edge a b → Path edge a b
  | join {a x b} : Path edge a x → Path edge x b → Path edge a b

/-- Floyd–Warshall specification, independent of the queue in ValidateDesign.
    The list supplies possible intermediate vertices. It can omit the endpoints. -/
def reach (edge : α → α → Bool) : List α → α → α → Bool
  | [], a, b => edge a b
  | x :: xs, a, b =>
    reach edge xs a b || (reach edge xs a x && reach edge xs x b)

variable {edge : α → α → Bool} {xs : List α} {a b x : α}

theorem reach_single (h : edge a b = true) : reach edge xs a b = true := by
  induction xs with
  | nil => exact h
  | cons x xs ih => simp [reach, ih]

theorem reach_join (hx : x ∈ xs)
    (left : reach edge xs a x = true) (right : reach edge xs x b = true) :
    reach edge xs a b = true := by
  induction xs generalizing a b with
  | nil => simp at hx
  | cons y ys ih =>
    simp only [reach, Bool.or_eq_true, Bool.and_eq_true] at left right ⊢
    rcases List.mem_cons.mp hx with h | h
    · subst y
      exact Or.inr ⟨left.elim id And.left, right.elim id And.right⟩
    · rcases left with l | ⟨l₁, l₂⟩ <;> rcases right with r | ⟨r₁, r₂⟩
      · exact Or.inl (ih h l r)
      · exact Or.inr ⟨ih h l r₁, r₂⟩
      · exact Or.inr ⟨l₁, ih h l₂ r⟩
      · exact Or.inr ⟨l₁, r₂⟩

theorem reach_iff (cover : ∀ v, v ∈ xs) :
    reach edge xs a b = true ↔ Path (fun u v => edge u v = true) a b := by
  constructor
  · intro h
    clear cover
    induction xs generalizing a b with
    | nil => exact .single h
    | cons y ys ih =>
      simp only [reach, Bool.or_eq_true, Bool.and_eq_true] at h
      rcases h with direct | ⟨l, r⟩
      · exact ih direct
      · exact .join (ih l) (ih r)
  · intro p
    induction p with
    | single h => exact reach_single h
    | join l r ih₁ ih₂ => exact reach_join (cover _) ih₁ ih₂

variable [DecidableEq α] (allow ban : α → α → Bool)

/-- Same-layer imports are permitted separately and do not create cycles. -/
def cross (u v : α) := decide (u ≠ v) && allow u v

def valid (vertices : List α) :=
  let reaches := reach (cross allow) vertices
  vertices.all fun u =>
    !ban u u && !reaches u u && vertices.all fun v => !(ban u v && reaches u v)

def Allowed := fun u v => cross allow u v = true

theorem valid_iff (cover : ∀ v, v ∈ xs) :
    valid allow ban xs = true ↔
      ∀ u, ban u u ≠ true ∧ ¬Path (Allowed allow) u u ∧
        ∀ v, ban u v = true → ¬Path (Allowed allow) u v := by
  simp only [valid, List.all_eq_true, cover, true_implies, Bool.and_eq_true,
    Bool.not_eq_true', ← Bool.not_eq_true, reach_iff cover, and_assoc, not_and, Allowed]
  rfl

variable {Pkg : Type} {imports : Pkg → Pkg → Prop} (layer : Pkg → α)

/-- Every same-layer step can be erased when projecting a package path. -/
theorem project {p q : Pkg}
    (respects : ∀ u v, imports u v → layer u = layer v ∨ allow (layer u) (layer v) = true)
    (path : Path imports p q) :
    layer p = layer q ∨ Path (Allowed allow) (layer p) (layer q) := by
  induction path with
  | @single u v h =>
    by_cases same : layer u = layer v
    · exact Or.inl same
    · exact Or.inr (.single (by simp [Allowed, cross, same, (respects u v h).resolve_left same]))
  | join l r ih₁ ih₂ =>
    rcases ih₁ with e | p
    · rwa [e]
    rcases ih₂ with e | q
    · exact Or.inr (e ▸ p)
    · exact Or.inr (.join p q)

theorem noForbiddenPath {p q : Pkg} (cover : ∀ v, v ∈ xs)
    (ok : valid allow ban xs = true)
    (respects : ∀ u v, imports u v → layer u = layer v ∨ allow (layer u) (layer v) = true)
    (denied : ban (layer p) (layer q) = true) : ¬Path imports p q := by
  intro path
  obtain ⟨notSelf, _, disjoint⟩ := (valid_iff allow ban cover).mp ok (layer p)
  rcases project allow layer respects path with same | projected
  · rw [← same] at denied
    exact notSelf denied
  · exact disjoint _ denied projected

end Design

namespace Example

inductive Layer where
  | domain | shared | infra
  deriving DecidableEq

open Layer

def layers := [domain, shared, infra]

theorem covers : ∀ l : Layer, l ∈ layers := by
  intro l
  cases l <;> simp [layers]

/-- The bit order matches TestAllThreeLayerDesigns. -/
def edge (mask : Nat) : Layer → Layer → Bool
  | domain, shared => mask.testBit 0
  | domain, infra  => mask.testBit 1
  | shared, domain => mask.testBit 2
  | shared, infra  => mask.testBit 3
  | infra, domain  => mask.testBit 4
  | infra, shared  => mask.testBit 5
  | _, _ => false

def ban : Layer → Layer → Bool
  | domain, infra => true
  | _, _ => false

end Example

open Example in
def main : IO Unit := do
  for mask in [:64] do
    let check := fun deny => Design.valid (edge mask) deny layers
    IO.println s!"{mask} {check (fun _ _ => false)} {check ban}"
