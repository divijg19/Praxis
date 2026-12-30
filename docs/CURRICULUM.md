# Curriculum

**Purpose:** What Praxis teaches and how deliberate practice works, including vocabulary, the learning loop, session model, navigation, stages, layers, progression, progress, guidance, and permanent principles.

---

## 1. Vocabulary

### Primitive

A single Vim operation.

### Composition

Two or more primitives combined into a repeatable technique.

### Recognition

Selecting the correct composition for a scenario.

### Mastery

Consistently recognizing and executing the correct composition.

---

## 2. Learning Model

Praxis is deliberate practice, not a course. Each mode makes a different
educational contract with the learner:

```
Tutorial ──┬── Core      teaches, mandatory, finite: "I will make you independent."
           └── Additional Lessons  teaches, never blocks: "Learn this when you're curious."
Training                refines fluency: "You know it; I will help you master it."
Trials                  validates transfer: "Solve the problem your own way."
```

**Tutorial is the end of onboarding, not the beginning of a curriculum.** Its
only job is to teach the few essentials so a learner can genuinely use Praxis
on their own. When the Core is complete, Tutorial is *finished*, not paused,
not 50% done. Everything after Tutorial *is* the product.

- **Tutorial (Core)** is the mandatory, carefully ordered, confidence-building
  onboarding. Finish it and you are independent.
- **Tutorial (Additional Lessons)** is the rest of the lesson library. It still
  teaches, but never blocks Training, Trials, or exploration. It is the same
  Tutorial experience. The learner is simply browsing more Tutorial material,
  not entering a different product.
- **Training** never teaches mechanics. It refines fluency through deliberate repetition of known compositions.
- **Trial** validates transfer: judgment (choosing the composition) and adaptability (applying it in an unprescribed context). No keystrokes are prescribed.

Each challenge is one buffer the learner solves, then continues. The UI does
not separate these into distinct modes; the layers describe the *kind* of
experience, not a retry count or enforced sequence.

### The one-need principle

Every educational mode exists to answer exactly one learner need:

| Mode | The learner's need |
|---|---|
| Tutorial | "I don't know." |
| Training | "I know, but I'm slow." |
| Trials | "I think I know." |

If a proposed feature can't be placed under one of these three sentences, it
does not belong in the educational model. This is the litmus test for future
design debates.

### What "finished" means

Praxis distinguishes three milestones so the learner is never confused about
where they stand:

- **Tutorial Complete**: Core onboarding is finished. You are now independent.
  This milestone is separate from completing the whole curriculum.
- **Practice Ongoing**: Training and Trials never truly finish. Fluency is a
  process, not a checkbox.
- **Curriculum Complete**: every exercise has been completed three times.
  This is an achievement, not the educational goal.

### Why Additional Lessons exist

Optional Tutorial material exists to **remove unnecessary prerequisites
without removing instruction**. Someone can ignore it, return to it later,
study it before Training, or consult it after failing a Trial. It adapts to the
learner instead of forcing them. This is exactly why it is part of Tutorial
and never a separate mode.

---

## 3. Navigation

Praxis has one entry point and a flat set of surfaces. There is no nested
menu hierarchy.

- **`praxis`** in a terminal and **`:praxis`** inside Neovim share the same
  home screen. `praxis play <id>` and `:praxis <id>` open a challenge directly.
- **Onboarding** (first launch only) offers one primary action: `[Enter] Start
  Onboarding` opens the first challenge. Both root views offer `[e]` Explore
  and `[h]` Help. `[q]` quits standalone or returns to the previous editor buffer.
- **Hub** shows Core completion, unique challenges completed and the next
  exercise's verified solves toward advancement. `[Enter]` continues and
  `[r]` opens review when a recommendation exists.
- **Challenge** buffer: solve it to see the result, then `[r]` Retry,
   `[Enter]` Continue, `[q]` Back.
- **Catalog** is an ungated list in published order. Headings mark each change
  of layer or Tutorial tier. Select any exercise with `j`/`k` and Enter;
  exploration leaves the suggested progression rules unchanged.

Both hosts offer `[m]` Mix for optional seeded practice. In the CLI,
`praxis round <seed>` lists existing challenges in a deterministic order. A
round preview stays in memory. Ordering ignores progress. Each verified
solve uses the same marks and progression rules as direct practice.

---

## 4. Stages

Challenges are grouped into six stages (Movement, Search, Structural
Navigation, Editing, Text Objects, Registers). The authoritative primitive
breakdown per stage is in [ARCHITECTURE.md](./ARCHITECTURE.md) (Stage
taxonomy).

---

## 5. Layers

Every challenge belongs to one layer: Tutorial, Training, or Trial. Each
layer makes a distinct educational contract (see §2), and the UI does not
separate them into distinct modes. Each challenge is one buffer the learner
solves, then continues. See [ARCHITECTURE.md](./ARCHITECTURE.md) (Layer
taxonomy) for the per-layer purpose and challenge counts.

### Tutorial: Core and Additional Lessons

Tutorial is split by *purpose*, not difficulty. Internally this is the
`core` / `optional` tier on each Tutorial challenge; externally it is presented
as Core and Additional Lessons so the learner never feels they have entered a
separate product.

- **Core**: the mandatory onboarding (currently eleven exercises: movement,
  search, line movement, character delete, word delete, inside-word delete,
  character replace, word change, line yank, plus two foundational extras).
  Completing Core finishes Tutorial. Inside-word delete is mandatory because
  Training and Trial compose it.
- **Additional Lessons**: every other Tutorial challenge (internally
  `optional`). These lessons do not count toward Core onboarding or restrict
  access. They do occur in the suggested route: Continue selects the first
  exercise in published order with fewer than three solves, including an
  Additional Lesson even when Core is unfinished. Explore allows any order.

A challenge's tier is derived from `coreTutorials` in
`internal/content/curriculum.go`; it is not a stored metadata field.

For targeted practice before a composition, open `:praxis repeat_change_hunter`
for dot repeat, `:praxis put_before_hunter` for linewise placement above, or
`:praxis change_around_quote_hunter` for replacing a quoted value including
its delimiters. These Additional Lessons are appended to the catalog so
existing challenge positions remain intact.

---

## 6. Progression

### Stage & layer progression

Progression order is fixed by the curriculum definition:

```
Movement → Search → Structural Navigation → Editing → Text Objects → Registers
Tutorial → Training → Trial
```

Stages exist as metadata (the Hub shows the next challenge's stage as
`Current`) but do not gate progression.

### When to advance

Progression is **count-based**, not stage-gated. A challenge stays current
until it has been **completed three times**, after which the next unpracticed
challenge becomes current. Mastery tiers are also count-based (see
`internal/stats`):

- **Unseen**: 0 completions
- **Learning**: 1 to 2 completions
- **Practiced**: 3 to 7 completions
- **Experienced**: 8 or more completions

Tutorial is complete when every Core challenge has at least one completion;
a challenge advances when completed three times. The full curriculum is
complete when every challenge has three completions. At that point the Hub
shows `Curriculum complete.`

### When to revisit

A learner revisits earlier material when:

1. **Stuck on a composition.** Repeatedly failing a Training or Trial that depends on earlier primitives.
2. **Low confidence.** A primitive has not been practiced enough to feel automatic.
3. **Returning after absence.** The learner returns after time away from Praxis.

Revisiting is a pedagogical tool, not a penalty. Progress is preserved when returning to current material.

---

## 7. After the Curriculum

The curriculum ends when every challenge has been completed three times
(count-based; see §6). At that point the Hub shows `Curriculum complete.`
and the learner can press `[r]` to review the recommended challenge or
`[q]` to finish. Any challenge may be revisited at any time for practice
or improvement.

After the curriculum is behind the learner, practice continues to be
self-directed. Every challenge remains available. Review selects the oldest
Practiced challenge. Motivation returns from within: practice makes editing
visibly easier, and that feeling is its own reward.

---

## 8. Progress

Progress is the reduction of uncertainty across four dimensions:

- **Breadth:** how many concepts have been touched.
- **Depth:** how automatic each has become (mastery tiers).
- **Efficiency:** how few verified keys a solution takes (par and marks).
- **Transfer:** how freely the learner applies a concept in a Trial.

The stored signals (verified completions, mastery tiers, best keys/marks) capture this.
The learner-facing display presents progress as "what is still uncertain,"
never as a percentage toward done. Curriculum Complete is an achievement,
not the educational goal (see §6).

Mastery and efficiency are orthogonal dimensions: a highly practiced challenge can still have a costly solution, and a one-shot solution does not imply mastery.

---

## 9. Guidance

Praxis reduces uncertainty; it never reduces autonomy. Guidance is a
suggestion the learner can ignore. Control is a restriction the learner cannot.

Three mechanisms:

1. **NextChallenge** suggests the next unfinished challenge by curriculum order.
   The learner can open any challenge by ID instead.
2. **RecommendedReview** selects the oldest Practiced challenge by LastPlayed
   date for optional review. The `[r]` key on the Hub activates it.
3. **Catalog** shows every challenge. Nothing is gated. Every challenge is
   accessible by name always.

No recommendation engine exists. The curriculum order plus the review
suggestion are sufficient to guide without controlling.

---

## 10. Practice Session

A practice session is the span between opening Praxis and leaving it,
composed of as many challenges as the learner chooses. There is no session
object, no timer, no start or end screen. The product protects the continuity
of the span (the flow from Challenge to Result to Next Challenge) without
enclosing it.

Too much practice is self-correcting: fatigue is felt, not computed. Praxis
never meters practice. The learner decides when to start, continue, and stop.

---

## 11. Permanent Educational Principles

These principles govern the learner's experience. They are immutable. Any
proposal that violates them is rejected.

1. **One need per mode.** Every mode answers exactly one learner need:
   Tutorial ("I don't know"), Training ("I know, but I'm slow"),
   Trials ("I think I know").
2. **Tutorial creates independence.** Its only job is to teach the essentials
   so the learner can practice independently. Core is finite and mandatory.
3. **Training builds fluency.** Through deliberate repetition of known
   compositions. Training never teaches mechanics.
4. **Trials validate transfer.** Judgment and adaptability. No keystrokes
   prescribed.
5. **Guidance never becomes restriction.** Every suggestion is optional.
6. **Simplicity compounds.** A simpler system is permanently preferable to a
   more capable one that costs complexity.
7. **Practice belongs to the learner.** The learner decides what, when, and
   how much to practice.
8. **Three pillars only.** Tutorial, Training, Trials. No fourth mode.
