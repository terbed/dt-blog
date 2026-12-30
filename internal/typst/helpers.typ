#let mark(name) = body => html.elem("mrow", attrs: (class: "m-" + name), body)
#let marked = mark("marked")
#let solid = mark("solid")
#let dashed = mark("dashed")
#let dotted = mark("dotted")
#let double = mark("double")
#let dim = mark("dim")
#let overline = mark("over")
#let underline = mark("under")
#let text(..given) = {
  assert("fill" not in given.named(), message: "this site has no colour; use marked, solid, dashed, dotted, double or dim")
  std.text(..given)
}
